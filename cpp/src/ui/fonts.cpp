#include "ui/fonts.h"

#include <QCryptographicHash>
#include <QFontDatabase>
#include <QGuiApplication>
#include <QtEndian>

#include <algorithm>
#include <array>
#include <cstdlib>
#include <optional>
#include <tuple>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// The layout of a TrueType or OpenType file: a header, one record for each table, and the tables.
constexpr qsizetype headerSize = 12;
constexpr qsizetype tableCountOffset = 4;
constexpr qsizetype recordSize = 16;
constexpr qsizetype checksumOffset = 4;
constexpr qsizetype placeOffset = 8;
constexpr qsizetype lengthOffset = 12;
constexpr qsizetype wordSize = 4;
constexpr quint32 trueTypeVersion = 0x00010000;

template<typename Number> void append(QByteArray &bytes, Number number)
{
    std::array<char, sizeof(Number)> big{};
    qToBigEndian(number, big.data());
    bytes.append(big.data(), big.size());
}

// A "name" table that calls the font only by this family.
QByteArray nameTable(const QString &family)
{
    constexpr std::array<quint16, 4> nameIds{1, 2, 4, 6};
    constexpr quint16 subfamilyId = 2;
    constexpr quint16 windowsPlatform = 3;
    constexpr quint16 unicodeEncoding = 1;
    constexpr quint16 englishLanguage = 0x409;
    constexpr quint16 tableHeaderSize = 6;
    constexpr quint16 nameRecordSize = 12;

    QByteArray records;
    QByteArray strings;
    for (const quint16 id : nameIds) {
        const QString text = id == subfamilyId ? u"Regular"_s : family;
        const auto start = static_cast<quint16>(strings.size());
        for (const QChar letter : text) {
            append(strings, static_cast<quint16>(letter.unicode()));
        }
        for (const quint16 value : {windowsPlatform, unicodeEncoding, englishLanguage, id,
                                    static_cast<quint16>(strings.size() - start), start}) {
            append(records, value);
        }
    }
    QByteArray table;
    append(table, quint16{0});
    append(table, static_cast<quint16>(nameIds.size()));
    append(table, static_cast<quint16>(tableHeaderSize + (nameRecordSize * nameIds.size())));
    return table + records + strings;
}

quint32 checksumOf(QByteArray table)
{
    table.append((wordSize - (table.size() % wordSize)) % wordSize, '\0');
    quint32 sum = 0;
    for (qsizetype i = 0; i < table.size(); i += wordSize) {
        sum += qFromBigEndian<quint32>(table.sliced(i, wordSize).constData());
    }
    return sum;
}

// The font with another name; nothing when it is not a font of this kind.
std::optional<QByteArray> renamed(QByteArray font, const QString &family)
{
    if (font.size() < headerSize) {
        return std::nullopt;
    }
    const auto version = qFromBigEndian<quint32>(font.constData());
    if (version != trueTypeVersion && !font.startsWith("OTTO") && !font.startsWith("true")) {
        return std::nullopt;
    }
    const qsizetype count = qFromBigEndian<quint16>(font.sliced(tableCountOffset).constData());
    for (qsizetype i = 0; i < count; ++i) {
        const qsizetype record = headerSize + (i * recordSize);
        if (record + recordSize > font.size()) {
            return std::nullopt;
        }
        if (font.sliced(record, wordSize) != "name") {
            continue;
        }
        // The new table goes to the end, and the old one stays where nothing points to it.
        font.append((wordSize - (font.size() % wordSize)) % wordSize, '\0');
        const QByteArray table = nameTable(family);
        QByteArray values;
        append(values, checksumOf(table));
        append(values, static_cast<quint32>(font.size()));
        append(values, static_cast<quint32>(table.size()));
        static_assert(placeOffset == checksumOffset + wordSize && lengthOffset == placeOffset + wordSize);
        font.replace(record + checksumOffset, values.size(), values);
        font.append(table);
        return font;
    }
    return std::nullopt;
}

// Lower is better, as browsers choose among the weights of a family.
std::tuple<int, int> distanceOf(int wanted, int offered)
{
    const bool isLighter = offered < wanted;
    const int distance = std::abs(offered - wanted);
    if (wanted >= QFont::Normal && wanted <= QFont::Medium) {
        // Up to medium first, then lighter ones, then heavier ones.
        if (!isLighter && offered <= QFont::Medium) {
            return {0, distance};
        }
        return {isLighter ? 1 : 2, distance};
    }
    const bool isPreferred = wanted < QFont::Normal ? offered <= wanted : offered >= wanted;
    return {isPreferred ? 0 : 1, distance};
}

const FontFace *bestFace(const QList<FontFace> &faces, const QString &name, const QFont &font)
{
    const auto rank = [&font](const FontFace &face) {
        return std::tuple(face.isItalic() != font.italic(), distanceOf(font.weight(), face.weight()));
    };
    const FontFace *best = nullptr;
    for (const FontFace &face : faces) {
        if (face.name().compare(name, Qt::CaseInsensitive) == 0 && (best == nullptr || rank(face) < rank(*best))) {
            best = &face;
        }
    }
    return best;
}

} // namespace

std::expected<FontFace, QString> FontFace::add(const QByteArray &font, const QString &name, int weight, bool isItalic)
{
    constexpr qsizetype hashLetters = 16;
    const QByteArray hash = QCryptographicHash::hash(font, QCryptographicHash::Sha1).toHex().first(hashLetters);
    const QString family = u"theme font "_s + QString::fromLatin1(hash);
    const auto own = renamed(font, family);
    if (!own) {
        return std::unexpected(u"is not a TrueType or OpenType font"_s);
    }
    const int id = QFontDatabase::addApplicationFontFromData(*own);
    if (id < 0) {
        return std::unexpected(u"cannot be read"_s);
    }
    FontFace face;
    face.m_family = std::shared_ptr<const QString>(new QString(family), [id](const QString *text) {
        // Fonts cannot be taken back once the application is gone.
        if (qGuiApp != nullptr) {
            QFontDatabase::removeApplicationFont(id);
        }
        delete text;
    });
    face.m_name = name;
    face.m_weight = weight;
    face.m_isItalic = isItalic;
    return face;
}

QFont withFaces(const QFont &font, const QList<FontFace> &faces)
{
    QStringList families = font.families();
    const FontFace *first = nullptr;
    for (qsizetype i = 0; i < families.size(); ++i) {
        if (const FontFace *face = bestFace(faces, families.at(i), font)) {
            families[i] = face->family();
            first = i == 0 ? face : first;
        }
    }
    QFont result = font;
    result.setFamilies(families);
    if (first != nullptr) {
        // Qt makes a font bolder or slants it when asked; a face that already is must not be asked.
        const bool lacksWeight = font.weight() >= QFont::DemiBold && first->weight() < QFont::DemiBold;
        result.setWeight(lacksWeight ? font.weight() : QFont::Normal);
        result.setItalic(font.italic() && !first->isItalic());
    }
    return result;
}

} // namespace ao::ui
