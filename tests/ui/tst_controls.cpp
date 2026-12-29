// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "typedfields.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QClipboard>
#include <QFile>
#include <QFontMetricsF>
#include <QGuiApplication>
#include <QInputMethodEvent>
#include <QQuickWindow>
#include <QSGTextNode>
#include <QScopeGuard>
#include <QSignalSpy>
#include <QStyleHints>
#include <QTemporaryDir>
#include <QTest>
#include <QWheelEvent>

#include <algorithm>
#include <cmath>
#include <memory>

using namespace Qt::StringLiterals;
using ao::ui::ElementItem;
using ao::ui::loadTheme;
using ao::ui::Model;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(400, 300);

bool hasPixelOf(const QImage &picture, const QRect &area, const QColor &color)
{
    constexpr int close = 12;
    for (int y = area.top(); y <= area.bottom(); ++y) {
        for (int x = area.left(); x <= area.right(); ++x) {
            const QColor pixel = picture.pixelColor(x, y);
            if (std::abs(pixel.red() - color.red()) < close && std::abs(pixel.green() - color.green()) < close
                && std::abs(pixel.blue() - color.blue()) < close) {
                return true;
            }
        }
    }
    return false;
}

} // namespace

// Mouse and keyboard as a player uses them. No window appears on the desktop.
class ControlsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void typingEditsTheValue();
    void inputMethodsWork();
    void aFieldColorsItsText();
    void copyAndUndoWork();
    void aPasswordIsHiddenButKept();
    void enterSubmits();
    void valuesFromOutsideAreShown();
    void aCheckboxIsToggled_data();
    void aCheckboxIsToggled();
    void aLabelClicksItsControl();
    void aListOpensAndPicks();
    void aListClosesWithoutPicking_data();
    void aListClosesWithoutPicking();
    void arrowsPickWithoutTheList();
    void aListAtTheBottomOpensUpwards();
    void tabGoesFromControlToControl();
    void disabledControlsDoNothing();
    void focusScrollsIntoView();
    void anEmptyButtonIsNotWide();
    void aFieldKeepsItsSize();
    void textInAFieldStandsLikeAnyOther_data();
    void textInAFieldStandsLikeAnyOther();
    void themesWinOverTheBaseLook();
    void generatedBoxesAreNoControls();
    void aScreenCanGoWhileAControlHasTheFocus_data();
    void aScreenCanGoWhileAControlHasTheFocus();
    void aPlaceholderShowsWhileTheFieldIsEmpty_data();
    void aPlaceholderShowsWhileTheFieldIsEmpty();
    void aPlaceholderDoesNotChangeTheSize_data();
    void aPlaceholderDoesNotChangeTheSize();
    void aPlaceholderFollowsItsAttribute();
    void aPlaceholderIsFadedByDefault();
    void aPlaceholderCanBeStyled_data();
    void aPlaceholderCanBeStyled();
    void theCaretHasTheColorOfTheText_data();
    void theCaretHasTheColorOfTheText();
    void theThemeSaysHowWideTheCaretIs();
    void onlyTheFocusedFieldHasACaret();
    void aLongListStaysInTheWindow_data();
    void aLongListStaysInTheWindow();
    void aLongListScrollsWithTheMouse();
    void aLongListScrollsWithTheKeyboard_data();
    void aLongListScrollsWithTheKeyboard();
    void aLongListShowsThePickedOption();
    void aTextAreaTakesSeveralLines();
    void aTextAreaWrapsAndScrolls();
    void theWheelScrollsAsManyLinesAsTheSystemSays();
    void aTextAreaKeepsItsSize();
    void aTextAreaFollowsItsValue();
    void tabLeavesATextArea();
    void aTextAreaHasAPlaceholder();
    void textInACapturedPanelIsDrawnFromCurves_data();
    void textInACapturedPanelIsDrawnFromCurves();
    void aSliderFollowsTheMouse();
    void aSliderFollowsTheKeyboard_data();
    void aSliderFollowsTheKeyboard();
    void aSliderShowsItsValue();
    void aSliderCanBeStyled();
    void aDisabledSliderDoesNothing();
    void theWheelGoesThroughAList();
    void theMouseTellsOnceWhatItHasSelected();
    void anElementLiesNextToTheSelectedWords();
    void anElementAvoidsWhatTheThemeSays();

private:
    // Without a window on the screen, the pictures are taken from the scene alone; effects such as opacity need that.
    void show(const QString &content, const Model &model = {}, const QString &css = {}, bool isShown = true);
    void click(const QString &id);
    void type(const QString &text);
    [[nodiscard]] QPoint centerOf(const QString &id) const;
    [[nodiscard]] QString lastEdit(const QSignalSpy &edits) const;
    [[nodiscard]] QImage picture() const;
    [[nodiscard]] QRect rectOf(const QString &id) const;
    [[nodiscard]] bool isVisible(const QString &id) const;
    [[nodiscard]] ElementItem *partOf(const QString &id, const QString &part) const;
    // What edits the text of a field or an area.
    [[nodiscard]] QQuickItem *editOf(const QString &id) const;
    void scroll(const QPoint &where, double steps, Qt::Orientation orientation = Qt::Vertical);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void ControlsTest::show(const QString &content, const Model &model, const QString &css, bool isShown)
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
    m_screen = new Screen(*theme, u"test"_s, withFields(content, model), m_window->contentItem());
    m_screen->setSize(windowSize);
    if (isShown) {
        m_window->show();
        m_window->requestActivate();
        QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    }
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
    return edits.isEmpty()
        ? QString()
        : edits.constLast().at(0).toString() + u'=' + edits.constLast().at(1).value<ao::ui::Argument>().shown();
}

QImage ControlsTest::picture() const
{
    return m_window->grabWindow();
}

bool ControlsTest::isVisible(const QString &id) const
{
    const ElementItem *item = m_screen->item(id);
    return item != nullptr && item->isVisible();
}

QRect ControlsTest::rectOf(const QString &id) const
{
    const ElementItem *item = m_screen->item(id);
    return item->mapRectToScene(QRectF({0, 0}, item->size())).toRect();
}

// The item of a ::placeholder or ::thumb that belongs to the element.
ElementItem *ControlsTest::partOf(const QString &id, const QString &part) const
{
    const auto parts = m_screen->item(id)->findChildren<ElementItem *>();
    const auto found = std::ranges::find_if(
        parts, [&part](const ElementItem *item) { return item->objectName().endsWith(u"||"_s + part); });
    return found != parts.end() ? *found : nullptr;
}

QQuickItem *ControlsTest::editOf(const QString &id) const
{
    const auto items = m_screen->item(id)->findChildren<QQuickItem *>();
    const auto found = std::ranges::find_if(items, [](const QQuickItem *item) {
        return item->property("text").isValid() && item->property("cursorRectangle").isValid();
    });
    return found != items.end() ? *found : nullptr;
}

void ControlsTest::scroll(const QPoint &where, double steps, Qt::Orientation orientation)
{
    constexpr int stepAngle = 120;
    const int angle = static_cast<int>(-steps * stepAngle);
    QWheelEvent event(where, m_window->mapToGlobal(where), {},
                      orientation == Qt::Vertical ? QPoint(0, angle) : QPoint(angle, 0), Qt::NoButton, {},
                      Qt::NoScrollPhase, false);
    QCoreApplication::sendEvent(m_window.get(), &event);
    // The movement takes a short time, and nothing runs frames here.
    constexpr int longerThanScrolling = 300;
    QTest::qWait(longerThanScrolling);
    Q_EMIT m_window->afterAnimating();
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

void ControlsTest::aFieldColorsItsText()
{
    const auto list = [](const QString &first, const QString &second) {
        return Model{.texts = {{u"a"_s, u"HHHHHH"_s}},
                     .lists = {{u"colors"_s,
                                {{{u"length"_s, u"2"_s}, {u"color"_s, first}},
                                 {{u"length"_s, u"99"_s}, {u"color"_s, second}}}}}};
    };
    show(u"<div><input id=\"a\" bind=\"a\" colors=\"colors\"></div>"_s, list(u"inherit"_s, u"var(--b)"_s),
         u"screen { background: #000; } input { border: none; color: #0f0; --b: #00f; caret-color: #fff; }"_s);
    QVERIFY(m_screen != nullptr);
    const auto has = [this](const QColor &color) { return hasPixelOf(picture(), rectOf(u"a"_s), color); };
    QTRY_VERIFY(has(Qt::blue));
    QVERIFY(has(Qt::green));

    // The same text in other colors.
    m_screen->setModel(list(u"#f00"_s, u"#ff0"_s));
    QTRY_VERIFY(has(Qt::red));
    QVERIFY(has(Qt::yellow));
    QVERIFY(!has(Qt::green) && !has(Qt::blue));

    // An input method writes without them, and they are back when it gives up.
    click(u"a"_s);
    QObject *field = m_window->activeFocusItem();
    QInputMethodEvent draft(u"xx"_s, {});
    QCoreApplication::sendEvent(field, &draft);
    QInputMethodEvent nothing;
    QCoreApplication::sendEvent(field, &nothing);
    QTRY_VERIFY(has(Qt::red) && has(Qt::yellow));

    QInputMethodEvent done;
    done.setCommitString(u"HH"_s);
    QCoreApplication::sendEvent(field, &done);
    QTRY_VERIFY(has(Qt::red) && has(Qt::yellow));

    m_screen->setModel({.texts = {}, .lists = {}, .fields = {{u"a"_s, u"HHHHHH"_s}}});
    QTRY_VERIFY(has(Qt::green));
    QVERIFY(!has(Qt::red) && !has(Qt::yellow));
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
    QCOMPARE(actions.constFirst().constFirst().value<ao::ui::Request>().name(), u"ooc.send"_s);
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

void ControlsTest::aLabelClicksItsControl()
{
    show(u"<label><input type=\"checkbox\" id=\"box\" bind=\"times\"><div id=\"words\">Show times</div></label>"
         "<label><input id=\"field\" bind=\"name\"><div id=\"name\">Name</div></label>"
         "<label><input type=\"checkbox\" bind=\"off\" disabled=\"true\"><div id=\"no\">Never</div></label>"_s);
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    click(u"words"_s);
    QCOMPARE(lastEdit(edits), u"times=true"_s);
    QCOMPARE(m_screen->focusedId(), u"box"_s);
    click(u"box"_s);
    QCOMPARE(lastEdit(edits), u"times="_s);

    click(u"name"_s);
    QCOMPARE(m_screen->focusedId(), u"field"_s);

    const qsizetype before = edits.size();
    click(u"no"_s);
    QCOMPARE(edits.size(), before);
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
    QVERIFY(!isVisible(u"manual"_s));

    click(u"mode"_s);
    QVERIFY(isVisible(u"manual"_s));
    // It lies below the element and not over it.
    QVERIFY(centerOf(u"system"_s).y() > centerOf(u"mode"_s).y());

    click(u"manual"_s);
    QCOMPARE(lastEdit(edits), u"proxy.mode=manual"_s);
    QVERIFY(!isVisible(u"manual"_s));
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

void ControlsTest::anEmptyButtonIsNotWide()
{
    show(
        u"<div id=\"area\"><button id=\"empty\">{nothing}</button></div>"_s, {},
        u"#area { display: flex; overflow: auto; height: 300px; } button { white-space: nowrap; text-align: center; }"_s);
    QVERIFY(m_screen != nullptr);
    const QPointF before = centerOf(u"empty"_s);

    scroll({10, 10}, 1, Qt::Horizontal);

    QCOMPARE(centerOf(u"empty"_s), before);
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

namespace {

// The brightest of the pixels in the part of a picture, as a value from 0 to 255 for one channel.
int brightest(const QImage &picture, const QRect &area)
{
    int result = 0;
    for (int y = area.top(); y <= area.bottom(); ++y) {
        for (int x = area.left(); x <= area.right(); ++x) {
            result = std::max(result, qGray(picture.pixel(x, y)));
        }
    }
    return result;
}

// An <input> has no end tag, a <textarea> has one.
QString field(const QString &tag, const QString &attributes)
{
    return tag == u"input" ? u"<input %1>"_s.arg(attributes) : u"<textarea %1></textarea>"_s.arg(attributes);
}

// How far to the right the letters reach, from the left side of the area, or 0 for nothing lit.
int litWidth(const QImage &picture, const QRect &area)
{
    constexpr int lit = 40;
    int right = 0;
    for (int y = area.top(); y <= area.bottom(); ++y) {
        for (int x = area.left(); x <= area.right(); ++x) {
            if (qGray(picture.pixel(x, y)) > lit) {
                right = std::max(right, x - area.left() + 1);
            }
        }
    }
    return right;
}

// White letters on black, so that every change of the look of the letters shows in the brightness.
const QString darkPage
    = u"screen { background: #000; color: #fff; font-size: 16px; } input, textarea { border: none; }"_s;

} // namespace

void ControlsTest::aPlaceholderShowsWhileTheFieldIsEmpty_data()
{
    QTest::addColumn<QString>("tag");
    QTest::newRow("field") << u"input"_s;
    QTest::newRow("area") << u"textarea"_s;
}

void ControlsTest::aPlaceholderShowsWhileTheFieldIsEmpty()
{
    QFETCH(QString, tag);
    show(field(tag, u"id=\"a\" bind=\"a\" placeholder=\"Name\""_s));
    QVERIFY(m_screen != nullptr);
    const ElementItem *placeholder = partOf(u"a"_s, u"placeholder"_s);
    QVERIFY(placeholder != nullptr);
    QVERIFY(placeholder->isVisible());
    QVERIFY(placeholder->width() > 0 && placeholder->height() > 0);

    click(u"a"_s);
    type(u"x"_s);
    m_screen->ensurePolished();
    QVERIFY(!placeholder->isVisible());

    QTest::keyClick(m_window.get(), Qt::Key_Backspace);
    m_screen->ensurePolished();
    QVERIFY(placeholder->isVisible());

    // From outside as well.
    m_screen->setValue(u"a"_s, u"text"_s);
    m_screen->ensurePolished();
    QVERIFY(!placeholder->isVisible());
}

void ControlsTest::aPlaceholderDoesNotChangeTheSize_data()
{
    QTest::addColumn<QString>("tag");
    QTest::newRow("field") << u"input"_s;
    QTest::newRow("area") << u"textarea"_s;
}

void ControlsTest::aPlaceholderDoesNotChangeTheSize()
{
    QFETCH(QString, tag);
    const QString hint = u"a placeholder that is much longer than the field could ever show "_s.repeated(4);
    show(u"<div id=\"row\" style=\"display: flex\">"_s + field(tag, u"id=\"a\""_s)
         + field(tag, u"id=\"b\" placeholder=\"%1\""_s.arg(hint)) + u"</div>"_s);
    QVERIFY(m_screen != nullptr);

    const QSizeF without = m_screen->item(u"a"_s)->size();
    const QSizeF with = m_screen->item(u"b"_s)->size();
    QCOMPARE(with.height(), without.height());
    // Both edges stand on whole pixels.
    QVERIFY(std::abs(with.width() - without.width()) <= 1);
    // It stays inside the element.
    const ElementItem *placeholder = partOf(u"b"_s, u"placeholder"_s);
    QVERIFY(placeholder->width() <= m_screen->item(u"b"_s)->width());
}

void ControlsTest::aPlaceholderFollowsItsAttribute()
{
    show(u"<input id=\"a\" bind=\"a\" placeholder=\"{hint}\">"_s, {.texts = {{u"hint"_s, u"i"_s}}, .lists = {}},
         darkPage + u"input { width: 200px; } input::placeholder { opacity: 1; }"_s, false);
    QVERIFY(m_screen != nullptr);
    const int narrow = litWidth(picture(), rectOf(u"a"_s));
    QVERIFY(narrow > 0);

    m_screen->setModel({.texts = {{u"hint"_s, u"iiii wwww"_s}}, .lists = {}});
    m_screen->ensurePolished();
    const int wide = litWidth(picture(), rectOf(u"a"_s));
    QVERIFY(wide > narrow * 2);

    m_screen->setModel({.texts = {{u"hint"_s, QString()}}, .lists = {}});
    m_screen->ensurePolished();
    QCOMPARE(litWidth(picture(), rectOf(u"a"_s)), 0);
}

void ControlsTest::aPlaceholderIsFadedByDefault()
{
    show(u"<input id=\"a\" placeholder=\"MMMM\">"_s, {}, darkPage, false);
    QVERIFY(m_screen != nullptr);

    // Letters of the text colour, but only half as strong.
    constexpr double half = 0.5;
    QCOMPARE(partOf(u"a"_s, u"placeholder"_s)->opacity(), half);
    QCOMPARE(m_screen->item(u"a"_s)->opacity(), 1.0);
}

void ControlsTest::aPlaceholderCanBeStyled_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<double>("opacity");
    QTest::addColumn<bool>("isBright");
    QTest::addColumn<bool>("isRed");
    QTest::newRow("full opacity") << u"input::placeholder { opacity: 1; }"_s << 1.0 << true << false;
    QTest::newRow("a color") << u"input::placeholder { color: #f00; opacity: 1; }"_s << 1.0 << false << true;
    QTest::newRow("less opacity") << u"input::placeholder { opacity: 0.2; }"_s << 0.2 << false << false;
    QTest::newRow("hidden") << u"input::placeholder { display: none; }"_s << 0.5 << false << false;
}

void ControlsTest::aPlaceholderCanBeStyled()
{
    QFETCH(QString, css);
    QFETCH(double, opacity);
    QFETCH(bool, isBright);
    QFETCH(bool, isRed);
    show(u"<input id=\"a\" placeholder=\"MMMM\">"_s, {}, darkPage + css, false);
    QVERIFY(m_screen != nullptr);
    QCOMPARE(partOf(u"a"_s, u"placeholder"_s)->opacity(), opacity);
    if (opacity < 1) {
        // Effects need a graphics card, and tests run without one.
        return;
    }
    const QImage image = picture();

    constexpr int fullBrightness = 255;
    QCOMPARE(brightest(image, rectOf(u"a"_s)) > fullBrightness * 9 / 10, isBright);
    QCOMPARE(hasPixelOf(image, rectOf(u"a"_s), Qt::red), isRed);
}

void ControlsTest::theCaretHasTheColorOfTheText_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<QColor>("expected");
    QTest::newRow("as the text") << u"input { color: #0f0; }"_s << QColor(Qt::green);
    QTest::newRow("auto") << u"input { color: #0f0; caret-color: auto; }"_s << QColor(Qt::green);
    QTest::newRow("its own") << u"input { color: #0f0; caret-color: #f00; }"_s << QColor(Qt::red);
    QTest::newRow("inherited") << u"div { caret-color: #00f; } input { color: #0f0; }"_s << QColor(Qt::blue);
    QTest::newRow("inherited and replaced")
        << u"div { caret-color: #00f; } input { color: #0f0; caret-color: #f00; }"_s << QColor(Qt::red);
}

void ControlsTest::theCaretHasTheColorOfTheText()
{
    QFETCH(QString, css);
    QFETCH(QColor, expected);
    show(u"<div><input id=\"a\" bind=\"a\"></div>"_s, {},
         u"screen { background: #000; } input { border: none; } "_s + css);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);

    // It blinks, so only some of the pictures have it. Qt's own cursor would be in the picture with it.
    QImage image;
    const auto hasCaret = [this, &image, &expected] {
        image = picture();
        return hasPixelOf(image, rectOf(u"a"_s), expected);
    };
    QTRY_VERIFY(hasCaret());
    for (const QColor other : {Qt::red, Qt::green, Qt::blue}) {
        if (other != expected) {
            QVERIFY(!hasPixelOf(image, rectOf(u"a"_s), other));
        }
    }
}

void ControlsTest::theThemeSaysHowWideTheCaretIs()
{
    show(u"<div><input id=\"a\" bind=\"a\"></div>"_s, {},
         u"screen { background: #000; } input { border: none; color: #0f0; --caret-width: 6px; }"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);
    const auto width = [this] {
        const QImage image = picture();
        const QRect field = rectOf(u"a"_s);
        int count = 0;
        for (int x = field.left(); x < field.right(); ++x) {
            count += image.pixelColor(x, field.center().y()) == QColor(Qt::green) ? 1 : 0;
        }
        return count;
    };
    QTRY_COMPARE(width(), 6);
}

void ControlsTest::onlyTheFocusedFieldHasACaret()
{
    show(u"<input id=\"a\" bind=\"a\"><input id=\"b\" bind=\"b\">"_s, {},
         u"screen { background: #000; } input { border: none; color: #0f0; }"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);
    QTRY_VERIFY(hasPixelOf(picture(), rectOf(u"a"_s), Qt::green));

    // The other one never has it, whatever the blinking is doing.
    for (int i = 0; i < 5; ++i) {
        QVERIFY(!hasPixelOf(picture(), rectOf(u"b"_s), Qt::green));
        QTest::qWait(100);
    }
    click(u"b"_s);
    QTRY_VERIFY(hasPixelOf(picture(), rectOf(u"b"_s), Qt::green));
    for (int i = 0; i < 5; ++i) {
        QVERIFY(!hasPixelOf(picture(), rectOf(u"a"_s), Qt::green));
        QTest::qWait(100);
    }
}

namespace {

// Forty options named o0 to o39, in a list that does not fit in the window.
QString longList(int first = 0)
{
    QString options;
    constexpr int count = 40;
    for (int i = first; i < count; ++i) {
        options += u"<option id=\"o%1\" value=\"%1\">Option %1</option>"_s.arg(i);
    }
    return u"<select id=\"mode\" bind=\"mode\">"_s + options + u"</select>"_s;
}

bool isInsideTheWindow(const QRect &rect)
{
    return QRect({0, 0}, windowSize).contains(rect);
}

} // namespace

void ControlsTest::aLongListStaysInTheWindow_data()
{
    QTest::addColumn<QString>("before");
    QTest::addColumn<bool>("isAbove");
    QTest::newRow("at the top") << QString() << false;
    QTest::newRow("in the middle") << u"<div style=\"height: 100px\"></div>"_s << false;
    QTest::newRow("at the bottom") << u"<div style=\"height: 250px\"></div>"_s << true;
}

void ControlsTest::aLongListStaysInTheWindow()
{
    QFETCH(QString, before);
    QFETCH(bool, isAbove);
    show(before + longList());
    QVERIFY(m_screen != nullptr);
    click(u"mode"_s);

    const ElementItem *list = m_screen->item(u"mode"_s)->findChild<ElementItem *>(u"options||"_s);
    QVERIFY(list != nullptr);
    const QRect place = list->mapRectToScene(QRectF({0, 0}, list->size())).toRect();
    QVERIFY(isInsideTheWindow(place));
    // It opens where there is more room.
    QCOMPARE(place.bottom() <= rectOf(u"mode"_s).top() + 1, isAbove);
    // It has room for more than one option.
    QVERIFY(place.height() > m_screen->item(u"o0"_s)->height() * 2);
}

void ControlsTest::aLongListScrollsWithTheMouse()
{
    show(longList());
    QVERIFY(m_screen != nullptr);
    click(u"mode"_s);
    const int before = centerOf(u"o0"_s).y();
    // Most of the options are below the window.
    QVERIFY(rectOf(u"o39"_s).top() > windowSize.height());
    const QPoint onTheList = centerOf(u"o1"_s);

    scroll(onTheList, 3);

    // The list is still open, and it moved.
    QVERIFY(m_screen->item(u"o1"_s)->isVisible());
    QVERIFY(centerOf(u"o0"_s).y() < before);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    QCOMPARE(edits.size(), 0);

    scroll(onTheList, -100);
    QCOMPARE(centerOf(u"o0"_s).y(), before);
    // The end of the list.
    scroll(onTheList, 1000);
    QVERIFY(rectOf(u"o39"_s).bottom() <= windowSize.height());
    QVERIFY(rectOf(u"o39"_s).top() >= 0);
}

void ControlsTest::aLongListScrollsWithTheKeyboard_data()
{
    QTest::addColumn<int>("key");
    QTest::addColumn<QString>("start");
    QTest::addColumn<int>("least");
    QTest::addColumn<int>("most");
    QTest::newRow("end") << static_cast<int>(Qt::Key_End) << u"0"_s << 39 << 39;
    QTest::newRow("home") << static_cast<int>(Qt::Key_Home) << u"39"_s << 0 << 0;
    QTest::newRow("page down") << static_cast<int>(Qt::Key_PageDown) << u"0"_s << 5 << 20;
    QTest::newRow("page up") << static_cast<int>(Qt::Key_PageUp) << u"30"_s << 10 << 25;
    QTest::newRow("down") << static_cast<int>(Qt::Key_Down) << u"5"_s << 6 << 6;
    QTest::newRow("up") << static_cast<int>(Qt::Key_Up) << u"5"_s << 4 << 4;
}

void ControlsTest::aLongListScrollsWithTheKeyboard()
{
    QFETCH(int, key);
    QFETCH(QString, start);
    QFETCH(int, least);
    QFETCH(int, most);
    show(longList(), {.texts = {{u"mode"_s, start}}, .lists = {}});
    QVERIFY(m_screen != nullptr);
    click(u"mode"_s);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    QTest::keyClick(m_window.get(), static_cast<Qt::Key>(key));
    m_screen->ensurePolished();
    constexpr int longerThanScrolling = 300;
    QTest::qWait(longerThanScrolling);
    Q_EMIT m_window->afterAnimating();

    QVERIFY(!edits.isEmpty());
    const int picked = edits.constLast().at(1).value<ao::ui::Argument>().shown().toInt();
    QVERIFY(picked >= least && picked <= most);
    const QString expected = QString::number(picked);
    const QRect place = rectOf(u"o"_s + expected);
    QVERIFY(m_screen->item(u"o"_s + expected)->isVisible());
    QVERIFY(place.top() >= 0 && place.bottom() <= windowSize.height());
}

void ControlsTest::aLongListShowsThePickedOption()
{
    show(longList(), {.texts = {{u"mode"_s, u"35"_s}}, .lists = {}});
    QVERIFY(m_screen != nullptr);

    click(u"mode"_s);

    const QRect place = rectOf(u"o35"_s);
    QVERIFY(place.top() >= 0 && place.bottom() <= windowSize.height());
    QVERIFY(place.height() > 0);
}

namespace {

constexpr int areaWidth = 120;

QString textArea()
{
    return u"<textarea id=\"area\" bind=\"area\"></textarea>"_s;
}

QString areaStyle()
{
    return u"textarea { width: 120px; height: 60px; font-size: 14px; }"_s;
}

} // namespace

void ControlsTest::aTextAreaTakesSeveralLines()
{
    show(textArea(), {}, areaStyle());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"area"_s);

    type(u"ab"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Return);
    type(u"cd"_s);

    QCOMPARE(lastEdit(edits), u"area=ab\ncd"_s);
}

void ControlsTest::aTextAreaWrapsAndScrolls()
{
    show(textArea(), {.texts = {{u"area"_s, u"word "_s.repeated(8)}}, .lists = {}}, areaStyle());
    QVERIFY(m_screen != nullptr);
    click(u"area"_s);
    const QQuickItem *text = m_window->activeFocusItem();
    QVERIFY(text != nullptr);
    // Wrapped: it has more lines than the single line that the text would take.
    QVERIFY(text->property("lineCount").toInt() > 1);
    QVERIFY(text->property("contentWidth").toDouble() <= areaWidth);

    // More lines than fit: the end of the text is still where the cursor is, inside the box.
    QTest::keyClick(m_window.get(), Qt::Key_End, Qt::ControlModifier);
    for (int i = 0; i < 20; ++i) {
        QTest::keyClick(m_window.get(), Qt::Key_Return);
    }
    m_screen->ensurePolished();
    const QRectF cursor = text->property("cursorRectangle").toRectF();
    const QRectF cursorInArea = text->mapRectToItem(m_screen->item(u"area"_s), cursor);
    QVERIFY(text->y() < 0);
    QVERIFY(cursorInArea.bottom() <= m_screen->item(u"area"_s)->height() + 1);
    QVERIFY(cursorInArea.top() >= 0);

    // The mouse wheel scrolls it back.
    const double scrolled = text->y();
    scroll(centerOf(u"area"_s), -3);
    QVERIFY(text->y() > scrolled);
}

void ControlsTest::theWheelScrollsAsManyLinesAsTheSystemSays()
{
    show(textArea(), {.texts = {{u"area"_s, u"line\n"_s.repeated(50)}}, .lists = {}}, areaStyle());
    QVERIFY(m_screen != nullptr);
    click(u"area"_s);
    const QQuickItem *text = m_window->activeFocusItem();
    QVERIFY(text != nullptr);
    auto *hints = QGuiApplication::styleHints();
    const int usual = hints->wheelScrollLines();
    const auto restore = qScopeGuard([hints, usual] { hints->setWheelScrollLines(usual); });

    const auto distance = [this, text, hints](int lines) {
        hints->setWheelScrollLines(lines);
        const double before = text->y();
        scroll(centerOf(u"area"_s), -1);
        return text->y() - before;
    };
    QTest::keyClick(m_window.get(), Qt::Key_End, Qt::ControlModifier);
    const double line = QFontMetricsF(text->property("font").value<QFont>()).lineSpacing();
    // The text moves by whole pixels.
    constexpr double pixel = 1;
    QCOMPARE_LT(std::abs(distance(1) - line), pixel);
    QCOMPARE_LT(std::abs(distance(4) - 4 * line), pixel);
    // Windows says this for a whole page.
    QCOMPARE_LT(std::abs(distance(-1) - 3 * line), pixel);
}

void ControlsTest::aTextAreaKeepsItsSize()
{
    show(u"<div id=\"row\"><textarea id=\"a\" bind=\"a\"></textarea></div>"_s, {}, u"#row { display: flex; }"_s);
    QVERIFY(m_screen != nullptr);
    const QSizeF empty = m_screen->item(u"a"_s)->size();
    QVERIFY(empty.width() > 0 && empty.height() > 0);

    m_screen->setValue(u"a"_s, u"a very long text\n"_s.repeated(20));
    m_screen->ensurePolished();

    QCOMPARE(m_screen->item(u"a"_s)->size(), empty);
}

void ControlsTest::aTextAreaFollowsItsValue()
{
    show(textArea() + u"<textarea id=\"other\" bind=\"area\"></textarea>"_s, {}, areaStyle());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    m_screen->setValue(u"area"_s, u"one\ntwo"_s);

    QCOMPARE(edits.size(), 0);
    for (const auto &id : {u"area"_s, u"other"_s}) {
        QCOMPARE(editOf(id)->property("text").toString(), u"one\ntwo"_s);
    }
}

void ControlsTest::tabLeavesATextArea()
{
    show(textArea() + u"<input id=\"next\" bind=\"next\">"_s, {}, u"input:focus { height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    click(u"area"_s);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    QTest::keyClick(m_window.get(), Qt::Key_Tab);
    m_screen->ensurePolished();

    constexpr double focusedHeight = 50;
    QCOMPARE(m_screen->item(u"next"_s)->height(), focusedHeight);
    QCOMPARE(edits.size(), 0);
}

void ControlsTest::textInACapturedPanelIsDrawnFromCurves_data()
{
    QTest::addColumn<QString>("control");

    QTest::newRow("field") << u"<input id=\"name\">"_s;
    QTest::newRow("area") << u"<textarea id=\"name\"></textarea>"_s;
}

// Native letters are made for one size, so text that an effect draws again takes the curves, as other text does.
void ControlsTest::textInACapturedPanelIsDrawnFromCurves()
{
    QFETCH(const QString, control);
    const QString content = u"<div class.blurred=\"{blurred}\">"_s + control + u"</div>"_s;
    const QString css = u".blurred { filter: blur(2px); }"_s;
    const Model blurred{.texts = {{u"blurred"_s, u"true"_s}}, .lists = {}};
    const auto isCurves = [this] {
        return editOf(u"name"_s)->property("renderType").toInt() == static_cast<int>(QSGTextNode::CurveRendering);
    };

    show(content, blurred, css);
    QVERIFY(m_screen != nullptr);
    QTRY_VERIFY(isCurves());

    m_screen->setModel({});
    QTRY_VERIFY(!isCurves());
    m_screen->setModel(blurred);
    QTRY_VERIFY(isCurves());
}

void ControlsTest::aTextAreaHasAPlaceholder()
{
    show(u"<textarea id=\"a\" placeholder=\"one two three four five six seven eight nine ten\"></textarea>"_s, {},
         darkPage + u"textarea { width: 100px; height: 80px; } textarea::placeholder { opacity: 1; }"_s);
    QVERIFY(m_screen != nullptr);
    const ElementItem *placeholder = partOf(u"a"_s, u"placeholder"_s);
    QVERIFY(placeholder != nullptr && placeholder->isVisible());

    // It wraps, and it starts at the top.
    QVERIFY(placeholder->height() > m_screen->item(u"a"_s)->height() / 4);
    QVERIFY(placeholder->y() < 4);
    QVERIFY(placeholder->width() <= m_screen->item(u"a"_s)->width());
}

namespace {

constexpr double sliderWidth = 200;
constexpr double thumbSize = 16;

QString slider(const QString &attributes = QString())
{
    return u"<input type=\"range\" id=\"r\" bind=\"r\" %1>"_s.arg(attributes);
}

QString sliderStyle()
{
    return u"#r { width: 200px; } #r::thumb { width: 16px; height: 16px; }"_s;
}

QString valueOfEdit(const QSignalSpy &edits)
{
    return edits.isEmpty() ? QString() : edits.constLast().at(1).value<ao::ui::Argument>().shown();
}

} // namespace

void ControlsTest::aSliderFollowsTheMouse()
{
    show(slider(), {}, sliderStyle());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    const QRect track = rectOf(u"r"_s);
    QCOMPARE(track.width(), static_cast<int>(sliderWidth));
    const int middle = track.center().y();
    const int usable = track.width() - static_cast<int>(thumbSize);
    const int start = track.left() + static_cast<int>(thumbSize / 2);

    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, {start + usable / 2, middle});
    QCOMPARE(valueOfEdit(edits), u"50"_s);

    // Dragging follows the mouse, also outside of the track.
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, {start + usable / 4, middle});
    QCOMPARE(valueOfEdit(edits), u"25"_s);
    QTest::mouseMove(m_window.get(), {start + usable * 3 / 4, middle + 40});
    QCOMPARE(valueOfEdit(edits), u"75"_s);
    QTest::mouseMove(m_window.get(), {track.right() + 100, middle});
    QCOMPARE(valueOfEdit(edits), u"100"_s);
    QTest::mouseMove(m_window.get(), {track.left() - 100, middle});
    QCOMPARE(valueOfEdit(edits), u"0"_s);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, {track.left() - 100, middle});
    m_screen->ensurePolished();

    // The thumb reaches out of the track, and the mouse takes it there as well.
    const QRect thumb
        = partOf(u"r"_s, u"thumb"_s)->mapRectToScene(QRectF({0, 0}, QSizeF(thumbSize, thumbSize))).toRect();
    QCOMPARE(thumb.left(), track.left());
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, {thumb.center().x(), thumb.top() + 1});
    QTest::mouseMove(m_window.get(), {start + usable / 2, middle});
    QCOMPARE(valueOfEdit(edits), u"50"_s);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, {start + usable / 2, middle});
}

void ControlsTest::aSliderFollowsTheKeyboard_data()
{
    QTest::addColumn<int>("key");
    QTest::addColumn<QString>("expected");
    QTest::newRow("right") << static_cast<int>(Qt::Key_Right) << u"55"_s;
    QTest::newRow("up") << static_cast<int>(Qt::Key_Up) << u"55"_s;
    QTest::newRow("left") << static_cast<int>(Qt::Key_Left) << u"45"_s;
    QTest::newRow("down") << static_cast<int>(Qt::Key_Down) << u"45"_s;
    QTest::newRow("home") << static_cast<int>(Qt::Key_Home) << u"10"_s;
    QTest::newRow("end") << static_cast<int>(Qt::Key_End) << u"90"_s;
    QTest::newRow("page up") << static_cast<int>(Qt::Key_PageUp) << u"60"_s;
    QTest::newRow("page down") << static_cast<int>(Qt::Key_PageDown) << u"40"_s;
}

void ControlsTest::aSliderFollowsTheKeyboard()
{
    QFETCH(int, key);
    QFETCH(QString, expected);
    show(slider(u"min=\"10\" max=\"90\" step=\"5\""_s), {.texts = {{u"r"_s, u"50"_s}}, .lists = {}}, sliderStyle());
    QVERIFY(m_screen != nullptr);
    m_screen->item(u"r"_s)->forceActiveFocus();
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    QTest::keyClick(m_window.get(), static_cast<Qt::Key>(key));

    QCOMPARE(valueOfEdit(edits), expected);
}

void ControlsTest::aSliderShowsItsValue()
{
    show(slider(), {.texts = {{u"r"_s, u"0"_s}}, .lists = {}}, sliderStyle());
    QVERIFY(m_screen != nullptr);
    const ElementItem *thumb = partOf(u"r"_s, u"thumb"_s);
    QVERIFY(thumb != nullptr);
    QCOMPARE(thumb->x(), 0.0);
    // Centered on the track.
    QCOMPARE(thumb->y(), (m_screen->item(u"r"_s)->height() - thumbSize) / 2);

    m_screen->setValue(u"r"_s, u"100"_s);
    m_screen->ensurePolished();
    QCOMPARE(thumb->x(), sliderWidth - thumbSize);

    m_screen->setValue(u"r"_s, u"50"_s);
    m_screen->ensurePolished();
    QCOMPARE(thumb->x(), (sliderWidth - thumbSize) / 2);

    // Without a value it is in the middle, as in browsers.
    m_screen->setValue(u"r"_s, QString());
    m_screen->ensurePolished();
    QCOMPARE(thumb->x(), (sliderWidth - thumbSize) / 2);
}

void ControlsTest::aSliderCanBeStyled()
{
    show(slider(), {.texts = {{u"r"_s, u"0"_s}}, .lists = {}},
         u"screen { background: #000; } #r { height: 10px; background: #00f; border-radius: 0; margin: 20px; }"
         u"#r::thumb { width: 30px; height: 30px; border-radius: 0; background: #f00; }"_s);
    QVERIFY(m_screen != nullptr);
    const ElementItem *thumb = partOf(u"r"_s, u"thumb"_s);
    QCOMPARE(thumb->width(), 30.0);
    const QImage image = picture();
    const QRect track = rectOf(u"r"_s);

    QVERIFY(hasPixelOf(image, track, Qt::blue));
    QVERIFY(hasPixelOf(image, thumb->mapRectToScene(QRectF({0, 0}, thumb->size())).toRect(), Qt::red));
}

void ControlsTest::aDisabledSliderDoesNothing()
{
    show(slider(u"disabled=\"true\""_s), {.texts = {{u"r"_s, u"50"_s}}, .lists = {}}, sliderStyle());
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);

    click(u"r"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Right);

    QCOMPARE(edits.size(), 0);
}

void ControlsTest::theWheelGoesThroughAList()
{
    show(u"<div id=\"place\" scroll-through=\"place\"><div>wit</div></div>"
         "<div id=\"off\" scroll-through=\"off\" disabled=\"true\">x</div>"_s);
    QStringList actions;
    connect(m_screen, &Screen::actionRequested, this,
            [&actions](const ao::ui::Request &request) { actions.append(request.name()); });
    scroll(centerOf(u"place"_s), 1);
    QCOMPARE(actions, QStringList{u"place.next"_s});
    scroll(centerOf(u"place"_s), -2);
    QCOMPARE(actions, (QStringList{u"place.next"_s, u"place.previous"_s, u"place.previous"_s}));
    // A touchpad has many small ones.
    actions.clear();
    scroll(centerOf(u"place"_s), 0.5);
    QCOMPARE(actions, QStringList());
    scroll(centerOf(u"place"_s), 0.5);
    QCOMPARE(actions, QStringList{u"place.next"_s});
    scroll(centerOf(u"off"_s), 1);
    QCOMPARE(actions.size(), 1);
}

void ControlsTest::theMouseTellsOnceWhatItHasSelected()
{
    show(u"<input id=\"say\" bind=\"say\">"_s,
         {.texts = {{u"say"_s, u"one two three"_s}}, .lists = {}, .fields = {}, .searches = {}});
    QSignalSpy selected(m_screen, &Screen::textSelected);
    const QRect field = rectOf(u"say"_s);
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, {field.left() + 12, field.center().y()});
    selected.clear();
    QTest::mouseMove(m_window.get(), {field.left() + 30, field.center().y()});
    QTest::mouseMove(m_window.get(), {field.left() + 60, field.center().y()});
    QCOMPARE(selected.size(), 0);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, {field.left() + 60, field.center().y()});
    QVERIFY(!selected.isEmpty());
    QCOMPARE(selected.constLast().at(0).toString(), u"say"_s);
    QVERIFY(selected.constLast().at(2).toLongLong() > 1);

    m_screen->selectText(u"say"_s, 4, 3);
    QCOMPARE(editOf(u"say"_s)->property("selectedText").toString(), u"two"_s);
    m_screen->selectText(u"say"_s, 7, 0);
    QCOMPARE(editOf(u"say"_s)->property("selectedText").toString(), QString());
    QCOMPARE(editOf(u"say"_s)->property("cursorPosition").toInt(), 7);
}

void ControlsTest::anElementLiesNextToTheSelectedWords()
{
    show(u"<div id=\"box\"><input id=\"say\" bind=\"say\"><div id=\"popup\" next-to=\"say\"></div></div>"_s,
         {.texts = {{u"say"_s, u"one two three four five six"_s}}, .lists = {}, .fields = {}, .searches = {}},
         u"#box { position: absolute; left: 20px; top: 150px; width: 300px; height: 30px; overflow: hidden; }"
         "#say { width: 300px; height: 30px; } #popup { width: 40px; height: 20px; --distance: 5px; }"_s);
    // The box around it does not cut it off.
    m_screen->selectText(u"say"_s, 7, 0);
    m_screen->ensurePolished();
    const int atCursor = rectOf(u"popup"_s).left();
    QCOMPARE(rectOf(u"popup"_s).top(), 125);
    m_screen->selectText(u"say"_s, 14, 4);
    m_screen->ensurePolished();
    const int first = rectOf(u"popup"_s).left();
    QVERIFY(first > atCursor);
    QCOMPARE(rectOf(u"popup"_s).top(), 125);
    m_screen->selectText(u"say"_s, 19, 4);
    m_screen->ensurePolished();
    QVERIFY(rectOf(u"popup"_s).left() > first);
    // It stays in the window.
    m_screen->selectText(u"say"_s, 0, 1);
    m_screen->ensurePolished();
    QVERIFY(rectOf(u"popup"_s).left() >= 0);
}

void ControlsTest::anElementAvoidsWhatTheThemeSays()
{
    const QString css = u"#stage { position: absolute; left: 0; top: 0; width: 400px; height: 200px; }"
                        "#say { position: absolute; left: 50px; top: 160px; width: 300px; height: 30px; }"
                        "#popup { width: 40px; height: 20px; }"_s;
    const QString page = u"<div id=\"stage\"></div><input id=\"say\" bind=\"say\">"_s;
    show(page + u"<div id=\"popup\" next-to=\"say\"></div>"_s, {}, css);
    QCOMPARE(rectOf(u"popup"_s).top(), 140);
    // The field lies on the stage.
    show(page + u"<div id=\"popup\" next-to=\"say\" avoid=\"nothing stage\"></div>"_s, {}, css);
    QCOMPARE(rectOf(u"popup"_s).top(), 200);
}

QTEST_MAIN(ControlsTest)
#include "tst_controls.moc"
