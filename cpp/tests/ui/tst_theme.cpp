#include "ui/screen.h"
#include "ui/theme.h"

#include <QFile>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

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

} // namespace

// Themes come from other players, so nothing in them may crash, freeze or reach anything outside their folder.
class ThemeTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void brokenThemesNameFileAndLine_data();
    void brokenThemesNameFileAndLine();
    void filesInFoldersAreFound();
    void aModuleCanBeUsedTwice();
    void unusualGridsAreLaidOut_data();
    void unusualGridsAreLaidOut();
    void aGridItemThatHidesItsOverflowShrinks();
    void absolutePlacesCountFromInsideTheBorder_data();
    void absolutePlacesCountFromInsideTheBorder();
    void automaticMarginsTakeTheFreeSpace_data();
    void automaticMarginsTakeTheFreeSpace();
    void deepElementsAreLaidOut();
    void longSelectorsAreFast();
    void generatedBoxesFollowTheirElement();
    void aScreenOnlyFollowsItsOwnWindow();

private:
    void write(const QString &name, const QByteArray &content);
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

    const auto markup = [](const char *name, const QString &content) {
        constexpr int contentLine = 3;
        QTest::newRow(name) << QString() << content << u"layout.html"_s << contentLine;
    };
    markup("image outside the folder", u"<img src=\"../secret.png\">"_s);
    markup("image from anywhere", u"<img src=\"C:/secret.png\">"_s);
    markup("image of the program", u"<img src=\":/themes/about/images/mayo.png\">"_s);
    markup("module outside the folder", u"<module src=\"modules/../../secret.html\"></module>"_s);
    markup("missing module", u"<module src=\"modules/none.html\"></module>"_s);
    markup("wrong inline style", u"<div style=\"width: banana\"></div>"_s);
    markup("deep elements", u"<div>"_s.repeated(veryDeep));
    QTest::newRow("module in itself") << QString() << u"<module src=\"modules/self.html\"></module>"_s << u"self.html"_s
                                      << 2;
    QTest::newRow("modules in a circle") << QString() << u"<module src=\"modules/one.html\"></module>"_s
                                         << u"two.html"_s << 1;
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
    write(u"modules/self.html"_s, "<div>\n<module src=\"modules/self.html\"></module></div>");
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

void ThemeTest::aModuleCanBeUsedTwice()
{
    write(u"modules/part.html"_s, "<div></div>");

    show({}, u"<module src=\"modules/part.html\"></module><module src=\"modules/part.html\"></module>"_s);
    QVERIFY(m_screen != nullptr);

    constexpr qsizetype screenAndBothParts = 3;
    QCOMPARE(m_screen->findChildren<ElementItem *>().size(), screenAndBothParts);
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

    const ElementItem *item = m_screen->item(u"item"_s);
    QCOMPARE(item->width(), width);
    QCOMPARE(item->x(), left);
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
        u"#box { width: 200px; height: 60px; border: 10px solid red; padding: 5px; } #item { position: absolute; %1; }"_s
            .arg(place),
        u"<div id=\"box\"><div id=\"item\"></div></div>"_s);
    QVERIFY(m_screen != nullptr);

    const ElementItem *item = m_screen->item(u"item"_s);
    QCOMPARE(QRectF(item->position(), item->size()), expected);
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
