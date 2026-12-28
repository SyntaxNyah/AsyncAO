// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "drawtheme.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QFile>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::ui::Screen;

// Text with elements in it that share its lines.
class InlineTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void elementsShareALine();
    void spacesRunTogether_data();
    void spacesRunTogether();
    void linesBreakInsideElements();
    void aBreakStartsALine();
    void edgesTakeRoom();
    void boxesStandInTheLine();
    void lettersStandHigherOrLower();
    void onlyThePartsAreClicked();
    void longTextEndsInDots_data();
    void longTextEndsInDots();
    void aChangeMovesWhatComesAfter();
    void anElementAloneIsAsBefore();
    void everyElementHasItsLook();

private:
    void show(const QString &css, const QString &markup, const ao::ui::Model &model = {});
    [[nodiscard]] QRectF placeOf(const QString &id) const;

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void InlineTest::show(const QString &css, const QString &markup, const ao::ui::Model &model)
{
    m_folder = std::make_unique<QTemporaryDir>();
    const auto write = [this](const QString &name, const QString &text) {
        QFile file(m_folder->filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) >= 0;
    };
    QVERIFY(write(
        u"style.css"_s,
        u"screen { display: block; font-size: 20px; line-height: 30px; padding: 0; } #box { width: 400px; } "_s + css));
    QVERIFY(write(u"layout.html"_s,
                  u"<html><head><link href=\"style.css\"></head><body><screen name=\"test\">"_s + markup
                      + u"</screen></body></html>"_s));
    const ao::ui::LoadedTheme theme = ao::ui::loadTheme(m_folder->path());
    QVERIFY2(theme.has_value(), theme ? "" : qPrintable(theme.error().message));
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(600, 600);
    m_screen = new Screen(*theme, u"test"_s, model, m_window->contentItem());
    m_screen->setSize(m_window->size());
    m_window->show();
    // Not waited for: remote sessions show no windows, and the places are known without.
    m_screen->ensurePolished();
}

QRectF InlineTest::placeOf(const QString &id) const
{
    return m_screen->areaOf(id).value_or(QRectF());
}

void InlineTest::elementsShareALine()
{
    show({}, u"<div id=\"box\">One <b id=\"b\">two</b> <i id=\"i\">three</i> four</div>"_s);

    QCOMPARE(placeOf(u"box"_s).height(), 30.0);
    QVERIFY(placeOf(u"b"_s).left() > 0);
    QVERIFY(placeOf(u"i"_s).left() > placeOf(u"b"_s).right());
    QVERIFY(placeOf(u"i"_s).right() < 400);
    // The letters of all of them stand on one line.
    QCOMPARE(placeOf(u"i"_s).top(), placeOf(u"b"_s).top());
}

void InlineTest::spacesRunTogether_data()
{
    QTest::addColumn<QString>("markup");
    QTest::addColumn<QString>("same");

    QTest::newRow("around") << u"a <span>b</span> c"_s << u"a b c"_s;
    QTest::newRow("none") << u"a<span>b</span>c"_s << u"abc"_s;
    QTest::newRow("inside") << u"a<span> b </span>c"_s << u"a b c"_s;
    QTest::newRow("twice") << u"a <span> b </span> c"_s << u"a b c"_s;
    QTest::newRow("between elements") << u"<span>a</span> <span>b</span>\n  <span>c</span>"_s << u"a b c"_s;
    QTest::newRow("between elements without") << u"<span>a</span><span>b</span><span>c</span>"_s << u"abc"_s;
    QTest::newRow("at the ends") << u"  <span> a b c </span>  "_s << u"a b c"_s;
    QTest::newRow("after an element inside") << u"<span><span>a</span> </span>b c"_s << u"a b c"_s;
}

void InlineTest::spacesRunTogether()
{
    QFETCH(QString, markup);
    QFETCH(QString, same);

    show(u"#outer { display: flex; }"_s,
         u"<div id=\"outer\"><div id=\"first\">%1</div><div id=\"second\">%2</div></div>"_s.arg(markup, same));

    QVERIFY(std::abs(placeOf(u"first"_s).width() - placeOf(u"second"_s).width()) < 0.1);
}

void InlineTest::linesBreakInsideElements()
{
    show(u"#box { width: 100px; }"_s,
         u"<div id=\"box\">One <b id=\"b\">two three four five six</b> <i id=\"i\">seven</i></div>"_s);

    const double lines = placeOf(u"box"_s).height() / 30;
    QVERIFY(lines >= 3);
    QCOMPARE(lines, std::round(lines));
    // It begins beside the first word and goes on at the start of the next line.
    QCOMPARE(placeOf(u"b"_s).left(), 0.0);
    QVERIFY(placeOf(u"b"_s).height() > 30);
    QVERIFY(placeOf(u"b"_s).right() <= 100);
    QVERIFY(placeOf(u"i"_s).top() > placeOf(u"b"_s).top());
}

void InlineTest::aBreakStartsALine()
{
    show(
        {},
        u"<div id=\"box\">One<br><b id=\"b\">two</b><br><br><i id=\"i\">three</i></div><div id=\"plain\">a<br>b</div>"_s);

    QCOMPARE(placeOf(u"box"_s).height(), 120.0);
    QCOMPARE(placeOf(u"b"_s).left(), 0.0);
    QCOMPARE(placeOf(u"i"_s).top() - placeOf(u"b"_s).top(), 60.0);
    QCOMPARE(placeOf(u"plain"_s).height(), 60.0);
}

void InlineTest::edgesTakeRoom()
{
    show(u"#outer { display: flex; } span { padding: 0 7px; border: 1px solid red; margin: 0 4px 0 2px; }"_s,
         u"<div id=\"outer\"><div id=\"first\">a<span id=\"s\">b</span>c</div><div id=\"second\">abc</div></div>"_s);

    // The letters can stand a little closer where they are one text.
    QVERIFY(std::abs(placeOf(u"first"_s).width() - placeOf(u"second"_s).width() - 22) < 1);
    QVERIFY(placeOf(u"s"_s).height() < 30);
}

void InlineTest::boxesStandInTheLine()
{
    show(u".icon { display: inline-block; width: 24px; height: 24px; vertical-align: middle; }"
         "#tall { display: inline-block; width: 10px; height: 80px; }"_s,
         u"<div id=\"box\">One <div id=\"icon\" class=\"icon\"></div> two</div>"
         "<div id=\"second\">One <div id=\"tall\"></div> two</div>"_s);

    QCOMPARE(placeOf(u"box"_s).height(), 30.0);
    QCOMPARE(placeOf(u"icon"_s).size(), QSizeF(24, 24));
    QVERIFY(placeOf(u"icon"_s).left() > 0);
    QVERIFY(std::abs(placeOf(u"icon"_s).center().y() - 15) < 4);
    // It stands on the baseline and makes the line taller.
    QCOMPARE(placeOf(u"tall"_s).height(), 80.0);
    QVERIFY(placeOf(u"second"_s).height() > 80);
    QCOMPARE(placeOf(u"tall"_s).top(), placeOf(u"second"_s).top());
}

void InlineTest::lettersStandHigherOrLower()
{
    show(u"#up { vertical-align: 5px; } #down { vertical-align: -5px; } span { font-size: 20px; }"_s,
         u"<div id=\"box\"><span id=\"up\">a</span><span id=\"at\">b</span><span id=\"down\">c</span></div>"_s);

    QCOMPARE(placeOf(u"at"_s).top() - placeOf(u"up"_s).top(), 5.0);
    QCOMPARE(placeOf(u"down"_s).top() - placeOf(u"at"_s).top(), 5.0);
    QCOMPARE(placeOf(u"box"_s).height(), 40.0);
}

void InlineTest::onlyThePartsAreClicked()
{
    show(
        u"#box { width: 120px; }"_s,
        u"<div id=\"box\">A <span id=\"link\" on-click=\"open\">is the first of many letters that go on for a while</span></div>"_s);
    const QSignalSpy clicks(m_screen, &Screen::actionRequested);
    const QRectF link = placeOf(u"link"_s);
    QVERIFY(link.height() > 60);

    // Beside its first part, where the text before it is.
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, (link.topLeft() + QPointF(3, 5)).toPoint());
    QCOMPARE(clicks.count(), 0);

    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, (link.topLeft() + QPointF(3, 40)).toPoint());
    QCOMPARE(clicks.count(), 1);
}

void InlineTest::longTextEndsInDots_data()
{
    QTest::addColumn<QString>("css");
    QTest::newRow("one line") << u"white-space: nowrap; overflow: hidden; text-overflow: ellipsis"_s;
    QTest::newRow("line-clamp") << u"line-clamp: 1"_s;
}

void InlineTest::longTextEndsInDots()
{
    QFETCH(QString, css);

    show(u"#box { width: 150px; %1; }"_s.arg(css),
         u"<div id=\"box\">Some <b id=\"b\">words that do not fit</b> <i id=\"i\">at all</i></div>"_s);

    QCOMPARE(placeOf(u"box"_s).height(), 30.0);
    QVERIFY(placeOf(u"b"_s).right() <= 150);
    QVERIFY(placeOf(u"b"_s).right() > 90);
    QCOMPARE(placeOf(u"i"_s).width(), 0.0);
}

void InlineTest::aChangeMovesWhatComesAfter()
{
    ao::ui::Model model;
    model.texts.insert(u"name"_s, u"Al"_s);
    show({}, u"<div id=\"box\"><b>{name}</b> says <i id=\"i\">hello</i></div>"_s, model);
    const double before = placeOf(u"i"_s).left();

    model.texts.insert(u"name"_s, u"Someone else"_s);
    m_screen->setModel(model);
    m_screen->ensurePolished();

    QVERIFY(placeOf(u"i"_s).left() > before + 50);
}

void InlineTest::anElementAloneIsAsBefore()
{
    show(u"#outer { display: flex; align-items: center; height: 90px; }"_s,
         u"<div id=\"outer\"><span id=\"s\">word</span></div>"_s);

    QCOMPARE(placeOf(u"s"_s).height(), 30.0);
    QCOMPARE(placeOf(u"s"_s).top(), 30.0);
}

void InlineTest::everyElementHasItsLook()
{
    const QImage picture = draw(u"#box { font-size: 40px; line-height: 50px; color: #ff0000; }"
                                " b { color: #00ff00; background-color: #ffff00; }"_s,
                                u"<div id=\"box\">H<b>H</b></div>"_s);
    int red = 0;
    int green = 0;
    int yellow = 0;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            const QColor color = picture.pixelColor(x, y);
            red += isClose(color, QColor(255, 0, 0)) ? 1 : 0;
            green += isClose(color, QColor(0, 255, 0)) ? 1 : 0;
            yellow += isClose(color, QColor(255, 255, 0)) ? 1 : 0;
        }
    }
    QVERIFY(red > 50);
    QVERIFY(green > 50);
    QVERIFY(yellow > green);
}

QTEST_MAIN(InlineTest)
#include "tst_inline.moc"
