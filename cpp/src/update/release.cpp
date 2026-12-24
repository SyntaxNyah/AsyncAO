#include "update/release.h"

#include <QCoreApplication>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>

#include <algorithm>
#include <array>

namespace ao::update {

using namespace Qt::StringLiterals;

namespace {

struct PlatformAsset
{
    QStringView system;
    QStringView processor;
    QStringView name;
};

constexpr std::array platformAssets{
    PlatformAsset{.system = u"winnt", .processor = u"x86_64", .name = u"AsyncAO-Qt-windows-x86_64.zip"},
    PlatformAsset{.system = u"darwin", .processor = u"arm64", .name = u"AsyncAO-Qt-macos-arm64.zip"},
    PlatformAsset{.system = u"linux", .processor = u"x86_64", .name = u"AsyncAO-Qt-linux-x86_64.AppImage"},
};

constexpr qsizetype longestNotes = qsizetype{64} * 1024;
constexpr qsizetype mostNoteBlocks = 200;
// A SHA-256 written as text.
constexpr qsizetype sumLength = 64;

std::optional<Release> releaseFrom(const QJsonObject &object)
{
    if (object[u"draft"].toBool()) {
        return std::nullopt;
    }
    Release release;
    release.tag = object[u"tag_name"].toString();
    const auto version = parseVersion(release.tag);
    if (!version) {
        return std::nullopt;
    }
    release.version = *version;
    release.notes = object[u"body"].toString().left(longestNotes).trimmed();
    release.page = QUrl(object[u"html_url"].toString(), QUrl::StrictMode);
    release.isPrerelease = object[u"prerelease"].toBool() || version->isPrerelease();
    const QJsonArray assets = object[u"assets"].toArray();
    for (const auto asset : assets) {
        release.assets.append({.name = asset[u"name"].toString(),
                               .url = QUrl(asset[u"browser_download_url"].toString(), QUrl::StrictMode)});
    }
    return release;
}

QUrl urlOf(const Release &release, QStringView name)
{
    const auto found = std::ranges::find(release.assets, name, &Asset::name);
    return found != release.assets.end() ? found->url : QUrl();
}

// Emphasis and code marks only get in the way of plain text.
QString plain(QStringView text)
{
    return text.toString().remove(u"**"_s).remove(u'`').trimmed();
}

constexpr bool isHexDigit(QChar c)
{
    return (c >= u'0' && c <= u'9') || (c >= u'a' && c <= u'f') || (c >= u'A' && c <= u'F');
}

// The text of a list item, or nothing when the line is none.
std::optional<QStringView> itemText(QStringView line)
{
    if (line.startsWith(u"- ") || line.startsWith(u"* ") || line.startsWith(u"+ ")) {
        return line.sliced(2);
    }
    qsizetype digits = 0;
    while (digits < line.size() && line.at(digits).isDigit()) {
        ++digits;
    }
    if (digits > 0 && line.sliced(digits).startsWith(u". ")) {
        return line.sliced(digits + 2);
    }
    return std::nullopt;
}

} // namespace

QString assetNameFor(QStringView system, QStringView processor)
{
    for (const PlatformAsset &asset : platformAssets) {
        if (asset.system == system && asset.processor == processor) {
            return asset.name.toString();
        }
    }
    return {};
}

std::expected<QList<Release>, QString> parseReleases(const QByteArray &json)
{
    const QJsonDocument document = QJsonDocument::fromJson(json);
    if (!document.isArray()) {
        return std::unexpected(QCoreApplication::translate("Updater", "The list of releases cannot be read."));
    }
    QList<Release> releases;
    const QJsonArray rows = document.array();
    for (const auto row : rows) {
        if (auto release = releaseFrom(row.toObject())) {
            releases.append(std::move(*release));
        }
    }
    return releases;
}

std::optional<Offer> chooseRelease(const QList<Release> &releases, const Version &current, bool includePrereleases,
                                   const QString &assetName)
{
    QList<const Release *> usable;
    for (const Release &release : releases) {
        if (!assetName.isEmpty() && !urlOf(release, assetName).isEmpty()
            && (includePrereleases || !release.isPrerelease)) {
            usable.append(&release);
        }
    }
    const auto lower = [](const Release *a, const Release *b) { return a->version < b->version; };

    QList<const Release *> above;
    for (const Release *release : std::as_const(usable)) {
        if (release->version > current && (!current.isPrerelease() || !release->isPrerelease)) {
            above.append(release);
        }
    }
    const Release *chosen = nullptr;
    if (!above.isEmpty()) {
        chosen = *std::ranges::max_element(above, lower);
    } else if (current.isPrerelease() && !usable.isEmpty() && usable.constFirst()->version != current) {
        // The newest, which can be the way back to a lower stable release.
        chosen = usable.constFirst();
    }
    if (chosen == nullptr) {
        return std::nullopt;
    }
    QStringView version = chosen->tag;
    if (version.startsWith(u'v') || version.startsWith(u'V')) {
        version = version.sliced(1);
    }
    return Offer{.version = version.toString(),
                 .notes = chosen->notes,
                 .page = chosen->page,
                 .isPrerelease = chosen->isPrerelease,
                 .assetName = assetName,
                 .asset = urlOf(*chosen, assetName),
                 .sums = urlOf(*chosen, u"SHA256SUMS.txt")};
}

std::optional<QByteArray> parseSums(const QByteArray &sums, const QString &assetName)
{
    const QString text = QString::fromUtf8(sums);
    const QList<QStringView> lines = QStringView(text).split(u'\n');
    for (const QStringView line : lines) {
        const QStringView trimmed = line.trimmed();
        if (trimmed.size() <= sumLength || !trimmed.at(sumLength).isSpace()) {
            continue;
        }
        QStringView name = trimmed.sliced(sumLength).trimmed();
        // Marks a file that was read as bytes.
        if (name.startsWith(u'*')) {
            name = name.sliced(1);
        }
        name = name.sliced(name.lastIndexOf(u'/') + 1);
        if (name != assetName) {
            continue;
        }
        const QStringView hex = trimmed.first(sumLength);
        // fromHex() skips what is no digit instead of refusing it.
        if (std::ranges::all_of(hex, isHexDigit)) {
            return QByteArray::fromHex(hex.toLatin1());
        }
    }
    return std::nullopt;
}

QList<NoteBlock> parseNotes(const QString &notes)
{
    QList<NoteBlock> blocks;
    // Lines without a blank line between them are one paragraph or item.
    bool continues = false;
    const QList<QStringView> lines = QStringView(notes).split(u'\n');
    for (const QStringView raw : lines) {
        const QStringView line = raw.trimmed();
        qsizetype marks = 0;
        while (marks < line.size() && line.at(marks) == u'#') {
            ++marks;
        }
        std::optional<NoteBlock> block;
        if (marks > 0 && marks < line.size() && line.at(marks) == u' ') {
            block = NoteBlock{.kind = NoteBlock::Kind::Heading, .text = plain(line.sliced(marks))};
        } else if (const auto item = itemText(line)) {
            block = NoteBlock{.kind = NoteBlock::Kind::Item, .text = plain(*item)};
        } else if (!line.isEmpty() && continues) {
            blocks.last().text += u' ' + plain(line);
            continue;
        } else if (!line.isEmpty()) {
            block = NoteBlock{.kind = NoteBlock::Kind::Paragraph, .text = plain(line)};
        }
        continues = block && block->kind != NoteBlock::Kind::Heading;
        if (block && !block->text.isEmpty()) {
            if (blocks.size() == mostNoteBlocks) {
                break;
            }
            blocks.append(std::move(*block));
        } else {
            continues = false;
        }
    }
    return blocks;
}

} // namespace ao::update
