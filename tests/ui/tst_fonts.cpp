// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/fonts.h"
#include "ui/screen.h"
#include "ui/style.h"

#include <QFile>
#include <QFontDatabase>
#include <QFontInfo>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>
#include <QtEndian>

#include <memory>
#include <utility>

using namespace Qt::StringLiterals;
using namespace ao::ui;

namespace {

constexpr QSize pageSize(800, 200);

QByteArray testFont()
{
    QFile file(QStringLiteral(TEST_FONT));
    return file.open(QIODevice::ReadOnly) ? file.readAll() : QByteArray();
}

// The same font as a WOFF file.
QByteArray woffFont()
{
    const QByteArray font = testFont();
    const auto big = [](auto number) {
        QByteArray bytes(sizeof(number), '\0');
        qToBigEndian(number, bytes.data());
        return bytes;
    };
    const auto count = qFromBigEndian<quint16>(font.sliced(4).constData());
    QByteArray records;
    QByteArray tables;
    for (qsizetype i = 0; std::cmp_less(i, count); ++i) {
        const QByteArray record = font.sliced(12 + (i * 16), 16);
        const QByteArray table = font.sliced(qFromBigEndian<quint32>(record.sliced(8).constData()),
                                             qFromBigEndian<quint32>(record.sliced(12).constData()));
        // Without the size that Qt puts in front. A table that would not get smaller stays as it is.
        const QByteArray packed = qCompress(table).sliced(4);
        const QByteArray &stored = packed.size() < table.size() ? packed : table;
        records += record.first(4) + big(static_cast<quint32>(44 + (count * 20) + tables.size()))
            + big(static_cast<quint32>(stored.size())) + record.sliced(12) + record.sliced(4, 4);
        tables += stored + QByteArray((4 - (stored.size() % 4)) % 4, '\0');
    }
    return QByteArray("wOFF") + font.first(4) + big(static_cast<quint32>(44 + records.size() + tables.size()))
        + big(count) + QByteArray(30, '\0') + records + tables;
}

bool isRegistered(const QString &family)
{
    return QFontDatabase::families().contains(family);
}

} // namespace

// The fonts that themes bring along with @font-face.
class FontsTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void init();

    void theFaceThatFitsBestIsTaken_data();
    void theFaceThatFitsBestIsTaken();
    void otherFamiliesStay();
    void childrenGetTheFontAsWritten();
    void textIsSetInTheThemesFontFromTheStart();
    void theFontsNameMeansNothingOutsideTheTheme();
    void readingAThemeRegistersNoFont();
    void woffFontsAreUnpacked();
    void brokenWoffFontsAreErrors_data();
    void brokenWoffFontsAreErrors();
    void brokenFacesNameFileAndLine_data();
    void brokenFacesNameFileAndLine();

private:
    void write(const QString &name, const QByteArray &content);
    [[nodiscard]] LoadedTheme load(const QString &css, const QString &markup = {});
    // How wide the element is around its text.
    [[nodiscard]] double widthOf(const QString &css);

    std::unique_ptr<QTemporaryDir> m_folder;
};

void FontsTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/fonts"_s));
    QVERIFY(!testFont().isEmpty());
    write(u"fonts/test.otf"_s, testFont());
}

void FontsTest::write(const QString &name, const QByteArray &content)
{
    QFile file(m_folder->filePath(u"theme/"_s + name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

LoadedTheme FontsTest::load(const QString &css, const QString &markup)
{
    write(u"style.css"_s, css.toUtf8());
    write(u"layout.html"_s,
          u"<html><head><link rel=\"stylesheet\" href=\"style.css\"></head><body><screen name=\"test\">%1</screen>"
          "</body></html>"_s.arg(markup)
              .toUtf8());
    return loadTheme(m_folder->filePath(u"theme"_s));
}

double FontsTest::widthOf(const QString &css)
{
    const QString base = u"screen { display: flex; flex-direction: column; align-items: flex-start; }"
                         "div { font-size: 40px; }"_s;
    const LoadedTheme theme = load(base + css, u"<div id=\"text\">Objection! Hold it!</div>"_s);
    if (!theme) {
        qWarning() << theme.error().file << theme.error().line << theme.error().message;
        return 0;
    }
    QQuickWindow window;
    window.resize(pageSize);
    auto *screen = new Screen(*theme, u"test"_s, {}, window.contentItem());
    screen->setSize(pageSize);
    screen->ensurePolished();
    const ElementItem *item = screen->item(u"text"_s);
    return item != nullptr ? item->width() : 0;
}

void FontsTest::theFaceThatFitsBestIsTaken_data()
{
    QTest::addColumn<int>("weight");
    QTest::addColumn<bool>("isItalic");
    QTest::addColumn<int>("face");
    QTest::addColumn<int>("askedWeight");
    QTest::addColumn<bool>("askedItalic");

    // The faces: 0 light (300), 1 regular (400), 2 bold (700), 3 italic (400).
    QTest::newRow("regular") << 400 << false << 1 << 400 << false;
    QTest::newRow("bold") << 700 << false << 2 << 400 << false;
    QTest::newRow("heavier than all") << 900 << false << 2 << 400 << false;
    QTest::newRow("thin") << 100 << false << 0 << 400 << false;
    QTest::newRow("medium takes regular") << 500 << false << 1 << 400 << false;
    QTest::newRow("semi-bold takes bold") << 600 << false << 2 << 400 << false;
    QTest::newRow("italic") << 400 << true << 3 << 400 << false;
    // Only the italic face is regular, so Qt has to make it bold.
    QTest::newRow("bold italic") << 700 << true << 3 << 700 << false;
}

void FontsTest::theFaceThatFitsBestIsTaken()
{
    QFETCH(int, weight);
    QFETCH(bool, isItalic);
    QFETCH(int, face);
    QFETCH(int, askedWeight);
    QFETCH(bool, askedItalic);
    // One file for each would give each one its own name; a byte after the end is enough for that here.
    QList<FontFace> faces;
    const QList<std::pair<int, bool>> made{{300, false}, {400, false}, {700, false}, {400, true}};
    for (const auto &[faceWeight, faceItalic] : made) {
        const auto added
            = FontFace::read(testFont() + QByteArray(faces.size() + 1, ' '), u"Title"_s, faceWeight, faceItalic);
        QVERIFY2(added.has_value(), qPrintable(added.has_value() ? QString() : added.error()));
        faces.append(*added);
    }
    QFont font;
    font.setFamilies({u"title"_s});
    font.setWeight(static_cast<QFont::Weight>(weight));
    font.setItalic(isItalic);

    const QFont result = withFaces(font, faces);

    QCOMPARE(result.families(), QStringList{faces.at(face).family()});
    QCOMPARE(static_cast<int>(result.weight()), askedWeight);
    QCOMPARE(result.italic(), askedItalic);
}

void FontsTest::otherFamiliesStay()
{
    const auto face = FontFace::read(testFont(), u"Title"_s, QFont::Normal, false);
    QVERIFY(face.has_value());
    QFont font;
    font.setFamilies({u"Arial"_s, u"Title"_s});
    font.setWeight(QFont::Bold);

    const QFont result = withFaces(font, {*face});

    const QStringList expected{u"Arial"_s, face->family()};
    QCOMPARE(result.families(), expected);
    // Arial comes first, so it is asked for what was written.
    QCOMPARE(result.weight(), QFont::Bold);
}

// One face can stand for several weights, but a child with another family needs the weight that was written.
void FontsTest::childrenGetTheFontAsWritten()
{
    ComputedStyle normal;
    normal.writtenFont = normal.font;
    ComputedStyle bold = normal;
    bold.writtenFont->setWeight(QFont::Bold);

    QVERIFY(passOnTheSame(normal, normal));
    QVERIFY(!passOnTheSame(normal, bold));
}

void FontsTest::textIsSetInTheThemesFontFromTheStart()
{
    const QString face = u"@font-face { font-family: \"Title\"; src: url(fonts/test.otf) format(\"opentype\"); }"_s;

    const double usual = widthOf(u"div { font-family: Title; }"_s);
    const double own = widthOf(face + u"div { font-family: Title; }"_s);
    const double inherited = widthOf(face + u"screen { font-family: \"title\"; }"_s);
    const double bold = widthOf(face + u"screen { font-family: Title; } div { font-weight: bold; }"_s);
    const double unnamed = widthOf(face);

    QVERIFY(usual > 0);
    QVERIFY(own > usual);
    QCOMPARE(inherited, own);
    QVERIFY(bold >= own);
    // A face that nothing names changes nothing.
    QCOMPARE(unnamed, widthOf({}));
}

void FontsTest::theFontsNameMeansNothingOutsideTheTheme()
{
    LoadedTheme theme = load(u"@font-face { font-family: Title; src: url(fonts/test.otf); }"_s);
    QVERIFY(theme.has_value());
    QVERIFY((*theme)->faces != nullptr);
    const QString family = (*theme)->faces->constFirst().family();

    QVERIFY(isRegistered(family));
    QVERIFY(!isRegistered(u"Title"_s));
    QVERIFY(!isRegistered(u"OpenDyslexic"_s));

    theme = load({});

    QVERIFY(!isRegistered(family));
}

// It is read on another thread, which must leave the fonts of the program alone.
void FontsTest::readingAThemeRegistersNoFont()
{
    QVERIFY(load(u"@font-face { font-family: Title; src: url(fonts/test.otf); }"_s).has_value());
    const ao::ui::ReadTheme read = ao::ui::readTheme(m_folder->filePath(u"theme"_s));
    QVERIFY(read.has_value());
    QCOMPARE(read->faces.size(), 1);
    const QString family = read->faces.constFirst().face.family();
    QVERIFY(!isRegistered(family));

    const LoadedTheme theme = ao::ui::finishTheme(read);
    QVERIFY(theme.has_value());
    QVERIFY(isRegistered(family));
}

void FontsTest::woffFontsAreUnpacked()
{
    write(u"fonts/test.woff"_s, woffFont());
    const QString css = u"@font-face { font-family: Test; src: url(fonts/test.%1); } #text { font-family: Test; }"_s;
    const double width = widthOf(css.arg(u"woff"_s));
    QVERIFY(width > 0);
    QCOMPARE(width, widthOf(css.arg(u"otf"_s)));
}

void FontsTest::brokenWoffFontsAreErrors_data()
{
    QTest::addColumn<QByteArray>("font");
    const QByteArray whole = woffFont();
    QTest::newRow("header only") << QByteArray("wOFF");
    QTest::newRow("cut off") << whole.first(whole.size() / 2);
    QByteArray changed = whole;
    changed.replace(2000, 200, QByteArray(200, 'x'));
    QTest::newRow("broken table") << changed;
    QByteArray large = whole;
    large.replace(44 + 12, 4, QByteArray(4, '\x7f'));
    QTest::newRow("a table that says it is huge") << large;
    QTest::newRow("WOFF2") << QByteArray("wOF2") + whole;
}

void FontsTest::brokenWoffFontsAreErrors()
{
    QFETCH(QByteArray, font);
    write(u"fonts/test.woff"_s, font);
    QVERIFY(!load(u"@font-face { font-family: Test; src: url(fonts/test.woff); }"_s).has_value());
}

void FontsTest::brokenFacesNameFileAndLine_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<int>("line");

    const auto row = [](const char *name, const char *descriptors, int line) {
        QTest::newRow(name) << u"\n@font-face {\n %1 }"_s.arg(QString::fromLatin1(descriptors)) << line;
    };
    row("no name", "src: url(fonts/test.otf)", 2);
    row("no source", "font-family: A", 2);
    row("missing file", "font-family: A; src: url(fonts/none.otf)", 2);
    row("outside the folder", "font-family: A; src: url(../secret.otf)", 2);
    row("not a font", "font-family: A; src: url(style.css)", 2);
    row("compressed for the web", "font-family: A; src: url(fonts/web.woff2)", 2);
    row("cut off", "font-family: A; src: url(fonts/cut.otf)", 2);
    row("unknown weight", "font-family: A; font-weight: heavy; src: url(fonts/test.otf)", 2);
    row("unknown style", "font-family: A; font-style: slanted; src: url(fonts/test.otf)", 2);
    row("unknown descriptor", "font-family: A; size-adjust: 90%; src: url(fonts/test.otf)", 3);
}

void FontsTest::brokenFacesNameFileAndLine()
{
    QFETCH(QString, css);
    QFETCH(int, line);
    write(u"fonts/web.woff2"_s, QByteArray("wOF2\0\1\0\0", 8) + QByteArray(64, '\0'));
    write(u"fonts/cut.otf"_s, testFont().first(100));

    const LoadedTheme theme = load(css);

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file.section(u'/', -1), u"style.css"_s);
    QCOMPARE(theme.error().line, line);
    QVERIFY(!theme.error().message.isEmpty());
}

QTEST_MAIN(FontsTest)

#include "tst_fonts.moc"
