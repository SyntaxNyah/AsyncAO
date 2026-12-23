#include "presence/discordconnection.h"

#include <QCoreApplication>
#include <QJsonDocument>
#include <QLoggingCategory>
#include <QtEndian>

#ifndef Q_OS_WIN
#include <QDir>
#endif

#include <array>

namespace ao::presence {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcPresence, "ao.presence", QtInfoMsg)

// The protocol is described at https://docs.discord.com/developers/topics/rpc.
constexpr int protocolVersion = 1;
constexpr int addressCount = 10;

constexpr quint32 handshakeOpcode = 0;
constexpr quint32 frameOpcode = 1;
constexpr quint32 closeOpcode = 2;
constexpr quint32 pingOpcode = 3;
constexpr quint32 pongOpcode = 4;

// A frame starts with its opcode and the length of what follows, both little endian.
constexpr qsizetype lengthOffset = sizeof(quint32);
constexpr qsizetype headerSize = 2 * sizeof(quint32);
// The largest frame of Discord's own library, discord-rpc.
constexpr quint32 maxFrameSize = 64 * 1024;

constexpr std::chrono::milliseconds connectTimeout{1000};

// Discord refuses the whole activity when a text is shorter or longer.
constexpr qsizetype minTextLength = 2;
constexpr qsizetype maxTextLength = 128;

// The name of the picture in AsyncAO's application at Discord.
constexpr QLatin1StringView iconName{"appicon"};

void insertText(QJsonObject &object, QLatin1StringView name, const QString &text)
{
    const QString shown = text.trimmed().left(maxTextLength);
    if (shown.size() >= minTextLength) {
        object.insert(name, shown);
    }
}

QJsonObject toJson(const Activity &activity)
{
    QJsonObject json{{u"assets"_s, QJsonObject{{u"large_image"_s, iconName}, {u"large_text"_s, u"AsyncAO"_s}}}};
    insertText(json, QLatin1StringView("details"), activity.details);
    insertText(json, QLatin1StringView("state"), activity.state);
    if (activity.start.isValid()) {
        json.insert(u"timestamps"_s, QJsonObject{{u"start"_s, activity.start.toSecsSinceEpoch()}});
    }
    return json;
}

QByteArray toBytes(const QJsonObject &object)
{
    return QJsonDocument(object).toJson(QJsonDocument::Compact);
}

// Windows keeps its named pipes apart from files, and Qt knows where.
QString addressFolder()
{
#ifdef Q_OS_WIN
    return {};
#else
    static constexpr std::array variables{"XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP"};
    for (const char *variable : variables) {
        const QString folder = qEnvironmentVariable(variable);
        if (!folder.isEmpty()) {
            return QDir(folder).absolutePath() + u'/';
        }
    }
    return u"/tmp/"_s;
#endif
}

} // namespace

QStringList discordAddresses()
{
    const QString folder = addressFolder();
    QStringList addresses;
    for (int i = 0; i < addressCount; ++i) {
        addresses.append(u"%1discord-ipc-%2"_s.arg(folder).arg(i));
    }
    return addresses;
}

DiscordConnection::DiscordConnection(QString applicationId, QStringList addresses,
                                     std::chrono::milliseconds retryInterval)
    : m_applicationId(std::move(applicationId)), m_addresses(std::move(addresses))
{
    m_retryTimer.setSingleShot(true);
    m_retryTimer.setInterval(retryInterval);
    connect(&m_retryTimer, &QTimer::timeout, this, &DiscordConnection::connectToDiscord);
    connect(&m_socket, &QLocalSocket::readyRead, this, &DiscordConnection::readFrames);
    connect(&m_socket, &QLocalSocket::disconnected, this, &DiscordConnection::onDisconnected);
}

DiscordConnection::~DiscordConnection()
{
    // Closing the socket would otherwise call back into this half-destroyed object.
    m_socket.disconnect(this);
}

void DiscordConnection::show(const std::optional<Activity> &activity)
{
    if (activity == m_wanted) {
        return;
    }
    m_wanted = activity;
    if (m_state == State::Ready) {
        sendActivity();
    } else if (m_state == State::Disconnected) {
        if (m_wanted && !m_retryTimer.isActive()) {
            connectToDiscord();
        } else if (!m_wanted) {
            m_retryTimer.stop();
        }
    }
}

void DiscordConnection::connectToDiscord()
{
    // Discord took the greeting or an activity and never answered.
    if (m_state != State::Disconnected) {
        m_socket.abort();
    }
    if (!m_wanted || m_state != State::Disconnected) {
        return;
    }
    if (!openSocket()) {
        qCDebug(lcPresence) << "Discord is not running";
        retryLater();
        return;
    }
    m_state = State::Greeting;
    m_retryTimer.start();
    send(handshakeOpcode, toBytes({{u"v"_s, protocolVersion}, {u"client_id"_s, m_applicationId}}));
}

bool DiscordConnection::openSocket()
{
    for (const QString &address : std::as_const(m_addresses)) {
        m_socket.connectToServer(address);
        if (m_socket.waitForConnected(static_cast<int>(connectTimeout.count()))) {
            return true;
        }
        m_socket.abort();
    }
    return false;
}

void DiscordConnection::readFrames()
{
    m_received += m_socket.readAll();
    while (m_received.size() >= headerSize) {
        const QByteArrayView header(m_received);
        const auto opcode = qFromLittleEndian<quint32>(header.data());
        const auto length = qFromLittleEndian<quint32>(header.sliced(lengthOffset).data());
        if (length > maxFrameSize) {
            qCWarning(lcPresence) << "Discord sent a frame that is too large";
            m_socket.abort();
            return;
        }
        if (m_received.size() < headerSize + static_cast<qsizetype>(length)) {
            return;
        }
        const QByteArray payload = m_received.sliced(headerSize, length);
        m_received.remove(0, headerSize + static_cast<qsizetype>(length));
        handle(opcode, payload);
    }
}

void DiscordConnection::handle(quint32 opcode, const QByteArray &payload)
{
    switch (opcode) {
    case frameOpcode:
        handleAnswer(QJsonDocument::fromJson(payload).object());
        break;
    case pingOpcode:
        send(pongOpcode, payload);
        break;
    case closeOpcode:
        qCWarning(lcPresence) << "Discord ended the connection:"
                              << QJsonDocument::fromJson(payload).object().value(u"message"_s).toString();
        m_socket.abort();
        break;
    default:
        break;
    }
}

void DiscordConnection::handleAnswer(const QJsonObject &answer)
{
    const QString event = answer.value(u"evt"_s).toString();
    const bool isGreeted = m_state == State::Greeting && event == u"READY";
    const bool isAnswered = m_state == State::Sending;
    if (event == u"ERROR") {
        qCWarning(lcPresence) << "Discord refused the activity:"
                              << answer.value(u"data"_s).toObject().value(u"message"_s).toString();
    }
    if (!isGreeted && !isAnswered) {
        return;
    }
    m_retryTimer.stop();
    m_state = State::Ready;
    if (m_wanted != m_sent) {
        sendActivity();
    } else if (!m_wanted) {
        m_socket.disconnectFromServer();
    }
}

void DiscordConnection::sendActivity()
{
    QJsonObject arguments{{u"pid"_s, QCoreApplication::applicationPid()}};
    if (m_wanted) {
        arguments.insert(u"activity"_s, toJson(*m_wanted));
    }
    m_sent = m_wanted;
    m_state = State::Sending;
    m_retryTimer.start();
    send(frameOpcode,
         toBytes({{u"cmd"_s, u"SET_ACTIVITY"_s}, {u"args"_s, arguments}, {u"nonce"_s, QString::number(++m_requests)}}));
}

void DiscordConnection::send(quint32 opcode, const QByteArray &payload)
{
    std::array<char, headerSize> header{};
    qToLittleEndian(opcode, header.data());
    qToLittleEndian(static_cast<quint32>(payload.size()), std::span(header).subspan(lengthOffset).data());
    // Discord wants a frame in one piece.
    m_socket.write(QByteArray(header.data(), headerSize) + payload);
}

void DiscordConnection::onDisconnected()
{
    m_state = State::Disconnected;
    m_received.clear();
    m_sent.reset();
    m_retryTimer.stop();
    retryLater();
}

void DiscordConnection::retryLater()
{
    if (m_wanted) {
        m_retryTimer.start();
    }
}

} // namespace ao::presence

#include "moc_discordconnection.cpp"
