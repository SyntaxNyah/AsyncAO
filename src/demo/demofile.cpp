// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "demo/demofile.h"

#include "courtroom/playersession.h"

#include <QCoreApplication>
#include <QFile>
#include <QLoggingCategory>
#include <QThread>

#include <algorithm>
#include <ao2/codec.h>
#include <limits>
#include <utility>

namespace ao::demo {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcDemo, "ao.demo", QtInfoMsg)

constexpr QLatin1StringView pauseStart{"wait#"};
constexpr QLatin1StringView charactersStart{"SC#"};
constexpr QLatin1StringView groupStart{"PGS#"};
constexpr QLatin1StringView styleStart{"MEX#"};
constexpr QLatin1StringView messageStart{"MS#"};

template<typename... Packets> bool isAnyOf(const ao2::PacketToClient &packet)
{
    return (std::holds_alternative<Packets>(packet) || ...);
}

// Files made before AO2-Client 2.9.1 have each pause behind the packet it belongs before. demoserver.cpp finds and
// repairs them like this.
QStringList withPausesInPlace(const QStringList &records)
{
    if (records.isEmpty() || !records.constFirst().startsWith(charactersStart)
        || !records.constLast().startsWith(pauseStart)) {
        return records;
    }
    QStringList repaired;
    repaired.reserve(records.size());
    for (const QString &record : records) {
        if (record.startsWith(pauseStart)) {
            repaired.insert(std::clamp<qsizetype>(repaired.size() - 1, 1, repaired.size()), record);
        } else {
            repaired.append(record);
        }
    }
    return repaired;
}

// A packet can have several lines, and ends with "%".
QStringList recordsOf(const QString &text)
{
    QStringList records;
    QString record;
    const auto lines = QStringView(text).split(u'\n');
    for (QStringView line : lines) {
        if (line.endsWith(u'\r')) {
            line.chop(1);
        }
        if (!record.isEmpty()) {
            record += u'\n';
        }
        record += line;
        if (record.endsWith(u'%')) {
            records.append(std::exchange(record, {}));
        }
    }
    return withPausesInPlace(records);
}

milliseconds pauseOf(const QString &record)
{
    // Of somebody who left the computer running.
    constexpr qint64 longest = std::chrono::milliseconds(std::chrono::days(7)).count();
    return milliseconds(std::clamp<qint64>(record.section(u'#', 1, 1).toLongLong(), 0, longest));
}

// Files do not say what the server could do, so everything counts.
courtroom::ServerDetails detailsOf(qsizetype characterCount)
{
    using namespace courtroom::feature;
    return {.hardwareId = {},
            .features = courtroom::ServerFeatures({additiveText, customBlips, customShouts, deskModifiers, effects,
                                                   expandedDeskModifiers, flipping, loopingSounds, messageExtras,
                                                   shownames, verticalOffsets}),
            .characterCount = static_cast<int>(characterCount)};
}

// Turns packets into events the way a player on the server hears of them.
class Reader
{
public:
    Reader();

    void read(const Record &record);
    [[nodiscard]] Demo take();

private:
    template<typename What> void add(What what)
    {
        m_demo.events.append({.time = m_time, .record = m_record, .what = std::move(what)});
    }
    void readPacket(const QString &text);

    Demo m_demo;
    milliseconds m_time{0};
    // How many came before.
    qsizetype m_record = 0;
    qsizetype m_damaged = 0;
    std::shared_ptr<courtroom::PlayerSession> m_player = courtroom::PlayerSession::create(QThread::currentThread());
};

Reader::Reader()
{
    using courtroom::PlayerSession;
    PlayerSession *player = m_player.get();
    // Without a list of them, any character can be right.
    player->setServer(0, std::make_shared<const courtroom::ServerDetails>(detailsOf(std::numeric_limits<int>::max())));
    QObject::connect(player, &PlayerSession::chatMessageReceived, player,
                     [this](const Message &message) { add(message); });
    QObject::connect(player, &PlayerSession::backgroundChanged, player,
                     [this](const courtroom::AreaBackground &background) { add(background); });
    QObject::connect(player, &PlayerSession::songChanged, player, [this](const courtroom::Song &song) { add(song); });
    QObject::connect(player, &PlayerSession::healthChanged, player,
                     [this](ao2::PenaltyBar bar, int value) { add(Health{.bar = bar, .value = value}); });
    QObject::connect(player, &PlayerSession::evidenceChanged, player,
                     [this](const Evidence &evidence) { add(evidence); });
    QObject::connect(player, &PlayerSession::animationPlayed, player,
                     [this](ao2::RTAnimation animation, const QString &name) {
                         add(Announcement{.animation = animation, .name = name});
                     });
    QObject::connect(player, &PlayerSession::testimonyChanged, player,
                     [this](bool isRecording) { add(Testimony{.isRecorded = isRecording}); });
    QObject::connect(player, &PlayerSession::oocReceived, player,
                     [this](const QString &name, const QString &text, bool isFromServer) {
                         add(OocMessage{.name = name, .text = text, .isFromServer = isFromServer});
                     });
}

void Reader::read(const Record &record)
{
    m_time += record.pause;
    for (const QString &packet : record.packets) {
        readPacket(packet);
    }
    ++m_record;
}

void Reader::readPacket(const QString &text)
{
    const auto packet = ao2::readPacketToClient(text);
    if (!packet) {
        ++m_damaged;
    } else if (const auto *characters = std::get_if<ao2::SC>(&*packet)) {
        m_demo.characters.clear();
        std::ranges::transform(characters->char_data, std::back_inserter(m_demo.characters),
                               &ao2::SCCharDataItem::name);
        m_player->setServer(0,
                            std::make_shared<const courtroom::ServerDetails>(detailsOf(characters->char_data.size())));
    } else if (const auto *assets = std::get_if<ao2::ASS>(&*packet)) {
        m_demo.assets = assets->asset_url;
    } else if (const auto *clock = std::get_if<ao2::TI>(&*packet)) {
        add(*clock);
    } else {
        m_player->receive(*packet);
    }
}

Demo Reader::take()
{
    if (m_damaged > 0) {
        qCInfo(lcDemo) << m_damaged << "packets of the demo cannot be read";
    }
    m_demo.length = m_time;
    const auto isMessage = [](const Event &event) { return std::holds_alternative<Message>(event.what); };
    const auto last = std::ranges::find_if(m_demo.events.crbegin(), m_demo.events.crend(), isMessage);
    if (last != m_demo.events.crend()) {
        m_demo.length = std::max(m_time, last->time + lengthOf(*std::get<Message>(last->what)));
    }
    return std::exchange(m_demo, {});
}

} // namespace

// What a player needs to join and what is only about the player is left out, as in AO2-Client
// (packet_distribution.cpp), and also by what moderators recognise others: people share these files.
std::optional<QString> recordOf(const ao2::PacketToClient &packet)
{
    if (isAnyOf<ao2::decryptor, ao2::IDToClient, ao2::FL, ao2::PN, ao2::SI, ao2::CharsCheck, ao2::SM, ao2::FM, ao2::FA,
                ao2::DONE, ao2::ARUP, ao2::MU, ao2::UM, ao2::BB, ao2::KK, ao2::KB, ao2::BD, ao2::CHECK, ao2::AUTH,
                ao2::CMLToClient, ao2::STLToClient, ao2::APToClient, ao2::PGToClient, ao2::PGI>(packet)) {
        return std::nullopt;
    }
    if (const auto *player = std::get_if<ao2::PU>(&packet);
        player != nullptr && player->type == ao2::PlayerDataType::ipid) {
        return std::nullopt;
    }
    const auto text = ao2::writePacket(packet, ao2::WireFormat::Text);
    return text ? std::optional(*text) : std::nullopt;
}

QString recordOf(milliseconds pause)
{
    return pauseStart + QString::number(pause.count()) + u"#%"_s;
}

Script scriptOf(const QString &text)
{
    Script script;
    milliseconds pause{0};
    const QStringList records = recordsOf(text);
    for (const QString &record : records) {
        if (record.startsWith(pauseStart)) {
            pause += pauseOf(record);
            continue;
        }
        const QString before
            = script.isEmpty() ? QString() : script.constLast().packets.value(script.constLast().packets.size() - 1);
        const bool isStyled = record.startsWith(messageStart) && before.startsWith(styleStart);
        const bool isInGroup
            = (record.startsWith(messageStart) || record.startsWith(styleStart)) && before.startsWith(groupStart);
        if (isStyled || isInGroup) {
            script.last().pause += std::exchange(pause, {});
            script.last().packets.append(record);
        } else {
            script.append({.pause = std::exchange(pause, {}), .packets = {record}});
        }
    }
    if (pause > milliseconds(0)) {
        script.append({.pause = pause, .packets = {}});
    }
    return script;
}

QString textOf(const Script &script)
{
    QString text;
    milliseconds pause{0};
    for (const Record &record : script) {
        pause += record.pause;
        if (!record.packets.isEmpty() && pause > milliseconds(0)) {
            text += recordOf(std::exchange(pause, {})) + u'\n';
        }
        for (const QString &packet : record.packets) {
            text += packet + u'\n';
        }
    }
    // With a pause at its end, such a file would look like one that needs withPausesInPlace().
    if (pause > milliseconds(0) && !text.startsWith(charactersStart)) {
        text += recordOf(pause) + u'\n';
    }
    return text;
}

std::expected<Demo, QString> readDemo(const Script &script)
{
    Reader reader;
    for (const Record &record : script) {
        reader.read(record);
    }
    Demo demo = reader.take();
    if (demo.events.isEmpty()) {
        return std::unexpected(QCoreApplication::translate("Demo", "There is nothing in it that can be played."));
    }
    return demo;
}

std::expected<Script, QString> readScriptFile(const QString &path)
{
    // Weeks of a busy server; anything larger is another kind of file.
    constexpr qint64 mostBytes = 256LL * 1024 * 1024;
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    if (file.size() > mostBytes) {
        return std::unexpected(QCoreApplication::translate("Demo", "The file is too large for a demo."));
    }
    return scriptOf(QString::fromUtf8(file.readAll()));
}

std::optional<Words> wordsOf(const Record &record)
{
    const auto packet = ao2::readPacketToClient(record.packets.value(record.packets.size() - 1));
    if (!packet) {
        return std::nullopt;
    }
    if (const auto *message = std::get_if<ao2::MSToClient>(&*packet)) {
        return Words{.name = message->showname, .text = message->message};
    }
    if (const auto *line = std::get_if<ao2::CTToClient>(&*packet)) {
        return Words{.name = line->name, .text = line->message};
    }
    if (const auto *song = std::get_if<ao2::MCToClient>(&*packet)) {
        return Words{.name = song->showname, .text = {}};
    }
    return std::nullopt;
}

std::optional<Record> withWords(const Record &record, const Words &words)
{
    auto packet = ao2::readPacketToClient(record.packets.value(record.packets.size() - 1));
    if (!packet) {
        return std::nullopt;
    }
    if (auto *message = std::get_if<ao2::MSToClient>(&*packet)) {
        message->showname = words.name;
        // Messages have a code of their own for a new line.
        message->message = words.text.value_or(QString()).replace(u'\n', u' ');
    } else if (auto *line = std::get_if<ao2::CTToClient>(&*packet)) {
        line->name = words.name;
        line->message = words.text.value_or(QString());
    } else if (auto *song = std::get_if<ao2::MCToClient>(&*packet)) {
        song->showname = words.name;
    } else {
        return std::nullopt;
    }
    const auto text = ao2::writePacket(*packet, ao2::WireFormat::Text);
    if (!text) {
        return std::nullopt;
    }
    Record changed = record;
    changed.packets.last() = *text;
    return changed;
}

} // namespace ao::demo
