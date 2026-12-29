// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/screen.h"
#include "ui/theme.h"

#include <QBuffer>
#include <QElapsedTimer>
#include <QFile>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>
#include <QThreadPool>
#include <QtConcurrentRun>

#include <cmath>
#include <memory>

using namespace Qt::StringLiterals;
using ao::ui::ElementItem;
using ao::ui::loadTheme;
using ao::ui::Screen;

namespace {

// Far more than anything that calls itself could work through.
constexpr int veryDeep = 20'000;

QString page(const QString &content, const QString &links = {})
{
    return u"<html><head><link rel=\"stylesheet\" href=\"style.css\">%1</head>\n<body><screen name=\"test\">\n%2\n"
           "</screen></body></html>"_s.arg(links, content);
}

// A PNG of this width.
QByteArray picture(int width)
{
    QImage image(width, 1, QImage::Format_ARGB32);
    image.fill(Qt::red);
    QByteArray file;
    QBuffer buffer(&file);
    buffer.open(QIODevice::WriteOnly);
    image.save(&buffer, "png");
    return file;
}

} // namespace

// Themes come from other players, so nothing in them may crash, freeze or reach anything outside their folder.
class ThemeTest : public QObject
{
    Q_OBJECT

public:
    // The places are the same on every computer then, because elements are drawn on whole pixels.
    static void initMain() { qputenv("QT_ENABLE_HIGHDPI_SCALING", "0"); }

private Q_SLOTS:
    void init();

    void brokenThemesNameFileAndLine_data();
    void brokenThemesNameFileAndLine();
    void filesInFoldersAreFound();
    void theHeadTellsAboutTheTheme();
    void theHeadNamesThePanels();
    void aNewerFormatIsRefused();
    void assetsAreOneValue();
    void nothingTellsWhatIsTyped_data();
    void nothingTellsWhatIsTyped();
    void aSubthemeReplacesLooks();
    void itCanShowThatAPictureIsMissing();
    void aSubthemeCannotHavePages();
    void anUnknownSubthemeIsNone();
    void mistakesInASubthemeNameItsFile();
    void everyPictureGetsItsName();
    void picturesLoadWhileThePoolIsFull();
    void aModuleCanBeUsedTwice();
    void aPageGivesAModuleItsValues();
    void aModuleCanBeHidden();
    void unusualGridsAreLaidOut_data();
    void unusualGridsAreLaidOut();
    void aGridItemThatHidesItsOverflowShrinks();
    void absolutePlacesCountFromInsideTheBorder_data();
    void absolutePlacesCountFromInsideTheBorder();
    void placesCountFromTheRightBox_data();
    void placesCountFromTheRightBox();
    void aRelativeBoxLeavesItsRoom();
    void automaticMarginsTakeTheFreeSpace_data();
    void automaticMarginsTakeTheFreeSpace();
    void flexAndGridPlaceBoxes_data();
    void flexAndGridPlaceBoxes();
    void manyItemsFillHolesQuickly();
    void deepElementsAreLaidOut();
    void longSelectorsAreFast();
    void generatedBoxesFollowTheirElement();
    void aScreenOnlyFollowsItsOwnWindow();

private:
    void write(const QString &name, const QByteArray &content);
    void writeNight();
    void show(const QString &css, const QString &content);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void ThemeTest::init()
{
    m_window.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/modules"_s));
}

void ThemeTest::write(const QString &name, const QByteArray &content)
{
    QFile file(m_folder->filePath(u"theme/"_s + name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

void ThemeTest::show(const QString &css, const QString &content)
{
    m_screen = nullptr;
    write(u"style.css"_s, css.toUtf8());
    write(u"layout.html"_s, page(content).toUtf8());
    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));
    QVERIFY2(theme.has_value(), qPrintable(theme.has_value() ? QString() : theme.error().message));

    constexpr QSize size(800, 600);
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(size);
    m_screen = new Screen(*theme, u"test"_s, {}, m_window->contentItem());
    m_screen->setSize(size);
    m_screen->ensurePolished();
}

void ThemeTest::brokenThemesNameFileAndLine_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QString>("content");
    QTest::addColumn<QString>("file");
    QTest::addColumn<int>("line");

    const auto css = [](const char *name, const QString &text, int line) {
        QTest::newRow(name) << text << QString() << u"style.css"_s << line;
    };
    css("no selector", u"\n{ color: red }"_s, 2);
    css("selector ends too early", u"\n#a > { color: red }"_s, 2);
    css("selector starts too late", u"\n> #a { color: red }"_s, 2);
    css("nested @media", u"@media (max-width: 1px){"_s.repeated(veryDeep), 1);
    css("deep brackets", u"\na { width: %11px%2; }"_s.arg(u"calc("_s.repeated(veryDeep), u")"_s.repeated(veryDeep)), 2);
    css("wrong colour", u"a {\n  color: rgb(a, b, c);\n}"_s, 2);
    css("wrong length", u"a {\n  width: banana;\n}"_s, 2);
    css("divided by zero", u"a {\n  width: calc(10px / 0);\n}"_s, 2);
    css("no colon", u"a {\n  top: 0;\n  color red;\n}"_s, 3);
    css("no value", u"a {\n  top: 0;\n  color: ;\n}"_s, 3);
    css("open comment", u"a { }\n\n/* the end"_s, 3);
    css("keyframe outside", u"@keyframes move {\n  120% { top: 0; }\n}"_s, 2);
    css("grid without end", u"a {\n  grid-column: 100000000;\n}"_s, 2);
    css("too many tracks", u"a {\n  grid-template-columns: repeat(100000000, 1fr);\n}"_s, 2);

    css("area with a corner", u"a {\n  grid-template-areas: 'x x' 'x .';\n}"_s, 2);
    css("uneven areas", u"a {\n  grid-template-areas: 'x x' 'x';\n}"_s, 2);
    css("repeat in repeat", u"a {\n  grid-template-columns: repeat(1000, repeat(1000, 1fr));\n}"_s, 2);
    css("broken picture", u"a {\n  background-image: url(broken.png);\n}"_s, 2);
    css("missing picture", u"a {\n  background-image: url(none.png);\n}"_s, 2);
    css("only names repeated", u"a {\n  grid-template-columns: repeat(2, [a]);\n}"_s, 2);

    const auto markup = [](const char *name, const QString &content) {
        constexpr int contentLine = 3;
        QTest::newRow(name) << QString() << content << u"layout.html"_s << contentLine;
    };
    markup("image outside the folder", u"<img src=\"../secret.png\">"_s);
    markup("image from anywhere", u"<img src=\"C:/secret.png\">"_s);
    markup("image of the program", u"<img src=\":/themes/default/images/mayo.png\">"_s);
    markup("broken image", u"<img src=\"broken.png\">"_s);
    markup("missing image", u"<img src=\"none.png\">"_s);
    QTest::newRow("the first of several broken ones")
        << u"a {\n  background-image: url(broken.png);\n}"_s << u"<img src=\"none.png\">"_s << u"style.css"_s << 2;
    markup("module outside the folder", u"<module src=\"modules/../../secret.html\"></module>"_s);
    markup("missing module", u"<module src=\"modules/none.html\"></module>"_s);
    markup("wrong inline style", u"<div style=\"width: banana\"></div>"_s);
    markup("deep elements", u"<div>"_s.repeated(veryDeep));
    QTest::newRow("module in itself") << QString() << u"<module src=\"modules/self.html\"></module>"_s << u"self.html"_s
                                      << 2;
    QTest::newRow("modules in a circle") << QString() << u"<module src=\"modules/one.html\"></module>"_s
                                         << u"two.html"_s << 1;
    QTest::newRow("module without its value")
        << QString() << u"<module src=\"modules/wants.html\"></module>"_s << u"wants.html"_s << 2;
    markup("value without a use", u"<module src=\"modules/wants.html\" label=\"Save\" other=\"x\"></module>"_s);
}

void ThemeTest::brokenThemesNameFileAndLine()
{
    QFETCH(QString, css);
    QFETCH(QString, content);
    QFETCH(QString, file);
    QFETCH(int, line);
    QFile secret(m_folder->filePath(u"secret.html"_s));
    QVERIFY(secret.open(QIODevice::WriteOnly));
    write(u"style.css"_s, css.toUtf8());
    write(u"layout.html"_s, page(content).toUtf8());
    write(u"broken.png"_s, "\x89PNG\r\n\x1a\nand nothing more");
    write(u"modules/self.html"_s, "<div>\n<module src=\"modules/self.html\"></module></div>");
    write(u"modules/wants.html"_s, "<div>\n<div>{module.label}</div></div>");
    write(u"modules/one.html"_s, "<module src=\"modules/two.html\"></module>");
    write(u"modules/two.html"_s, "<module src=\"modules/one.html\"></module>");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file.section(u'/', -1), file);
    QCOMPARE(theme.error().line, line);
    QVERIFY(!theme.error().message.isEmpty());
}

void ThemeTest::filesInFoldersAreFound()
{
    write(u"style.css"_s, {});
    write(u"modules/more.css"_s, "#a { width: 77px; }");
    write(u"layout.html"_s, page({}, u"<link href=\"./modules/../modules/more.css\">"_s).toUtf8());

    QVERIFY(loadTheme(m_folder->filePath(u"theme"_s)).has_value());
}

namespace {

constexpr int themesWidth = 3;
constexpr int nightsWidth = 9;

constexpr const char *layoutWithNight
    = "<html><head><title>Court &amp; Co</title><meta name=\"author\" content=\"Mia\">"
      "<meta name=\"format\" content=\"2\">"
      "<link rel=\"subtheme\" href=\"subthemes/night/\" title=\"Late\">"
      "<link rel=\"stylesheet\" href=\"styles/one.css\"></head>"
      "<body><screen name=\"test\"><div id=\"a\"></div></screen></body></html>";

} // namespace

void ThemeTest::writeNight()
{
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/styles"_s));
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/subthemes/night/styles"_s));
    write(u"layout.html"_s, layoutWithNight);
    write(u"styles/one.css"_s, "#a { width: 10px; height: 10px; background-image: url(../a.png), url(../b.png); }");
    write(u"a.png"_s, picture(themesWidth));
    write(u"b.png"_s, picture(themesWidth));
}

void ThemeTest::theHeadTellsAboutTheTheme()
{
    writeNight();

    const auto info = ao::ui::readThemeInfo(m_folder->filePath(u"theme"_s));

    QVERIFY(info.has_value());
    QCOMPARE(info->title, u"Court & Co"_s);
    QCOMPARE(info->author, u"Mia"_s);
    QCOMPARE(info->subthemes.size(), 1);
    QCOMPARE(info->subthemes.constFirst().name, u"night"_s);
    QCOMPARE(info->subthemes.constFirst().title, u"Late"_s);
}

void ThemeTest::theHeadNamesThePanels()
{
    const auto panelsOf = [this](const QByteArray &panels) {
        write(u"layout.html"_s, "<html><head>\n" + panels + "</head><body></body></html>");
        return ao::ui::readThemeInfo(m_folder->filePath(u"theme"_s));
    };
    const auto info = panelsOf(R"(<meta name="panel" content="talk" title="Talk" size="420 600" start="window">)"
                               R"(<meta name="panel" content="proof" start="closed" opens="over" shown-by="a b">)");
    QVERIFY(info.has_value());
    const QList<ao::ui::PanelInfo> expected{
        {.name = u"talk"_s, .title = u"Talk"_s, .size = QSize(420, 600), .start = ao::ui::PanelPlace::Window},
        {.name = u"proof"_s,
         .start = ao::ui::PanelPlace::Closed,
         .opens = ao::ui::PanelPlace::Over,
         .shownBy = {u"a"_s, u"b"_s}}};
    QCOMPARE(info->panels, expected);

    for (const QByteArray &wrong :
         {R"(<meta name="panel">)"_ba, R"(<meta name="panel" content="a" start="left">)"_ba,
          R"(<meta name="panel" content="a" opens="tab">)"_ba, R"(<meta name="panel" content="a" size="big">)"_ba,
          R"(<meta name="panel" content="a"><meta name="panel" content="a">)"_ba}) {
        const auto refused = panelsOf(wrong);
        QVERIFY2(!refused.has_value(), wrong.constData());
        QCOMPARE(refused.error().line, 2);
    }
}

void ThemeTest::aNewerFormatIsRefused()
{
    write(u"layout.html"_s, "<html><head>\n<meta name=\"format\" content=\"4\"></head><body></body></html>");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().line, 2);
}

void ThemeTest::assetsAreOneValue()
{
    const auto load = [this](const QByteArray &asset) {
        write(u"layout.html"_s,
              "<html><head></head><body><screen name=\"test\">\n<img asset=\"" + asset + "\"></screen></body></html>");
        return loadTheme(m_folder->filePath(u"theme"_s));
    };

    for (const QByteArray &asset : {"{p.icon}"_ba, "phoenix"_ba}) {
        QVERIFY2(load(asset).has_value(), asset.constData());
    }
    for (const QByteArray &asset : {"https://a.example/misc/x{ooc.text}"_ba, "{a}{b}"_ba, "{a}/b"_ba, "{a"_ba}) {
        const auto refused = load(asset);
        QVERIFY2(!refused.has_value(), asset.constData());
        QCOMPARE(refused.error().line, 2);
    }
}

void ThemeTest::nothingTellsWhatIsTyped_data()
{
    QTest::addColumn<QByteArray>("markup");
    QTest::addColumn<bool>("works");
    QTest::newRow("a sound") << R"(<div sound="sfx-stab" click-sound="sfx-ding"></div>)"_ba << true;
    QTest::newRow("a sound with a value") << "<div sound=\"{ooc.text}\"></div>"_ba << false;
    QTest::newRow("a click with a value") << "<div click-sound=\"x{ooc.text}\"></div>"_ba << false;
    QTest::newRow("a word") << "<div on-click=\"go(there)\"></div>"_ba << true;
    QTest::newRow("a value") << "<div on-click=\"go({ooc.text})\"></div>"_ba << false;
    QTest::newRow("an entry") << "<repeat model=\"a\" as=\"e\"><b on-click=\"go({e.id})\"></b></repeat>"_ba << true;
    QTest::newRow("an entry around it")
        << R"html(<repeat model="a" as="e"><repeat model="b" as="f"><b on-click="go({e.id})"></b></repeat></repeat>)html"_ba
        << true;
    QTest::newRow("an entry after its list")
        << "<repeat model=\"a\" as=\"e\"></repeat><b on-click=\"go({e.id})\"></b>"_ba << false;
    QTest::newRow("two entries") << "<repeat model=\"a\" as=\"e\"><b on-click=\"go({e.a}{e.b})\"></b></repeat>"_ba
                                 << false;
    QTest::newRow("an entry with a word")
        << "<repeat model=\"a\" as=\"e\"><b on-submit=\"go(x{e.id})\"></b></repeat>"_ba << false;
    QTest::newRow("a value as the action")
        << R"(<repeat model="a" as="e"><b on-right-click="{e.id}"></b></repeat>)"_ba << false;
    QTest::newRow("an action without a click") << "<div on-enter=\"go\"></div>"_ba << false;
    QTest::newRow("a preview") << R"(<repeat model="a" as="e"><b preview="{e.id}"></b></repeat>)"_ba << true;
    QTest::newRow("a preview of a value") << "<b preview=\"{ooc.text}\"></b>"_ba << false;
    QTest::newRow("an option") << R"(<select bind="a"><option value="b">B</option></select>)"_ba << true;
    QTest::newRow("an option of a value")
        << R"(<select bind="a"><option value="{ooc.text}">B</option></select>)"_ba << false;
    QTest::newRow("an option that shows a value")
        << "<select bind=\"a\"><option>{ooc.text}</option></select>"_ba << false;
    QTest::newRow("a drag") << "<div drag=\"{ooc.text}\"></div>"_ba << false;
    QTest::newRow("a size") << "<div resize=\"--{ooc.text}\"></div>"_ba << false;
}

void ThemeTest::nothingTellsWhatIsTyped()
{
    QFETCH(const QByteArray, markup);
    QFETCH(const bool, works);
    write(u"layout.html"_s, "<html><head></head><body><screen name=\"test\">\n" + markup + "</screen></body></html>");
    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));
    QCOMPARE(theme.has_value(), works);
    if (!works) {
        QCOMPARE(theme.error().line, 2);
    }
}

void ThemeTest::itCanShowThatAPictureIsMissing()
{
    const auto themeWith = [this](const QByteArray &source) {
        write(u"layout.html"_s,
              "<html><head>\n<meta name=\"missing-picture\" content=\"" + source
                  + "\">\n<link rel=\"subtheme\" href=\"night/\"></head><body></body></html>");
        return m_folder->filePath(u"theme"_s);
    };
    write(u"gone.png"_s, picture(themesWidth));
    QVERIFY(QDir(m_folder->path()).mkpath(u"theme/night"_s));
    write(u"night/gone.png"_s, picture(nightsWidth));

    const auto theme = loadTheme(themeWith("gone.png"));
    QVERIFY(theme.has_value());
    QCOMPARE((*theme)->missingPicture.image(0).width(), themesWidth);
    const auto night = loadTheme(themeWith("gone.png"), {.subtheme = u"night"_s});
    QVERIFY(night.has_value());
    QCOMPARE((*night)->missingPicture.image(0).width(), nightsWidth);

    for (const QByteArray &wrong : {"nowhere.png"_ba, "../gone.png"_ba, ""_ba}) {
        const auto refused = loadTheme(themeWith(wrong));
        QVERIFY(!refused.has_value());
        QCOMPARE(refused.error().line, 2);
    }
}

void ThemeTest::aSubthemeReplacesLooks()
{
    writeNight();
    write(u"subthemes/night/a.png"_s, picture(nightsWidth));
    write(u"subthemes/night/styles/one.css"_s,
          "#a { width: 20px; height: 20px; background-image: url(../a.png), url(../b.png); }");
    write(u"subthemes/night/subtheme.css"_s, "screen[subtheme=night] #a { height: 30px; }");
    const QString folder = m_folder->filePath(u"theme"_s);

    const auto theme = loadTheme(folder, {.subtheme = u"Night"_s});

    QVERIFY2(theme.has_value(), qPrintable(theme.has_value() ? QString() : theme.error().message));
    QCOMPARE((*theme)->subtheme, u"night"_s);
    // The other picture is still the theme's.
    QCOMPARE((*theme)->images.value(folder + u"/a.png"_s).width(), nightsWidth);
    QCOMPARE((*theme)->images.value(folder + u"/b.png"_s).width(), themesWidth);
    QQuickWindow window;
    Screen screen(*theme, u"test"_s, {}, window.contentItem());
    screen.setSize({100, 100});
    screen.ensurePolished();
    QCOMPARE(screen.item(u"a"_s)->size(), QSizeF(20, 30));
}

void ThemeTest::aSubthemeCannotHavePages()
{
    writeNight();
    write(u"subthemes/night/styles/one.html"_s, "<div></div>");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s), {.subtheme = u"night"_s});

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file.section(u'/', -1), u"one.html"_s);
}

void ThemeTest::anUnknownSubthemeIsNone()
{
    writeNight();

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s), {.subtheme = u"dawn"_s});

    QVERIFY(theme.has_value());
    QVERIFY((*theme)->subtheme.isEmpty());
}

void ThemeTest::mistakesInASubthemeNameItsFile()
{
    writeNight();
    write(u"subthemes/night/styles/one.css"_s, "\n#a { width: banana; }");

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s), {.subtheme = u"night"_s});

    QVERIFY(!theme.has_value());
    QCOMPARE(theme.error().file, m_folder->filePath(u"theme/subthemes/night/styles/one.css"_s));
    QCOMPARE(theme.error().line, 2);
}

void ThemeTest::everyPictureGetsItsName()
{
    constexpr int count = 40;
    QString content;
    for (int i = 1; i <= count; ++i) {
        const QString name = u"%1.png"_s.arg(i);
        write(name, picture(i));
        content += u"<img src=\"%1\"><img src=\"%1\">"_s.arg(name);
    }
    write(u"style.css"_s, "a { background-image: url(7.png); }");
    write(u"layout.html"_s, page(content).toUtf8());

    const auto theme = loadTheme(m_folder->filePath(u"theme"_s));

    QVERIFY(theme.has_value());
    for (int i = 1; i <= count; ++i) {
        QCOMPARE((*theme)->images.value(u"%1.png"_s.arg(i)).width(), i);
    }
    constexpr int inStyles = 7;
    QCOMPARE((*theme)->images.value(m_folder->filePath(u"theme/7.png"_s)).width(), inStyles);
}

// The loader itself takes its only thread.
void ThemeTest::picturesLoadWhileThePoolIsFull()
{
    write(u"style.css"_s, {});
    write(u"a.png"_s, picture(1));
    write(u"b.png"_s, picture(2));
    write(u"layout.html"_s, page(u"<img src=\"a.png\"><img src=\"b.png\">"_s).toUtf8());
    QThreadPool &pool = *QThreadPool::globalInstance();
    const int threads = pool.maxThreadCount();
    const auto restore = qScopeGuard([&pool, threads] { pool.setMaxThreadCount(threads); });
    pool.setMaxThreadCount(1);

    const auto theme = QtConcurrent::run([folder = m_folder->filePath(u"theme"_s)] { return loadTheme(folder); });

    QTRY_VERIFY(theme.isFinished());
    QVERIFY(theme.result().has_value());
    QCOMPARE(theme.result().value()->images.size(), 2);
}

void ThemeTest::aModuleCanBeUsedTwice()
{
    write(u"modules/part.html"_s, "<div></div>");

    show({}, u"<module src=\"modules/part.html\"></module><module src=\"modules/part.html\"></module>"_s);
    QVERIFY(m_screen != nullptr);

    constexpr qsizetype screenAndBothParts = 3;
    QCOMPARE(m_screen->findChildren<ElementItem *>().size(), screenAndBothParts);
}

void ThemeTest::aPageGivesAModuleItsValues()
{
    write(u"modules/inner.html"_s, "<div id=\"{module.name}-text\">{module.text}</div>");
    write(u"modules/part.html"_s,
          "<div id=\"{module.name}\" class=\"part {module.look}\" class.on=\"{{module.value}}\" "
          "if=\"{module.value} != 'none'\">"
          "<module src=\"modules/inner.html\" name=\"{module.name}\" text=\"It is {{module.value}}\"></module></div>");

    show(u".strong { width: 10px; } .big.on { height: 20px; }"_s,
         u"<module src=\"modules/part.html\" name=\"a\" look=\"strong big\" value=\"mode\"></module>"
         "<module src=\"modules/part.html\" name=\"b\" look=\"\" value=\"mode\"></module>"_s);
    QVERIFY(m_screen != nullptr);
    m_screen->setValue(u"mode"_s, u"ready"_s);
    m_screen->ensurePolished();

    constexpr QSizeF styled(10, 20);
    QCOMPARE(m_screen->item(u"a"_s)->size(), styled);
    QVERIFY(m_screen->item(u"b"_s)->width() != styled.width());
    QVERIFY(m_screen->item(u"b-text"_s) != nullptr);

    m_screen->setValue(u"mode"_s, u"none"_s);
    m_screen->ensurePolished();
    QCOMPARE(m_screen->item(u"a"_s), nullptr);
}

void ThemeTest::aModuleCanBeHidden()
{
    write(u"modules/part.html"_s, "<div id=\"part\"></div>");

    show({}, u"<module src=\"modules/part.html\" if=\"shown\"></module>"_s);
    QVERIFY(m_screen != nullptr);
    QCOMPARE(m_screen->item(u"part"_s), nullptr);

    m_screen->setValue(u"shown"_s, u"true"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"part"_s) != nullptr);
}

void ThemeTest::unusualGridsAreLaidOut_data()
{
    QTest::addColumn<QString>("columns");
    QTest::addColumn<QString>("place");
    QTest::addColumn<double>("left");
    QTest::addColumn<double>("width");

    // Places as Edge 143 shows them, in a grid of 300 pixels. The columns it adds share the space that is left.
    QTest::newRow("column outside") << u"100px 100px"_s << u"grid-column: 5"_s << 800.0 / 3 << 100.0 / 3;
    QTest::newRow("row and column outside")
        << u"100px 100px"_s << u"grid-row: 1; grid-column: 9"_s << 2000.0 / 7 << 100.0 / 7;
    QTest::newRow("wider than the grid") << u"100px 100px"_s << u"grid-column: span 5"_s << 0.0 << 300.0;
    QTest::newRow("from line to line") << u"50px 50px 50px 50px"_s << u"grid-column: 2 / 4"_s << 50.0 << 100.0;
    QTest::newRow("to the last line") << u"50px 50px 50px 50px"_s << u"grid-column: 2 / -1"_s << 50.0 << 150.0;
    QTest::newRow("from the end") << u"50px 50px 50px 50px"_s << u"grid-column: -3 / -2"_s << 100.0 << 50.0;
    QTest::newRow("before the first line") << u"50px 50px"_s << u"grid-column: -9 / 2"_s << 0.0 << 50.0;
    QTest::newRow("over all repeated ones")
        << u"repeat(auto-fill, minmax(70px, 1fr))"_s << u"grid-column: 1 / -1"_s << 0.0 << 300.0;
    QTest::newRow("fills with nothing") << u"repeat(auto-fill, minmax(0px, 1fr))"_s << QString() << 0.0 << 1.0;
}

void ThemeTest::unusualGridsAreLaidOut()
{
    QFETCH(QString, columns);
    QFETCH(QString, place);
    QFETCH(double, left);
    QFETCH(double, width);

    show(u"#grid { display: grid; width: 300px; grid-template-columns: %1; } #item { %2; }"_s.arg(columns, place),
         u"<div id=\"grid\"><div id=\"item\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    const QRectF found = m_screen->areaOf(u"item"_s).value_or(QRectF());
    QCOMPARE(found.width(), width);
    QCOMPARE(found.x() - m_screen->areaOf(u"grid"_s).value_or(QRectF()).x(), left);
}

// As Edge 143 does it.
void ThemeTest::aGridItemThatHidesItsOverflowShrinks()
{
    show(u"#grid { display: grid; width: 300px; grid-template-columns: 1fr 100px; }"
         " #item { overflow: hidden; } #wide { width: 900px; }"_s,
         u"<div id=\"grid\"><div id=\"item\"><div id=\"wide\"></div></div><div id=\"second\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    constexpr double share = 200;
    QCOMPARE(m_screen->item(u"item"_s)->width(), share);
    QCOMPARE(m_screen->item(u"second"_s)->x(), share);
}

void ThemeTest::absolutePlacesCountFromInsideTheBorder_data()
{
    QTest::addColumn<QString>("place");
    QTest::addColumn<QRectF>("expected");

    // As Edge 143 shows them, in a box of 200 by 60 pixels with a border of 10 and a padding of 5.
    QTest::newRow("top left") << u"left: 3px; top: 4px; width: 20px; height: 10px"_s << QRectF(13, 14, 20, 10);
    QTest::newRow("bottom right") << u"right: 3px; bottom: 4px; width: 20px; height: 10px"_s << QRectF(167, 36, 20, 10);
    QTest::newRow("stretched") << u"right: 0px; top: 0px; bottom: 0px; width: 20px"_s << QRectF(170, 10, 20, 40);
    QTest::newRow("without a top") << u"left: 0px; width: 50%; height: 50%"_s << QRectF(10, 15, 90, 20);
}

void ThemeTest::absolutePlacesCountFromInsideTheBorder()
{
    QFETCH(QString, place);
    QFETCH(QRectF, expected);

    show(
        u"#box { position: relative; width: 200px; height: 60px; border: 10px solid red; padding: 5px; } #item { position: absolute; %1; }"_s
            .arg(place),
        u"<div id=\"box\"><div id=\"item\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    const ElementItem *item = m_screen->item(u"item"_s);
    QCOMPARE(QRectF(item->position(), item->size()), expected);
}

void ThemeTest::placesCountFromTheRightBox_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QPointF>("expected");

    // #outer is at 100, 50 on the page, #inner 20 further inside. The place is that of #item on the page.
    const QString item = u"#item { left: 5px; top: 6px; width: 10px; height: 10px; position: "_s;
    QTest::newRow("static") << item + u"static; }"_s << QPointF(120, 70);
    QTest::newRow("relative") << item + u"relative; }"_s << QPointF(125, 76);
    QTest::newRow("relative from the other side")
        << item + u"relative; left: auto; right: 5px; top: auto; bottom: 6px; }"_s << QPointF(115, 64);
    QTest::newRow("no box has a position") << item + u"absolute; }"_s << QPointF(5, 6);
    QTest::newRow("the box around it") << item + u"absolute; } #inner { position: relative; }"_s << QPointF(125, 76);
    QTest::newRow("one further out") << item + u"absolute; } #outer { position: relative; }"_s << QPointF(105, 56);
    QTest::newRow("one that is turned") << item + u"absolute; } #outer { transform: scale(1); }"_s << QPointF(105, 56);
    QTest::newRow("fixed") << item + u"fixed; } #outer, #inner { position: relative; }"_s << QPointF(5, 6);
}

void ThemeTest::placesCountFromTheRightBox()
{
    QFETCH(QString, css);
    QFETCH(QPointF, expected);

    show(u"screen { display: block; } #outer { margin: 50px 0 0 100px; width: 200px; height: 200px; padding: 20px; }"_s
             + css,
         u"<div id=\"outer\"><div id=\"inner\"><div id=\"item\"></div><div id=\"next\"></div></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    QCOMPARE(m_screen->item(u"item"_s)->mapToItem(m_screen, QPointF()), expected);
}

void ThemeTest::aRelativeBoxLeavesItsRoom()
{
    show(u"#item { position: relative; top: 50px; height: 30px; } #next { height: 10px; }"_s,
         u"<div id=\"box\"><div id=\"item\"></div><div id=\"next\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    QCOMPARE(m_screen->item(u"item"_s)->y(), 50.0);
    QCOMPARE(m_screen->item(u"next"_s)->y(), 30.0);
    QCOMPARE(m_screen->item(u"box"_s)->height(), 40.0);
}

void ThemeTest::automaticMarginsTakeTheFreeSpace_data()
{
    QTest::addColumn<QString>("direction");
    QTest::addColumn<QString>("margin");
    QTest::addColumn<QPointF>("expected");

    // As Edge 143 shows them: the second of two items of 40 by 20 pixels in a box of 300 by 200.
    QTest::newRow("pushed right") << u"row"_s << u"margin-left: auto"_s << QPointF(260, 0);
    QTest::newRow("centred between") << u"row"_s << u"margin-left: auto; margin-right: auto"_s << QPointF(150, 0);
    QTest::newRow("pushed down in a column") << u"column"_s << u"margin-top: auto"_s << QPointF(0, 180);
    QTest::newRow("pushed down in a row") << u"row"_s << u"margin-top: auto"_s << QPointF(40, 180);
}

void ThemeTest::automaticMarginsTakeTheFreeSpace()
{
    QFETCH(QString, direction);
    QFETCH(QString, margin);
    QFETCH(QPointF, expected);

    show(u"#box { display: flex; flex-direction: %1; width: 300px; height: 200px; }"
         "#first, #item { width: 40px; height: 20px; } #item { %2; }"_s.arg(direction, margin),
         u"<div id=\"box\"><div id=\"first\"></div><div id=\"item\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    QCOMPARE(m_screen->item(u"item"_s)->position(), expected);
}

// The places are the ones Edge gives, counted from the corner of the box.
void ThemeTest::flexAndGridPlaceBoxes_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QList<QRectF>>("expected");

    QTest::newRow("lines stretch")
        << u"#box { display: flex; flex-wrap: wrap; width: 100px; height: 100px } #a, #b, #c { width: 60px }"_s
        << QList<QRectF>{{0, 0, 60, 33.328}, {0, 33.328, 60, 33.344}, {0, 66.672, 60, 33.328}};
    QTest::newRow("lines centred")
        << u"#box { display: flex; flex-wrap: wrap; width: 100px; height: 100px; align-content: center } #a, #b, #c { width: 60px; height: 20px }"_s
        << QList<QRectF>{{0, 20, 60, 20}, {0, 40, 60, 20}, {0, 60, 60, 20}};
    QTest::newRow("lines at the end")
        << u"#box { display: flex; flex-wrap: wrap; width: 100px; height: 100px; align-content: flex-end } #a, #b, #c { width: 60px; height: 20px }"_s
        << QList<QRectF>{{0, 40, 60, 20}, {0, 60, 60, 20}, {0, 80, 60, 20}};
    QTest::newRow("lines apart")
        << u"#box { display: flex; flex-wrap: wrap; width: 100px; height: 100px; align-content: space-between } #a, #b, #c { width: 60px; height: 20px }"_s
        << QList<QRectF>{{0, 0, 60, 20}, {0, 40, 60, 20}, {0, 80, 60, 20}};
    QTest::newRow("wrap reverse")
        << u"#box { display: flex; flex-wrap: wrap; width: 100px; height: 100px; flex-wrap: wrap-reverse; align-content: flex-start } #a, #b, #c { width: 60px; height: 20px }"_s
        << QList<QRectF>{{0, 80, 60, 20}, {0, 60, 60, 20}, {0, 40, 60, 20}};
    QTest::newRow("baselines")
        << u"#box { display: flex; width: 100px; align-items: baseline } #a, #b, #c { width: 20px; height: 20px } #b { height: 30px; margin-bottom: 5px } #c { height: 10px; margin-top: 2px }"_s
        << QList<QRectF>{{0, 10, 20, 20}, {20, 0, 20, 30}, {40, 20, 20, 10}};
    QTest::newRow("justify items")
        << u"#box { display: grid; width: 100px; height: 100px; justify-items: center; align-items: end; grid-template-rows: 40px 30px 30px } #a, #b, #c { width: 20px; height: 10px }"_s
        << QList<QRectF>{{40, 30, 20, 10}, {40, 60, 20, 10}, {40, 90, 20, 10}};
    QTest::newRow("justify self")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-rows: 40px 30px 30px } #a, #b, #c { width: 20px; height: 10px } #a { justify-self: end } #b { place-self: end center }"_s
        << QList<QRectF>{{80, 0, 20, 10}, {40, 60, 20, 10}, {0, 70, 20, 10}};
    QTest::newRow("place content")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-columns: 20px 20px; grid-template-rows: 20px 20px; place-content: center space-between } "_s
        << QList<QRectF>{{0, 30, 20, 20}, {80, 30, 20, 20}, {0, 50, 20, 20}};
    QTest::newRow("named lines")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-columns: [left] 30px [middle] 50px [right] 20px; grid-template-rows: repeat(3, [row] 20px) } #a { grid-column: middle / right; grid-row: 2 } #b { grid-column: left; grid-row: row } #c { grid-column: right; grid-row: 3 }"_s
        << QList<QRectF>{{30, 20, 50, 20}, {0, 0, 30, 20}, {80, 40, 20, 20}};
    QTest::newRow("named areas")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-areas: 'head head' 'side main'; grid-template-columns: 30px 70px; grid-template-rows: 25px 75px } #a { grid-area: main } #b { grid-area: head } #c { grid-area: side }"_s
        << QList<QRectF>{{30, 25, 70, 75}, {0, 0, 100, 25}, {0, 25, 30, 75}};
    QTest::newRow("lines of areas")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-areas: 'head head .' 'side main main'; grid-template-columns: 30px 40px 30px; grid-template-rows: 25px 75px } #a { grid-column: main-start / main-end; grid-row: side } #b { grid-area: head } #c { grid-column: 3; grid-row: head-start }"_s
        << QList<QRectF>{{30, 25, 70, 75}, {0, 0, 70, 25}, {70, 0, 30, 25}};
    QTest::newRow("flows by column")
        << u"#box { display: grid; width: 100px; height: 100px; grid-template-rows: 20px 20px; grid-auto-flow: column; grid-auto-columns: 25px; justify-content: start; align-content: start } "_s
        << QList<QRectF>{{0, 0, 25, 20}, {0, 20, 25, 20}, {25, 0, 25, 20}};
    QTest::newRow("automatic rows")
        << u"#box { display: grid; width: 100px; grid-template-columns: 50px 50px; grid-auto-rows: 15px } #c { grid-row: 3 }"_s
        << QList<QRectF>{{0, 0, 50, 15}, {50, 0, 50, 15}, {0, 30, 50, 15}};
    QTest::newRow("dense")
        << u"#box { display: grid; width: 90px; grid-template-columns: repeat(3, 30px); grid-auto-rows: 10px; grid-auto-flow: row dense } #a { grid-column: span 2 } #b { grid-column: span 2 }"_s
        << QList<QRectF>{{0, 0, 60, 10}, {0, 10, 60, 10}, {60, 0, 30, 10}};
    QTest::newRow("after a whole row")
        << u"#box { display: grid; width: 90px; grid-template-columns: repeat(3, 30px); grid-auto-rows: 10px } #b { grid-column: 1 / -1 }"_s
        << QList<QRectF>{{0, 0, 30, 10}, {0, 10, 90, 10}, {0, 20, 30, 10}};
    QTest::newRow("sparse")
        << u"#box { display: grid; width: 90px; grid-template-columns: repeat(3, 30px); grid-auto-rows: 10px } #a { grid-column: span 2 } #b { grid-column: span 2 }"_s
        << QList<QRectF>{{0, 0, 60, 10}, {0, 10, 60, 10}, {60, 10, 30, 10}};
    // There is room for more, but not for this one.
    QTest::newRow("a largest height")
        << u"#box { display: flex; flex-direction: column; width: 100px; height: 200px } #a { flex-basis: 150px; max-height: 40%; margin: 5px 0 } #b { flex: 1 }"_s
        << QList<QRectF>{{0, 5, 100, 80}, {0, 90, 100, 110}, {0, 200, 100, 0}};
    QTest::newRow("a largest width")
        << u"#box { display: flex; width: 200px; height: 20px } #a { flex-basis: 80px; max-width: 50px; margin: 0 10px } #b { flex: 1 }"_s
        << QList<QRectF>{{10, 0, 50, 20}, {70, 0, 130, 20}, {200, 0, 0, 20}};
}

void ThemeTest::flexAndGridPlaceBoxes()
{
    QFETCH(QString, css);
    QFETCH(QList<QRectF>, expected);

    show(css, u"<div id=\"box\"><div id=\"a\"></div><div id=\"b\"></div><div id=\"c\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    const QStringList names{u"a"_s, u"b"_s, u"c"_s};
    for (qsizetype i = 0; i < names.size(); ++i) {
        const QRectF actual = m_screen->areaOf(names.at(i)).value_or(QRectF());
        const QRectF &wanted = expected.at(i);
        // Edge places in 64ths of a pixel.
        constexpr double tolerance = 0.05;
        const bool isThere = std::abs(actual.x() - wanted.x()) < tolerance
            && std::abs(actual.y() - wanted.y()) < tolerance && std::abs(actual.width() - wanted.width()) < tolerance
            && std::abs(actual.height() - wanted.height()) < tolerance;
        QVERIFY2(isThere,
                 qPrintable(u"%1: %2,%3 %4x%5"_s.arg(names.at(i))
                                .arg(actual.x())
                                .arg(actual.y())
                                .arg(actual.width())
                                .arg(actual.height())));
    }
}

// Every item wants two of three columns, which leaves a hole in every row.
void ThemeTest::manyItemsFillHolesQuickly()
{
    constexpr int items = 3'000;
    QElapsedTimer time;
    time.start();

    show(u"#grid { display: grid; grid-template-columns: 1fr 1fr 1fr; grid-auto-flow: dense } "
         "#grid > div { grid-column: span 2; height: 1px }"_s,
         u"<div id=\"grid\">%1</div>"_s.arg(u"<div></div>"_s.repeated(items)));
    QVERIFY(m_screen != nullptr);

    constexpr int generousMs = 20'000;
    QVERIFY(time.elapsed() < generousMs);
}

void ThemeTest::deepElementsAreLaidOut()
{
    constexpr qsizetype pairs = (ao::ui::deepestElement - 4) / 2;

    show(u"#end { width: 50px; height: 5px; }"_s,
         u"<div style=\"display: flex\"><div style=\"display: grid\">"_s.repeated(pairs) + u"<div id=\"end\"></div>"_s
             + u"</div></div>"_s.repeated(pairs));
    QVERIFY(m_screen != nullptr);

    constexpr double height = 5;
    QCOMPARE(m_screen->item(u"end"_s)->height(), height);
}

void ThemeTest::longSelectorsAreFast()
{
    constexpr int parts = 30;
    constexpr int deep = 80;

    // Trying every way to spread the parts over the elements would take years.
    show(u"nothing "_s + u"div "_s.repeated(parts) + u"#end { width: 5px; }"_s,
         u"<div>"_s.repeated(deep) + u"<div id=\"end\"></div>"_s + u"</div>"_s.repeated(deep));
    QVERIFY(m_screen != nullptr);

    QVERIFY(m_screen->item(u"end"_s) != nullptr);
}

void ThemeTest::generatedBoxesFollowTheirElement()
{
    show(u"#a { font-size: 20px; }"
         "#a:hover::before { content: \"a long text\"; }"
         "@media (max-width: 500px) { #a::before { content: \"short\"; } }"_s,
         u"<div id=\"row\" style=\"display: flex\"><div id=\"a\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);
    ElementItem *item = m_screen->item(u"a"_s);
    QCOMPARE(item->width(), 0.0);

    QHoverEvent enter(QEvent::HoverEnter, {1, 1}, {1, 1}, {-1, -1});
    QCoreApplication::sendEvent(item, &enter);
    m_screen->ensurePolished();
    const double longWidth = item->width();
    QVERIFY(longWidth > 0);

    QHoverEvent leave(QEvent::HoverLeave, {-1, -1}, {-1, -1}, {1, 1});
    QCoreApplication::sendEvent(item, &leave);
    m_screen->ensurePolished();
    QCOMPARE(item->width(), 0.0);

    constexpr QSizeF narrow(400, 600);
    m_screen->setSize(narrow);
    m_screen->ensurePolished();
    QVERIFY(item->width() > 0);
    QVERIFY(item->width() < longWidth);
}

void ThemeTest::aScreenOnlyFollowsItsOwnWindow()
{
    show({}, {});
    QVERIFY(m_screen != nullptr);
    QQuickWindow other;

    m_screen->setParentItem(other.contentItem());

    // Disconnecting tells whether there was a connection.
    QVERIFY(!disconnect(m_window.get(), &QQuickWindow::afterAnimating, m_screen, nullptr));
    QVERIFY(disconnect(&other, &QQuickWindow::afterAnimating, m_screen, nullptr));
    QVERIFY(!disconnect(&other, &QQuickWindow::afterAnimating, m_screen, nullptr));
}

QTEST_MAIN(ThemeTest)
#include "tst_theme.moc"
