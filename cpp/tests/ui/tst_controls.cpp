#include "ui/screen.h"
#include "ui/theme.h"

#include <QClipboard>
#include <QFile>
#include <QFontMetricsF>
#include <QGuiApplication>
#include <QInputMethodEvent>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <cmath>
#include <memory>

using namespace Qt::StringLiterals;
using ao::ui::ElementItem;
using ao::ui::loadTheme;
using ao::ui::Model;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(400, 300);

} // namespace

// Mouse and keyboard as a player uses them. No window appears on the desktop.
class ControlsTest : public QObject
{
    Q_OBJECT

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void typingEditsTheValue();
    void inputMethodsWork();
    void copyAndUndoWork();
    void aPasswordIsHiddenButKept();
    void enterSubmits();
    void valuesFromOutsideAreShown();
    void aCheckboxIsToggled_data();
    void aCheckboxIsToggled();
    void aListOpensAndPicks();
    void aListClosesWithoutPicking_data();
    void aListClosesWithoutPicking();
    void arrowsPickWithoutTheList();
    void aListAtTheBottomOpensUpwards();
    void tabGoesFromControlToControl();
    void disabledControlsDoNothing();
    void focusScrollsIntoView();
    void aFieldKeepsItsSize();
    void textInAFieldStandsLikeAnyOther_data();
    void textInAFieldStandsLikeAnyOther();
    void themesWinOverTheBaseLook();
    void generatedBoxesAreNoControls();
    void aScreenCanGoWhileAControlHasTheFocus_data();
    void aScreenCanGoWhileAControlHasTheFocus();

private:
    void show(const QString &content, const Model &model = {}, const QString &css = {});
    void click(const QString &id);
    void type(const QString &text);
    [[nodiscard]] QPoint centerOf(const QString &id) const;
    [[nodiscard]] QString lastEdit(const QSignalSpy &edits) const;

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void ControlsTest::show(const QString &content, const Model &model, const QString &css)
{
    m_screen = nullptr;
    m_folder = std::make_unique<QTemporaryDir>();
    const auto write = [this](const QString &name, const QString &text) {
        QFile file(m_folder->filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) >= 0;
    };
    QVERIFY(write(u"style.css"_s, u"screen { display: block; } "_s + css));
    QVERIFY(write(u"layout.html"_s,
                  u"<html><head><link href=\"style.css\"></head><body><screen name=\"test\">"_s + content
                      + u"</screen></body></html>"_s));
    const auto theme = loadTheme(m_folder->path());
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));

    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*theme, u"test"_s, model, m_window->contentItem());
    m_screen->setSize(windowSize);
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    m_screen->ensurePolished();
}

QPoint ControlsTest::centerOf(const QString &id) const
{
    const ElementItem *item = m_screen->item(id);
    return item->mapToScene(item->boundingRect().center()).toPoint();
}

void ControlsTest::click(const QString &id)
{
    m_screen->ensurePolished();
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, centerOf(id));
    m_screen->ensurePolished();
}

void ControlsTest::type(const QString &text)
{
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLatin1());
    }
}

QString ControlsTest::lastEdit(const QSignalSpy &edits) const
{
    return edits.isEmpty() ? QString() : edits.constLast().at(0).toString() + u'=' + edits.constLast().at(1).toString();
}

void ControlsTest::typingEditsTheValue()
{
    show(u"<input id=\"name\" bind=\"ooc.name\">"_s, {.texts = {{u"ooc.name"_s, u"Nic"_s}}, .lists = {}});
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    click(u"name"_s);
    QTest::keyClick(m_window.get(), Qt::Key_End);
    type(u"k "_s);
    QTest::keyClick(m_window.get(), Qt::Key_Backspace);

    QCOMPARE(lastEdit(edits), u"ooc.name=Nick"_s);
    constexpr qsizetype everyKeyThatChangedIt = 3;
    QCOMPARE(edits.size(), everyKeyThatChangedIt);
}

// Japanese and Chinese are typed in two steps: a draft that still changes, and then the text.
void ControlsTest::inputMethodsWork()
{
    show(u"<input id=\"name\" bind=\"ooc.name\">"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"name"_s);
    QObject *field = m_window->activeFocusItem();
    QVERIFY(QInputMethod::queryFocusObject(Qt::ImEnabled, {}).toBool());

    QInputMethodEvent draft(u"にほ"_s, {});
    QCoreApplication::sendEvent(field, &draft);
    QCOMPARE(edits.size(), 0);

    QInputMethodEvent done;
    done.setCommitString(u"日本"_s);
    QCoreApplication::sendEvent(field, &done);
    QCOMPARE(lastEdit(edits), u"ooc.name=日本"_s);
}

void ControlsTest::copyAndUndoWork()
{
    show(u"<input id=\"name\" bind=\"ooc.name\">"_s, {.texts = {{u"ooc.name"_s, u"Nick"_s}}, .lists = {}});
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"name"_s);

    QTest::keySequence(m_window.get(), QKeySequence::SelectAll);
    QTest::keySequence(m_window.get(), QKeySequence::Cut);
    QCOMPARE(lastEdit(edits), u"ooc.name="_s);
    QCOMPARE(QGuiApplication::clipboard()->text(), u"Nick"_s);

    QTest::keySequence(m_window.get(), QKeySequence::Undo);
    QCOMPARE(lastEdit(edits), u"ooc.name=Nick"_s);
}

void ControlsTest::aPasswordIsHiddenButKept()
{
    show(u"<input type=\"password\" id=\"secret\" bind=\"proxy.password\">"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"secret"_s);

    type(u"abc"_s);

    QCOMPARE(lastEdit(edits), u"proxy.password=abc"_s);
    QVERIFY(!m_window->activeFocusItem()->property("displayText").toString().contains(u'a'));
}

void ControlsTest::enterSubmits()
{
    show(u"<input id=\"chat\" bind=\"ooc.text\" on-submit=\"ooc.send\">"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy actions(m_screen, &Screen::actionRequested);
    click(u"chat"_s);

    QTest::keyClick(m_window.get(), Qt::Key_Return);

    QCOMPARE(actions.size(), 1);
    QCOMPARE(actions.constFirst().constFirst().toString(), u"ooc.send"_s);
}

void ControlsTest::valuesFromOutsideAreShown()
{
    show(u"<input id=\"a\" bind=\"x\"><input id=\"b\" bind=\"x\">"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    m_screen->setValue(u"x"_s, u"new"_s);

    QCOMPARE(edits.size(), 0);
    for (const auto &id : {u"a"_s, u"b"_s}) {
        QCOMPARE(m_screen->item(id)->childItems().constFirst()->property("text").toString(), u"new"_s);
    }
}

void ControlsTest::aCheckboxIsToggled_data()
{
    QTest::addColumn<bool>("withKeyboard");
    QTest::newRow("mouse") << false;
    QTest::newRow("keyboard") << true;
}

void ControlsTest::aCheckboxIsToggled()
{
    QFETCH(bool, withKeyboard);
    // Checked, it is wider, which shows that the rule for it applies.
    show(u"<input type=\"checkbox\" id=\"box\" bind=\"log.times\">"_s, {},
         u"#box { width: 10px; } #box:checked { width: 30px; }"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    const auto toggle = [this, withKeyboard] {
        if (withKeyboard) {
            QTest::keyClick(m_window.get(), Qt::Key_Space);
            m_screen->ensurePolished();
        } else {
            click(u"box"_s);
        }
    };
    m_screen->item(u"box"_s)->forceActiveFocus();
    constexpr double checkedWidth = 30;
    constexpr double uncheckedWidth = 10;

    toggle();
    QCOMPARE(lastEdit(edits), u"log.times=true"_s);
    QCOMPARE(m_screen->item(u"box"_s)->width(), checkedWidth);

    toggle();
    QCOMPARE(lastEdit(edits), u"log.times="_s);
    QCOMPARE(m_screen->item(u"box"_s)->width(), uncheckedWidth);
}

namespace {

QString proxyList()
{
    return u"<select id=\"mode\" bind=\"proxy.mode\">"
           "<option id=\"system\" value=\"system\">System</option>"
           "<option id=\"direct\" value=\"direct\">None</option>"
           "<option id=\"manual\" value=\"manual\">Manual</option></select>"_s;
}

Model direct()
{
    return {.texts = {{u"proxy.mode"_s, u"direct"_s}}, .lists = {}};
}

} // namespace

void ControlsTest::aListOpensAndPicks()
{
    show(proxyList(), direct());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    QVERIFY(!m_screen->item(u"manual"_s)->isVisible());

    click(u"mode"_s);
    QVERIFY(m_screen->item(u"manual"_s)->isVisible());
    // It lies below the element and not over it.
    QVERIFY(centerOf(u"system"_s).y() > centerOf(u"mode"_s).y());

    click(u"manual"_s);
    QCOMPARE(lastEdit(edits), u"proxy.mode=manual"_s);
    QVERIFY(!m_screen->item(u"manual"_s)->isVisible());
}

void ControlsTest::aListClosesWithoutPicking_data()
{
    QTest::addColumn<bool>("withKeyboard");
    QTest::newRow("click next to it") << false;
    QTest::newRow("escape") << true;
}

void ControlsTest::aListClosesWithoutPicking()
{
    QFETCH(bool, withKeyboard);
    show(proxyList(), direct());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"mode"_s);

    if (withKeyboard) {
        QTest::keyClick(m_window.get(), Qt::Key_Escape);
    } else {
        const QPoint corner(windowSize.width() - 2, windowSize.height() - 2);
        QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, corner);
    }
    m_screen->ensurePolished();

    QVERIFY(!m_screen->item(u"manual"_s)->isVisible());
    QCOMPARE(edits.size(), 0);
}

void ControlsTest::arrowsPickWithoutTheList()
{
    show(proxyList(), direct());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    m_screen->item(u"mode"_s)->forceActiveFocus();

    QTest::keyClick(m_window.get(), Qt::Key_Down);
    QCOMPARE(lastEdit(edits), u"proxy.mode=manual"_s);
    // The last one stays when there is no next one.
    QTest::keyClick(m_window.get(), Qt::Key_Down);
    QCOMPARE(edits.size(), 1);
    QTest::keyClick(m_window.get(), Qt::Key_Up);
    QCOMPARE(lastEdit(edits), u"proxy.mode=direct"_s);
}

void ControlsTest::aListAtTheBottomOpensUpwards()
{
    show(u"<div id=\"space\"></div>"_s + proxyList(), direct(), u"#space { height: 260px; }"_s);
    QVERIFY(m_screen != nullptr);

    click(u"mode"_s);

    QVERIFY(centerOf(u"manual"_s).y() < centerOf(u"mode"_s).y());
}

void ControlsTest::tabGoesFromControlToControl()
{
    show(u"<input id=\"a\" bind=\"a\"><input type=\"checkbox\" id=\"b\" bind=\"b\">"_s + proxyList(), direct(),
         u"input:focus, select:focus { height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double focusedHeight = 50;

    for (const auto &id : {u"a"_s, u"b"_s, u"mode"_s}) {
        QTest::keyClick(m_window.get(), Qt::Key_Tab);
        m_screen->ensurePolished();
        QCOMPARE(m_screen->item(id)->height(), focusedHeight);
    }
}

void ControlsTest::disabledControlsDoNothing()
{
    show(
        u"<input id=\"a\" bind=\"a\" disabled=\"true\"><input type=\"checkbox\" id=\"b\" bind=\"b\" disabled=\"true\">"_s,
        {}, u"input:disabled { height: 40px; }"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    constexpr double disabledHeight = 40;
    QCOMPARE(m_screen->item(u"a"_s)->height(), disabledHeight);

    click(u"a"_s);
    type(u"x"_s);
    click(u"b"_s);

    QCOMPARE(edits.size(), 0);
}

void ControlsTest::focusScrollsIntoView()
{
    show(u"<div id=\"area\"><input id=\"a\" bind=\"a\"><div id=\"space\"></div><input id=\"b\" bind=\"b\"></div>"_s, {},
         u"#area { overflow: auto; height: 300px; } #space { height: 2000px; }"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);

    QTest::keyClick(m_window.get(), Qt::Key_Tab);

    constexpr int longerThanScrolling = 300;
    QTest::qWait(longerThanScrolling);
    Q_EMIT m_window->afterAnimating();
    QVERIFY(centerOf(u"b"_s).y() < windowSize.height());
}

void ControlsTest::aFieldKeepsItsSize()
{
    show(u"<div id=\"row\"><input id=\"a\" bind=\"a\"></div>"_s, {}, u"#row { display: flex; }"_s);
    QVERIFY(m_screen != nullptr);
    const QSizeF empty = m_screen->item(u"a"_s)->size();
    QVERIFY(empty.width() > 0 && empty.height() > 0);

    m_screen->setValue(u"a"_s, u"a very long text "_s.repeated(20));
    m_screen->ensurePolished();

    QCOMPARE(m_screen->item(u"a"_s)->size(), empty);
}

void ControlsTest::textInAFieldStandsLikeAnyOther_data()
{
    QTest::addColumn<QString>("css");
    QTest::newRow("as it is") << QString();
    QTest::newRow("high line") << u"input { line-height: 50px; }"_s;
    QTest::newRow("large letters") << u"input { font-size: 40px; padding: 11px; }"_s;
}

void ControlsTest::textInAFieldStandsLikeAnyOther()
{
    QFETCH(QString, css);
    show(u"<input id=\"a\" bind=\"a\">"_s, {.texts = {{u"a"_s, u"gypsy"_s}}, .lists = {}},
         u"input { font-size: 15px; padding: 9px 14px; } "_s + css);
    QVERIFY(m_screen != nullptr);
    const ElementItem *item = m_screen->item(u"a"_s);
    const QQuickItem *field = item->childItems().constFirst();
    const QFontMetricsF metrics(field->property("font").value<QFont>());

    // The letters stand in the middle of the element, give or take the rounding to whole pixels.
    const double baseline = field->y() + field->baselineOffset();
    const double middleOfLetters = baseline - (std::round(metrics.ascent()) - std::round(metrics.descent())) / 2;
    QVERIFY(std::abs(middleOfLetters - item->height() / 2) <= 1);
    // Nothing of them is cut off.
    QVERIFY(field->baselineOffset() + metrics.descent() <= field->height() + 1);
}

void ControlsTest::themesWinOverTheBaseLook()
{
    show(u"<input type=\"checkbox\" id=\"box\" bind=\"a\">"_s, {}, u"input { width: 77px; }"_s);
    QVERIFY(m_screen != nullptr);

    constexpr double width = 77;
    QCOMPARE(m_screen->item(u"box"_s)->width(), width);
}

void ControlsTest::generatedBoxesAreNoControls()
{
    show(proxyList(), direct(), u"select::after { content: \"\"; position: absolute; right: 0px; }"_s);
    QVERIFY(m_screen != nullptr);

    const auto items = m_screen->findChildren<ElementItem *>(u"select||after"_s);
    QCOMPARE(items.size(), 1);
    QCOMPARE(items.constFirst()->width(), 0.0);
}

void ControlsTest::aScreenCanGoWhileAControlHasTheFocus_data()
{
    QTest::addColumn<QString>("id");
    QTest::newRow("field") << u"a"_s;
    QTest::newRow("open list") << u"mode"_s;
}

void ControlsTest::aScreenCanGoWhileAControlHasTheFocus()
{
    QFETCH(QString, id);
    show(u"<input id=\"a\" bind=\"a\">"_s + proxyList(), direct(), u"input:focus { width: 5px; }"_s);
    QVERIFY(m_screen != nullptr);
    click(id);

    delete std::exchange(m_screen, nullptr);

    QVERIFY(m_window->contentItem()->childItems().isEmpty());
}

QTEST_MAIN(ControlsTest)
#include "tst_controls.moc"
