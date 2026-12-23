#pragma once

#include "update/version.h"

#include <QByteArray>
#include <QList>
#include <QString>
#include <QUrl>

#include <expected>
#include <optional>

namespace ao::update {

struct Asset
{
    QString name;
    QUrl url;
};

// One release as GitHub describes it. Releases whose tag is no version are left out by the parser.
struct Release
{
    Version version;
    QString tag;
    QString notes;
    QUrl page;
    bool isPrerelease = false;
    QList<Asset> assets;
};

// The release to move to.
struct Offer
{
    // The tag without its v.
    QString version;
    QString notes;
    QUrl page;
    bool isPrerelease = false;
    QString assetName;
    QUrl asset;
    // Empty when the release has no checksums, and then it is not installed.
    QUrl sums;
};

// The one asset that this build can install from; empty when there is none for this system.
// The system and processor are those of QSysInfo::kernelType() and buildCpuArchitecture().
[[nodiscard]] QString assetNameFor(QStringView system, QStringView processor);

[[nodiscard]] std::expected<QList<Release>, QString> parseReleases(const QByteArray &json);

// Releases without the asset are not looked at. A stable version only moves up. A pre-release moves to the highest
// stable release above it, else to the newest one. Without pre-releases only stable releases count.
[[nodiscard]] std::optional<Offer> chooseRelease(const QList<Release> &releases, const Version &current,
                                                 bool includePrereleases, const QString &assetName);

// The SHA-256 that the list of sums gives for this file name.
[[nodiscard]] std::optional<QByteArray> parseSums(const QByteArray &sums, const QString &assetName);

// A piece of the release notes, which are shown as plain text.
struct NoteBlock
{
    enum class Kind {
        Heading,
        Item,
        Paragraph,
    };

    Kind kind = Kind::Paragraph;
    QString text;
    bool operator==(const NoteBlock &) const = default;
};

[[nodiscard]] QList<NoteBlock> parseNotes(const QString &notes);

} // namespace ao::update
