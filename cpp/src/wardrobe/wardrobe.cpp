#include "wardrobe/wardrobe.h"

#include "config/damagedfile.h"

#include <QFile>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QLoggingCategory>
#include <QSaveFile>
#include <QSet>
#include <QtConcurrentRun>

#include <algorithm>
#include <chrono>

namespace ao::wardrobe {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcWardrobe, "ao.wardrobe", QtInfoMsg)

// Dragging and adding many changes it often, but is only worth one file.
constexpr std::chrono::seconds saveDelay{1};
constexpr qint64 largestFile = qint64{16} * 1024 * 1024;
constexpr qsizetype longestCharacter = 256;
constexpr qsizetype longestLook = 64;

constexpr QLatin1StringView entriesKey{"entries"};
constexpr QLatin1StringView foldersKey{"folders"};
constexpr QLatin1StringView characterKey{"char"};
constexpr QLatin1StringView nicknameKey{"nickname"};
constexpr QLatin1StringView lastWornKey{"lastWorn"};
constexpr QLatin1StringView idKey{"id"};
constexpr QLatin1StringView nameKey{"name"};
constexpr QLatin1StringView serverKey{"server"};
constexpr QLatin1StringView iconKey{"icon"};
constexpr QLatin1StringView colorKey{"color"};
constexpr QLatin1StringView imageKey{"image"};

// Never cuts a character in two.
QString cut(const QString &text, qsizetype length)
{
    QString trimmed = text.trimmed();
    if (trimmed.size() <= length) {
        return trimmed;
    }
    return trimmed.first(trimmed.at(length - 1).isHighSurrogate() ? length - 1 : length);
}

QString usableNickname(const QString &nickname, const QString &character)
{
    const QString usable = cut(nickname, longestName);
    return usable.compare(character, Qt::CaseInsensitive) == 0 ? QString() : usable;
}

QString usableImage(const QString &image)
{
    const QString name = image.sliced(std::max(image.lastIndexOf(u'/'), image.lastIndexOf(u'\\')) + 1);
    return name == u"." || name == u".." || name.contains(u':') ? QString() : cut(name, longestLook);
}

Folder readFolder(const QJsonObject &object)
{
    return {.id = object.value(idKey).toString(),
            .name = cut(object.value(nameKey).toString(), longestName),
            .server = object.value(serverKey).toString(),
            .icon = cut(object.value(iconKey).toString(), longestLook),
            .color = cut(object.value(colorKey).toString(), longestLook),
            .image = usableImage(object.value(imageKey).toString())};
}

Entry readEntry(const QJsonObject &object, const QSet<QString> &folders)
{
    Entry entry{.character = cut(object.value(characterKey).toString(), longestCharacter),
                .nickname = {},
                .folders = {},
                .lastWorn = {}};
    entry.nickname = usableNickname(object.value(nicknameKey).toString(), entry.character);
    if (const qint64 worn = object.value(lastWornKey).toInteger(); worn > 0) {
        entry.lastWorn = QDateTime::fromSecsSinceEpoch(worn);
    }
    const QJsonArray ids = object.value(foldersKey).toArray();
    for (const auto &item : ids) {
        const QString id = item.toString();
        if (folders.contains(id) && !entry.folders.contains(id)) {
            entry.folders.append(id);
        }
    }
    return entry;
}

// Empty values are left out, as the Go client does.
void setIfAny(QJsonObject &object, QLatin1StringView key, const QString &value)
{
    if (!value.isEmpty()) {
        object.insert(key, value);
    }
}

struct FileContent
{
    Content content;
    bool canSave = true;
};

FileContent readFile(const QString &path)
{
    QFile file(path);
    if (!file.exists()) {
        return {};
    }
    if (!file.open(QIODevice::ReadOnly) || file.size() > largestFile) {
        qCWarning(lcWardrobe).noquote() << path << "could not be read, so changes are not saved" << file.errorString();
        return {.content = {}, .canSave = false};
    }
    const auto content = parseContent(file.readAll());
    if (content) {
        return {.content = *content};
    }
    file.close();
    const QString kept = config::keepDamagedFile(path);
    qCWarning(lcWardrobe).noquote() << path << "is damaged and starts over; the old file"
                                    << (kept.isEmpty() ? u"could not be kept"_s : u"is now "_s + kept);
    return {.content = {}, .canSave = !kept.isEmpty()};
}

void writeFile(const QString &path, const Content &content)
{
    QSaveFile file(path);
    const QByteArray json = toJson(content);
    if (!file.open(QIODevice::WriteOnly) || file.write(json) != json.size() || !file.commit()) {
        qCWarning(lcWardrobe).noquote() << path << "could not be saved:" << file.errorString();
    }
}

// One past the highest number, as ids are not used again.
QString nextId(const QList<Folder> &folders)
{
    qint64 highest = 0;
    for (const Folder &folder : folders) {
        highest = std::max(highest, folder.id.startsWith(u'f') ? folder.id.sliced(1).toLongLong() : 0);
    }
    return u"f%1"_s.arg(highest + 1);
}

} // namespace

std::optional<Content> parseContent(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isObject()) {
        return std::nullopt;
    }
    Content content;
    QSet<QString> ids;
    QSet<QString> names;
    const QJsonArray folders = document.object().value(foldersKey).toArray();
    for (const auto &item : folders) {
        const Folder folder = readFolder(item.toObject());
        const QString name = folder.name.toCaseFolded();
        const bool isUsable
            = !folder.id.isEmpty() && !name.isEmpty() && !ids.contains(folder.id) && !names.contains(name);
        if (isUsable && content.folders.size() < mostFolders) {
            ids.insert(folder.id);
            names.insert(name);
            content.folders.append(folder);
        }
    }
    QSet<QString> characters;
    const QJsonArray entries = document.object().value(entriesKey).toArray();
    for (const auto &item : entries) {
        const Entry entry = readEntry(item.toObject(), ids);
        const QString character = entry.character.toCaseFolded();
        if (!character.isEmpty() && !characters.contains(character) && content.entries.size() < mostEntries) {
            characters.insert(character);
            content.entries.append(entry);
        }
    }
    return content;
}

QByteArray toJson(const Content &content)
{
    QJsonArray entries;
    for (const Entry &entry : content.entries) {
        QJsonObject object{{characterKey, entry.character}};
        setIfAny(object, nicknameKey, entry.nickname);
        if (!entry.folders.isEmpty()) {
            object.insert(foldersKey, QJsonArray::fromStringList(entry.folders));
        }
        if (entry.lastWorn.isValid()) {
            object.insert(lastWornKey, entry.lastWorn.toSecsSinceEpoch());
        }
        entries.append(object);
    }
    QJsonArray folders;
    for (const Folder &folder : content.folders) {
        QJsonObject object{{idKey, folder.id}, {nameKey, folder.name}};
        setIfAny(object, serverKey, folder.server);
        setIfAny(object, iconKey, folder.icon);
        setIfAny(object, colorKey, folder.color);
        setIfAny(object, imageKey, folder.image);
        folders.append(object);
    }
    return QJsonDocument(QJsonObject{{entriesKey, entries}, {foldersKey, folders}}).toJson();
}

Wardrobe::Wardrobe(const QString &file, QObject *parent) : QObject(parent), m_file(file)
{
    // One thread, so that the last save is the one that stays.
    m_writer.setMaxThreadCount(1);
    m_saveTimer.setSingleShot(true);
    m_saveTimer.setInterval(saveDelay);
    connect(&m_saveTimer, &QTimer::timeout, this, &Wardrobe::save);
    QtConcurrent::run(&m_writer, readFile, file).then(this, [this](const FileContent &read) {
        m_content = read.content;
        m_canSave = read.canSave;
        m_isLoaded = true;
        Q_EMIT changed();
    });
}

Wardrobe::~Wardrobe()
{
    if (m_saveTimer.isActive()) {
        save();
    }
    m_writer.waitForDone();
}

void Wardrobe::save()
{
    m_saveTimer.stop();
    if (m_canSave) {
        m_writer.start([file = m_file, content = m_content] { writeFile(file, content); });
    }
}

void Wardrobe::change()
{
    m_saveTimer.start();
    Q_EMIT changed();
}

qsizetype Wardrobe::entryPlace(const QString &character) const
{
    const auto isIt
        = [&character](const Entry &entry) { return entry.character.compare(character, Qt::CaseInsensitive) == 0; };
    const auto entry = std::ranges::find_if(m_content.entries, isIt);
    return entry == m_content.entries.end() ? -1 : entry - m_content.entries.begin();
}

qsizetype Wardrobe::folderPlace(const QString &id) const
{
    const auto folder = std::ranges::find(m_content.folders, id, &Folder::id);
    return folder == m_content.folders.end() ? -1 : folder - m_content.folders.begin();
}

qsizetype Wardrobe::add(const QStringList &characters, const QString &folder)
{
    if (!m_isLoaded) {
        return 0;
    }
    const QStringList folders = folderPlace(folder) < 0 ? QStringList() : QStringList(folder);
    QSet<QString> known;
    for (const Entry &entry : std::as_const(m_content.entries)) {
        known.insert(entry.character.toCaseFolded());
    }
    const qsizetype before = m_content.entries.size();
    for (const QString &name : characters) {
        const QString character = cut(name, longestCharacter);
        const QString folded = character.toCaseFolded();
        if (!character.isEmpty() && !known.contains(folded) && m_content.entries.size() < mostEntries) {
            known.insert(folded);
            m_content.entries.append({.character = character, .nickname = {}, .folders = folders, .lastWorn = {}});
        }
    }
    const qsizetype added = m_content.entries.size() - before;
    if (added > 0) {
        change();
    }
    return added;
}

void Wardrobe::remove(const QString &character)
{
    if (const qsizetype place = entryPlace(character); place >= 0) {
        m_content.entries.removeAt(place);
        change();
    }
}

void Wardrobe::move(const QString &character, const QString &target)
{
    const qsizetype from = entryPlace(character);
    const qsizetype to = entryPlace(target);
    if (from >= 0 && to >= 0 && from != to) {
        m_content.entries.move(from, to);
        change();
    }
}

void Wardrobe::setNickname(const QString &character, const QString &nickname)
{
    const qsizetype place = entryPlace(character);
    if (place < 0) {
        return;
    }
    Entry &entry = m_content.entries[place];
    const QString usable = usableNickname(nickname, entry.character);
    if (entry.nickname != usable) {
        entry.nickname = usable;
        change();
    }
}

void Wardrobe::setWorn(const QString &character, const QDateTime &when)
{
    if (const qsizetype place = entryPlace(character); place >= 0) {
        m_content.entries[place].lastWorn = when;
        change();
    }
}

void Wardrobe::addToFolder(const QString &character, const QString &folder)
{
    moveToFolder(character, {}, folder);
}

void Wardrobe::removeFromFolder(const QString &character, const QString &folder)
{
    moveToFolder(character, folder, {});
}

void Wardrobe::removeFromAllFolders(const QString &character)
{
    const qsizetype place = entryPlace(character);
    if (place >= 0 && !m_content.entries.at(place).folders.isEmpty()) {
        m_content.entries[place].folders.clear();
        change();
    }
}

void Wardrobe::moveToFolder(const QString &character, const QString &from, const QString &to)
{
    const qsizetype place = entryPlace(character);
    if (place < 0 || from == to) {
        return;
    }
    QStringList folders = m_content.entries.at(place).folders;
    folders.removeAll(from);
    if (folderPlace(to) >= 0 && !folders.contains(to)) {
        folders.append(to);
    }
    if (folders != m_content.entries.at(place).folders) {
        m_content.entries[place].folders = folders;
        change();
    }
}

std::optional<NameProblem> Wardrobe::problemWith(const QString &name, const QString &id) const
{
    const QString usable = cut(name, longestName);
    if (usable.isEmpty()) {
        return NameProblem::Empty;
    }
    const auto hasIt = [&usable, &id](const Folder &folder) {
        return folder.id != id && folder.name.compare(usable, Qt::CaseInsensitive) == 0;
    };
    if (std::ranges::any_of(m_content.folders, hasIt)) {
        return NameProblem::Taken;
    }
    if (id.isEmpty() && m_content.folders.size() >= mostFolders) {
        return NameProblem::TooMany;
    }
    return std::nullopt;
}

std::expected<QString, NameProblem> Wardrobe::addFolder(const QString &name, const QString &server,
                                                        const QString &icon, const QString &color)
{
    if (const auto problem = problemWith(name)) {
        return std::unexpected(*problem);
    }
    if (!m_isLoaded) {
        return std::unexpected(NameProblem::TooMany);
    }
    const Folder folder{.id = nextId(m_content.folders),
                        .name = cut(name, longestName),
                        .server = server,
                        .icon = cut(icon, longestLook),
                        .color = cut(color, longestLook),
                        .image = {}};
    m_content.folders.append(folder);
    change();
    return folder.id;
}

std::optional<NameProblem> Wardrobe::renameFolder(const QString &id, const QString &name)
{
    const qsizetype place = folderPlace(id);
    if (place < 0) {
        return std::nullopt;
    }
    if (const auto problem = problemWith(name, id)) {
        return problem;
    }
    const QString usable = cut(name, longestName);
    if (m_content.folders.at(place).name != usable) {
        m_content.folders[place].name = usable;
        change();
    }
    return std::nullopt;
}

void Wardrobe::deleteFolder(const QString &id, bool keepEntries)
{
    const qsizetype place = folderPlace(id);
    if (place < 0) {
        return;
    }
    m_content.folders.removeAt(place);
    if (!keepEntries) {
        m_content.entries.removeIf([&id](const Entry &entry) { return entry.folders == QStringList(id); });
    }
    for (Entry &entry : m_content.entries) {
        entry.folders.removeAll(id);
    }
    change();
}

void Wardrobe::moveFolder(const QString &id, const QString &target)
{
    const qsizetype from = folderPlace(id);
    const qsizetype to = folderPlace(target);
    if (from >= 0 && to >= 0 && from != to) {
        m_content.folders.move(from, to);
        change();
    }
}

void Wardrobe::setFolderIcon(const QString &id, const QString &icon)
{
    if (const qsizetype place = folderPlace(id); place >= 0) {
        m_content.folders[place].icon = cut(icon, longestLook);
        m_content.folders[place].image.clear();
        change();
    }
}

void Wardrobe::setFolderColor(const QString &id, const QString &color)
{
    if (const qsizetype place = folderPlace(id); place >= 0) {
        m_content.folders[place].color = cut(color, longestLook);
        change();
    }
}

void Wardrobe::setFolderImage(const QString &id, const QString &image)
{
    if (const qsizetype place = folderPlace(id); place >= 0) {
        m_content.folders[place].image = usableImage(image);
        change();
    }
}

} // namespace ao::wardrobe

#include "moc_wardrobe.cpp"
