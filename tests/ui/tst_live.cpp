// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "typedfields.h"
#include "ui/condition.h"
#include "ui/screen.h"
#include "ui/theme.h"

#include <QClipboard>
#include <QElapsedTimer>
#include <QFile>
#include <QImage>
#include <QQuickWindow>
#include <QSGRectangleNode>
#include <QSet>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <algorithm>
#include <functional>
#include <memory>
#include <vector>

using namespace Qt::StringLiterals;
using ao::ui::Argument;
using ao::ui::Condition;
using ao::ui::ElementItem;
using ao::ui::loadTheme;
using ao::ui::Model;
using ao::ui::Request;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(400, 300);

QString textOf(const Request &request)
{
    return request.argument().isEmpty() ? request.name() : request.name() + u'(' + request.argument().shown() + u')';
}

// Nothing but the engine makes one out of a text.
static_assert(!std::is_constructible_v<Argument, QString> && !std::is_constructible_v<Request, QString>);

void edit(Model &model, const QString &name, const std::function<void(QList<Model::Entry> &)> &change)
{
    QList<Model::Entry> list = model.lists.take(name);
    change(list);
    model.lists.insert(name, list);
}

} // namespace

// A page follows its values while it is open.
class RedItem : public QQuickItem
{
    Q_OBJECT

public:
    RedItem() { setFlag(ItemHasContents); }

protected:
    QSGNode *updatePaintNode(QSGNode *oldNode, UpdatePaintNodeData * /*data*/) override
    {
        auto *node = static_cast<QSGRectangleNode *>(oldNode);
        if (node == nullptr) {
            node = window()->createRectangleNode();
            node->setColor(Qt::red);
        }
        node->setRect(boundingRect());
        return node;
    }
};

class LiveTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void conditions_data();
    void conditions();
    void brokenConditions_data();
    void brokenConditions();
    void typedTextOnlyShows();
    void nothingIsTypedIntoOtherValues();
    void anActionSaysWhereItsTextIsFrom();
    void aChoiceChangesNoOtherValue();
    void aFieldCanOnlyShow();
    void textFollowsItsValue();
    void conditionsShowAndHide();
    void classesFollowTheirValue();
    void listsGrowAndShrink();
    void onlyChangedEntriesAreMadeAgain();
    void entriesFollowValuesFromOutside();
    void entriesFollowListsInsideThem();
    void entriesHaveListsOfTheirOwn();
    void listsInsideNewElementsAreFilled();
    void aChangedEntryRestylesItsNeighbours();
    void anEmptyListRestylesItsNeighbours();
    void whatStaysKeepsItsItem();
    void entriesKeepTheirItemsWhenOthersComeAndGo_data();
    void entriesKeepTheirItemsWhenOthersComeAndGo();
    void hiddenAnimationsGoOnInView();
    void typingSurvivesAChange();
    void aFocusedFieldCanDisappear();
    void anOpenListCanDisappear();
    void aClickCanRemoveWhatWasClicked();
    void newElementsStandInOrder();
    void aClassGivesOtherElementsTheirGeneratedBoxes();
    void whatAppearsLaterFinishesItsAnimation();
    void siblingSelectorsFollowTheList();
    void emptinessFollowsTheContent();
    void focusSelectorsFollowTheFocus();
    void whatIsInheritedOnRequestFollowsTheParent();
    void textFollowsHowItIsWritten_data();
    void textFollowsHowItIsWritten();
    void shortTextsKeepTheirLines();
    void sizesFollowBoxSizingAndAspectRatio_data();
    void sizesFollowBoxSizingAndAspectRatio();
    void thePointerFollowsTheStyle();
    void keyframesTimeThemselves();
    void fixedElementsStayWhileThePageScrolls();
    void wideContentScrollsToTheSide();
    void onlyWhatCanScrollTakesTheWheel();
    void hiddenOverflowIsCutOff();
    void theMouseComesAndGoes();
    void markedTextIsCopied();
    void aWrappedLineIsCopiedWhole();
    void aDoubleClickMarksAWord();
    void onlySelectableTextIsMarked();
    void linksInMarkedTextStillWork();
    void aFieldKeepsTheKeyboardWhileTextIsMarked();
    void markedTextStaysWhileLinesCome();
    void markingScrollsAtTheEdge();
    void aDoubleClickIsNoSecondClick();
    void theRightButtonHasItsOwnAction();
    void aClickIsHeard();
    void whatIsCommonStaysWithEveryModel();
    void theZoomChangesPixelsOnly();
    void anEdgeIsPulled_data();
    void anEdgeIsPulled();
    void aLockedLayoutStays();
    void thePlayersStyleComesLast();
    void theScrollbarFollowsTheMouse();
    void theThemeStylesTheScrollbar();
    void aThemeHidesTheScrollbar();
    void picturesOfTheProgramAreAskedForInView();
    void picturesOfElementsHaveALimit();
    void whatComesIsHeard();
    void aListStaysWhenWhatIsBeforeItGoes();
    void aLongListOpensWithoutWhatIsFar();
    void lazyElementsAreFilledCloseToTheView();
    void lazyElementsFollowTheirValues();
    void farLazyElementsFollowTheirStyle();
    void aFarLazyElementCanBeRevealed();
    void lazyElementsKeepTheirOrder();
    void aLazyElementKeepsItsFocusedField();
    void lazyElementsWithoutAHeightWork();
    void aPictureOfTheProgramTakesThePlaceOfItsPlaceholder();
    void aSecondListScrollsUnderTheMouse();
    void aLogStaysAtItsEnd();
    void hasFollowsWhatIsInside();
    void hasFollowsStatesInside();
    void containerRulesFollowTheSize();
    void aClassComesFromTheModel();
    void keysArriveAfterTheFocusedElementWent();
    void manyElementsGoAtOnce();
    void aLongTextIsCutToItsLines();
    void anItemOfTheProgramLiesInItsElement();
    void aButtonInsideAppearsUnderTheMouse_data();
    void aButtonInsideAppearsUnderTheMouse();

private:
    void show(const QString &content, const Model &model = {}, const QString &css = {});
    [[nodiscard]] std::unique_ptr<Screen> freshScreen(const Model &model) const;
    void click(const QString &id);
    // With the button down, from the left of one element to the right of another.
    void mark(const QString &from, const QString &to);
    [[nodiscard]] QString copied() const;
    void update();

    std::unique_ptr<QTemporaryDir> m_folder;
    ao::ui::LoadedTheme m_theme;
    std::unique_ptr<QQuickWindow> m_window;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void LiveTest::show(const QString &content, const Model &model, const QString &css)
{
    m_screen = nullptr;
    m_folder = std::make_unique<QTemporaryDir>();
    const auto write = [this](const QString &name, const QString &text) {
        QFile file(m_folder->filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) >= 0;
    };
    QVERIFY(write(u"style.css"_s, u"screen { display: block; font-size: 15px; } "_s + css));
    QVERIFY(write(u"layout.html"_s,
                  u"<html><head><link href=\"style.css\"></head><body><screen name=\"test\">"_s + content
                      + u"</screen></body></html>"_s));
    m_theme = loadTheme(m_folder->path());
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));

    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = freshScreen(withFields(content, model)).release();
    m_window->show();
    m_window->requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(m_window.get()));
    update();
}

std::unique_ptr<Screen> LiveTest::freshScreen(const Model &model) const
{
    auto screen = std::make_unique<Screen>(*m_theme, u"test"_s, model, m_window->contentItem());
    screen->setSize(windowSize);
    screen->ensurePolished();
    return screen;
}

void LiveTest::update()
{
    m_screen->ensurePolished();
    (void)m_window->grabWindow();
}

void LiveTest::click(const QString &id)
{
    const ElementItem *item = m_screen->item(id);
    const QPoint place = item->mapToScene(item->boundingRect().center()).toPoint();
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, place);
}

void LiveTest::mark(const QString &from, const QString &to)
{
    const ElementItem *first = m_screen->item(from);
    const ElementItem *last = m_screen->item(to);
    const QPoint start = first->mapToScene({0, first->height() / 2}).toPoint();
    const QPoint end = last->mapToScene({last->width() - 1, last->height() / 2}).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, start);
    QTest::mouseMove(m_window.get(), end);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, end);
}

QString LiveTest::copied() const
{
    QGuiApplication::clipboard()->setText(u"nothing"_s);
    QTest::keySequence(m_window.get(), QKeySequence::Copy);
    return QGuiApplication::clipboard()->text();
}

void LiveTest::conditions_data()
{
    QTest::addColumn<QString>("condition");
    QTest::addColumn<bool>("result");

    // Here "yes" is "true", "mode" is "shout", "count" is "3", and everything else is empty.
    QTest::newRow("nothing") << QString() << true;
    QTest::newRow("value") << u"yes"_s << true;
    QTest::newRow("empty value") << u"no"_s << false;
    QTest::newRow("not") << u"!no"_s << true;
    QTest::newRow("both") << u"yes && no"_s << false;
    QTest::newRow("either") << u"no || yes"_s << true;
    QTest::newRow("and binds tighter") << u"yes || yes && no"_s << true;
    QTest::newRow("brackets") << u"(yes || yes) && no"_s << false;
    QTest::newRow("not a bracket") << u"!(no || yes)"_s << false;
    QTest::newRow("text") << u"mode == 'shout'"_s << true;
    QTest::newRow("other text") << u"mode != 'shout'"_s << false;
    QTest::newRow("number") << u"count==3"_s << true;
    QTest::newRow("empty text") << u"no == ''"_s << true;
    QTest::newRow("capital letters") << u"chat.letterTime == 40"_s << true;
    QTest::newRow("mixed") << u"!no && (mode == 'talk' || count != 4)"_s << true;
}

void LiveTest::conditions()
{
    QFETCH(QString, condition);
    QFETCH(bool, result);
    const QHash<QString, QString> values{
        {u"yes"_s, u"true"_s}, {u"mode"_s, u"shout"_s}, {u"count"_s, u"3"_s}, {u"chat.letterTime"_s, u"40"_s}};

    const auto read = Condition::read(condition);

    QVERIFY(read.has_value());
    QCOMPARE(read->isMet([&values](const QString &name) { return values.value(name); }), result);
}

void LiveTest::brokenConditions_data()
{
    QTest::addColumn<QString>("condition");

    QTest::newRow("unfinished") << u"yes &&"_s;
    QTest::newRow("two values") << u"yes no"_s;
    QTest::newRow("open bracket") << u"(yes"_s;
    QTest::newRow("closed bracket") << u"yes)"_s;
    QTest::newRow("open text") << u"mode == 'shout"_s;
    QTest::newRow("name on the right") << u"mode == other"_s;
    QTest::newRow("text on the left") << u"'shout' == mode"_s;
    QTest::newRow("one =") << u"mode = 'shout'"_s;
    QTest::newRow("unknown sign") << u"yes + no"_s;
    constexpr int veryDeep = 20'000;
    QTest::newRow("deep") << u"!"_s.repeated(veryDeep) + u"yes"_s;
}

void LiveTest::brokenConditions()
{
    QFETCH(QString, condition);

    QVERIFY(!Condition::read(condition).has_value());
}

void LiveTest::textFollowsItsValue()
{
    show(u"<div id=\"row\"><div id=\"a\">{name}</div></div>"_s, {.texts = {{u"name"_s, u"Nick"_s}}, .lists = {}},
         u"#row { display: flex; }"_s);
    QVERIFY(m_screen != nullptr);
    const double before = m_screen->item(u"a"_s)->width();

    m_screen->setValue(u"name"_s, u"Phoenix Wright"_s);
    update();
    QVERIFY(m_screen->item(u"a"_s)->width() > before);

    m_screen->setValue(u"name"_s, {});
    update();
    QCOMPARE(m_screen->item(u"a"_s)->size(), QSizeF(0, 0));
}

void LiveTest::conditionsShowAndHide()
{
    show(u"<div id=\"note\" if=\"mode == 'manual'\">Only this one</div><div id=\"end\">.</div>"_s);
    if (m_screen == nullptr) {
        QFAIL("The page did not load");
    }
    QVERIFY(m_screen->item(u"note"_s) == nullptr);
    const auto *end = m_screen->item(u"end"_s);
    QVERIFY(end != nullptr);
    const double before = end->y();

    m_screen->setValue(u"mode"_s, u"manual"_s);
    update();
    QVERIFY(m_screen->item(u"note"_s) != nullptr);
    QVERIFY(end->y() > before);

    m_screen->setValue(u"mode"_s, u"system"_s);
    update();
    QVERIFY(m_screen->item(u"note"_s) == nullptr);
    QCOMPARE(end->y(), before);
}

void LiveTest::classesFollowTheirValue()
{
    show(u"<div id=\"a\" class=\"card\" class.taken=\"{taken}\"></div>"_s, {},
         u".card { width: 10px; } .card.taken { width: 30px; } .taken::before { content: \"x\"; }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double free = 10;
    constexpr double taken = 30;
    QCOMPARE(m_screen->item(u"a"_s)->width(), free);
    QCOMPARE(m_screen->item(u"a"_s)->height(), 0.0);

    m_screen->setValue(u"taken"_s, u"true"_s);
    update();
    QCOMPARE(m_screen->item(u"a"_s)->width(), taken);
    // The mark in front only exists with the class.
    QVERIFY(m_screen->item(u"a"_s)->height() > 0);

    m_screen->setValue(u"taken"_s, u"false"_s);
    update();
    QCOMPARE(m_screen->item(u"a"_s)->width(), free);
    QCOMPARE(m_screen->item(u"a"_s)->height(), 0.0);
}

namespace {

Model withNames(const QStringList &names)
{
    Model model;
    for (const QString &name : names) {
        model.lists.append(u"players"_s, Model::Entry{{u"name"_s, name}});
    }
    return model;
}

const auto playerList
    = [] { return u"<repeat model=\"players\" as=\"p\"><div id=\"{p.name}\">{p.name}</div></repeat>"_s; };

} // namespace

void LiveTest::onlyChangedEntriesAreMadeAgain()
{
    Model model = withNames({u"a"_s, u"b"_s, u"c"_s});
    show(u"<repeat model=\"players\" as=\"p\"><div id=\"{p.name}\" class.on=\"{p.on}\">{p.name}</div></repeat>"_s,
         model, u"div { width: 10px; } .on { width: 50px; }"_s);
    const QPointer<ElementItem> first = m_screen->item(u"a"_s);
    edit(model, u"players"_s, [](QList<Model::Entry> &list) { list[1].insert(u"on"_s, u"true"_s); });
    m_screen->setModel(model);
    update();
    QCOMPARE(m_screen->item(u"b"_s)->width(), 50.0);
    QCOMPARE(m_screen->item(u"a"_s)->width(), 10.0);
    QCOMPARE(m_screen->item(u"c"_s)->width(), 10.0);
    QCOMPARE(m_screen->item(u"a"_s), first.get());

    // Entries that are equal but made anew count as the same.
    Model again = withNames({u"a"_s, u"b"_s, u"c"_s});
    m_screen->setModel(again);
    update();
    QCOMPARE(m_screen->item(u"b"_s)->width(), 10.0);
    QCOMPARE(m_screen->item(u"a"_s), first.get());

    // One that is gone from the middle, with those after it unchanged.
    edit(again, u"players"_s, [](QList<Model::Entry> &list) { list.remove(1); });
    m_screen->setModel(again);
    update();
    QVERIFY(m_screen->item(u"b"_s) == nullptr);
    QVERIFY(m_screen->item(u"c"_s) != nullptr);
}

void LiveTest::entriesFollowValuesFromOutside()
{
    Model model = withNames({u"a"_s, u"b"_s});
    model.texts.insert(u"wide"_s, u"false"_s);
    show(u"<repeat model=\"players\" as=\"p\"><div id=\"{p.name}\" class.on=\"{wide}\">"
         "<div id=\"in-{p.name}\" if=\"wide == 'true'\"></div></div></repeat>"_s,
         model, u"div { width: 10px; } .on { width: 50px; }"_s);
    QCOMPARE(m_screen->item(u"b"_s)->width(), 10.0);
    model.texts[u"wide"_s] = u"true"_s;
    m_screen->setModel(model);
    update();
    QCOMPARE(m_screen->item(u"b"_s)->width(), 50.0);
    QVERIFY(m_screen->item(u"in-b"_s) != nullptr);
}

void LiveTest::entriesFollowListsInsideThem()
{
    Model model = withNames({u"a"_s, u"b"_s});
    model.lists.insert(u"marks"_s, {{{u"id"_s, u"x"_s}}});
    show(u"<repeat model=\"players\" as=\"p\"><div><repeat model=\"marks\" as=\"m\">"
         "<div id=\"{p.name}-{m.id}\"></div></repeat></div></repeat>"_s,
         model);
    QVERIFY(m_screen->item(u"b-x"_s) != nullptr);
    model.lists.append(u"marks"_s, {{u"id"_s, u"y"_s}});
    m_screen->setModel(model);
    update();
    QVERIFY(m_screen->item(u"a-y"_s) != nullptr);
    QVERIFY(m_screen->item(u"b-y"_s) != nullptr);
}

void LiveTest::entriesHaveListsOfTheirOwn()
{
    Model model = withNames({u"a"_s, u"b"_s});
    model.lists.insert(u"marks.a"_s, {{{u"id"_s, u"x"_s}}});
    show(u"<repeat model=\"players\" as=\"p\"><div id=\"{p.name}\"><repeat model=\"marks.{p.name}\" as=\"m\">"
         "<div id=\"{p.name}-{m.id}\"></div></repeat></div></repeat>"_s,
         model);
    QVERIFY(m_screen->item(u"a-x"_s) != nullptr);
    QVERIFY(m_screen->item(u"b-x"_s) == nullptr);
    const auto *kept = m_screen->item(u"a"_s);
    model.lists.append(u"marks.b"_s, {{u"id"_s, u"y"_s}});
    m_screen->setModel(model);
    update();
    QVERIFY(m_screen->item(u"b-y"_s) != nullptr);
    QVERIFY(m_screen->item(u"a-y"_s) == nullptr);
    QCOMPARE(m_screen->item(u"a"_s), kept);
}

void LiveTest::listsInsideNewElementsAreFilled()
{
    Model model = withNames({u"a"_s});
    show(u"<div if=\"open\"><div><repeat model=\"players\" as=\"p\"><div id=\"{p.name}\"></div></repeat></div></div>"_s,
         model);
    QVERIFY(m_screen->item(u"a"_s) == nullptr);
    model.texts.insert(u"open"_s, u"true"_s);
    m_screen->setModel(model);
    update();
    QVERIFY(m_screen->item(u"a"_s) != nullptr);
}

void LiveTest::aChangedEntryRestylesItsNeighbours()
{
    Model model = withNames({u"a"_s, u"b"_s, u"c"_s});
    show(u"<repeat model=\"players\" as=\"p\"><div id=\"{p.name}\" class.on=\"{p.on}\">{p.name}</div></repeat>"_s,
         model, u"div { width: 10px; } .on + div { width: 50px; }"_s);
    edit(model, u"players"_s, [](QList<Model::Entry> &list) { list[0].insert(u"on"_s, u"true"_s); });
    m_screen->setModel(model);
    update();
    QCOMPARE(m_screen->item(u"b"_s)->width(), 50.0);
    edit(model, u"players"_s, [](QList<Model::Entry> &list) { list[0].remove(u"on"_s); });
    edit(model, u"players"_s, [](QList<Model::Entry> &list) { list[1].insert(u"on"_s, u"true"_s); });
    m_screen->setModel(model);
    update();
    QCOMPARE(m_screen->item(u"b"_s)->width(), 10.0);
    QCOMPARE(m_screen->item(u"c"_s)->width(), 50.0);
}

void LiveTest::anEmptyListRestylesItsNeighbours()
{
    show(u"<div class=\"list\"><repeat model=\"players\" as=\"p\"><div id=\"{p.name}\"></div></repeat></div>"
         "<div id=\"hint\"></div>"_s,
         {}, u"#hint { width: 10px; } .list:empty + #hint { width: 50px; }"_s);
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 50.0);
    m_screen->setModel(withNames({u"a"_s}));
    update();
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 10.0);
    m_screen->setModel({});
    update();
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 50.0);
}

void LiveTest::listsGrowAndShrink()
{
    show(playerList(), withNames({u"a"_s, u"b"_s}));
    QVERIFY(m_screen != nullptr);

    m_screen->setModel(withNames({u"a"_s, u"b"_s, u"c"_s}));
    update();
    QVERIFY(m_screen->item(u"c"_s) != nullptr);
    QVERIFY(m_screen->item(u"c"_s)->y() > m_screen->item(u"b"_s)->y());

    m_screen->setModel(withNames({u"c"_s}));
    update();
    QVERIFY(m_screen->item(u"a"_s) == nullptr);
    QCOMPARE(m_screen->item(u"c"_s)->y(), 0.0);

    m_screen->setModel(withNames({}));
    update();
    QVERIFY(m_screen->item(u"c"_s) == nullptr);
}

void LiveTest::whatStaysKeepsItsItem()
{
    show(u"<div if=\"first\">x</div><div id=\"a\">{name}</div>"_s);
    QVERIFY(m_screen != nullptr);
    const ElementItem *item = m_screen->item(u"a"_s);

    m_screen->setValue(u"first"_s, u"true"_s);
    m_screen->setValue(u"name"_s, u"Nick"_s);
    update();

    QCOMPARE(m_screen->item(u"a"_s), item);
}

void LiveTest::entriesKeepTheirItemsWhenOthersComeAndGo_data()
{
    QTest::addColumn<QStringList>("after");
    QTest::addColumn<QStringList>("stay");

    const QStringList before{u"a"_s, u"b"_s, u"c"_s, u"d"_s, u"e"_s};
    QTest::newRow("one in front") << QStringList{u"x"_s, u"a"_s, u"b"_s, u"c"_s, u"d"_s, u"e"_s} << before;
    QTest::newRow("one behind") << before + QStringList{u"x"_s} << before;
    QTest::newRow("the oldest makes room")
        << QStringList{u"b"_s, u"c"_s, u"d"_s, u"e"_s, u"x"_s} << QStringList{u"b"_s, u"c"_s, u"d"_s, u"e"_s};
    QTest::newRow("only some") << QStringList{u"b"_s, u"d"_s} << QStringList{u"b"_s, u"d"_s};
    QTest::newRow("one moves to the end")
        << QStringList{u"b"_s, u"c"_s, u"d"_s, u"e"_s, u"a"_s} << QStringList{u"b"_s, u"c"_s, u"d"_s, u"e"_s};
    QTest::newRow("another one in between")
        << QStringList{u"a"_s, u"b"_s, u"x"_s, u"d"_s, u"e"_s} << QStringList{u"a"_s, u"b"_s, u"d"_s, u"e"_s};
    QTest::newRow("the other way round") << QStringList{u"e"_s, u"d"_s, u"c"_s, u"b"_s, u"a"_s} << QStringList{u"c"_s};
    QTest::newRow("twice the same") << QStringList{u"a"_s, u"a"_s, u"b"_s, u"c"_s, u"d"_s, u"e"_s}
                                    << QStringList{u"b"_s, u"c"_s, u"d"_s, u"e"_s};
}

void LiveTest::entriesKeepTheirItemsWhenOthersComeAndGo()
{
    QFETCH(QStringList, after);
    QFETCH(QStringList, stay);
    const auto modelOf = [](const QStringList &names) {
        Model model;
        for (const QString &name : names) {
            model.lists.append(u"players"_s, {{u"name"_s, name}});
        }
        return model;
    };
    show(u"<div id=\"list\"><repeat model=\"players\" as=\"p\"><div id=\"{p.name}\">{p.name}</div><p>-</p></repeat>"
         "<div id=\"end\"></div></div>"_s,
         modelOf({u"a"_s, u"b"_s, u"c"_s, u"d"_s, u"e"_s}));
    QHash<QString, const ElementItem *> items;
    for (const QString &name : std::as_const(stay)) {
        items.insert(name, m_screen->item(name));
    }

    m_screen->setModel(modelOf(after));
    update();

    for (const QString &name : std::as_const(stay)) {
        QCOMPARE(m_screen->item(name), items.value(name));
    }
    const std::unique_ptr<Screen> fresh = freshScreen(modelOf(after));
    const QList<ElementItem *> shown = m_screen->findChildren<ElementItem *>();
    const QList<ElementItem *> expected = fresh->findChildren<ElementItem *>();
    QCOMPARE(shown.size(), expected.size());
    QStringList order;
    double last = -1;
    for (const QString &name : std::as_const(after)) {
        if (!order.contains(name)) {
            const double top = m_screen->item(name)->mapToScene({}).y();
            QVERIFY(top > last);
            QCOMPARE(top, fresh->item(name)->mapToScene({}).y());
            last = top;
        }
        order.append(name);
    }
    QCOMPARE(m_screen->item(u"end"_s)->mapToScene({}).y(), fresh->item(u"end"_s)->mapToScene({}).y());
}

// What nobody sees does not ask for frames, and is where it should be once somebody does.
void LiveTest::hiddenAnimationsGoOnInView()
{
    show(u"<div id=\"list\"><div id=\"high\"></div><div id=\"moving\">text</div></div>"_s, {},
         u"#list { height: 100px; overflow-y: auto } #high { height: 1000px } "
         "#moving { animation: a 100ms forwards } @keyframes a { from { opacity: 0 } to { opacity: 0.5 } }"_s);
    const ElementItem *item = m_screen->item(u"moving"_s);

    m_screen->reveal(u"moving"_s);

    QTRY_COMPARE(item->opacity(), 0.5);
}

void LiveTest::typedTextOnlyShows()
{
    show(u"<div class=\"line\"><div id=\"read\" class.on=\"{note}\">[{note}]</div></div><div id=\"asked\" "
         u"if=\"note\">!</div>"
         "<div id=\"found\" found-by=\"{find}\">Apple pie</div><div id=\"lost\" found-by=\"{find}\">Bread</div>"
         "<div id=\"noted\" found-by=\"{note}\">Bread</div><input id=\"note\" bind=\"note\">"_s,
         {.texts = {}, .lists = {}, .fields = {}, .searches = {{u"find"_s, u"apple"_s}}},
         u".line { display: flex; } .on { height: 90px; }"_s);
    QVERIFY(m_screen != nullptr);
    const auto before = m_screen->areaOf(u"read"_s);
    click(u"note"_s);
    for (const char letter : QByteArray("apple")) {
        QTest::keyClick(m_window.get(), letter);
    }
    update();
    QCOMPARE(m_screen->model().fields.value(u"note"_s), u"apple"_s);

    QCOMPARE(m_screen->areaOf(u"read"_s), before);
    QVERIFY(m_screen->item(u"asked"_s) == nullptr);
    QVERIFY(m_screen->item(u"found"_s) != nullptr);
    QVERIFY(m_screen->item(u"lost"_s) == nullptr);
    // Only searches find something.
    QVERIFY(m_screen->item(u"noted"_s) != nullptr);
}

void LiveTest::nothingIsTypedIntoOtherValues()
{
    show(u"<input id=\"a\" bind=\"mode\"><div id=\"b\">{mode}</div>"_s,
         {.texts = {}, .lists = {}, .fields = {{u"mode"_s, {}}}});
    QVERIFY(m_screen != nullptr);
    m_screen->setModel({.texts = {{u"mode"_s, u"manual"_s}}, .lists = {}});
    update();
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"nothing can be typed into"_s));
    click(u"a"_s);
    QTest::keyClick(m_window.get(), 'x');
    update();
    QVERIFY(edits.isEmpty());
    QCOMPARE(m_screen->model().texts.value(u"mode"_s), u"manual"_s);
}

void LiveTest::anActionSaysWhereItsTextIsFrom()
{
    show(u"<div id=\"word\" on-click=\"go(1)\">a</div>"
         "<repeat model=\"names\" as=\"n\"><div id=\"entry\" on-click=\"go({n.name})\">b</div></repeat>"_s,
         {.texts = {}, .lists = {{u"names"_s, {{{u"name"_s, u"Maya"_s}}}}}});
    QVERIFY(m_screen != nullptr);
    QList<Argument> arguments;
    connect(m_screen, &Screen::actionRequested, this,
            [&arguments](const Request &request) { arguments.append(request.argument()); });
    click(u"word"_s);
    click(u"entry"_s);
    QCOMPARE(arguments.size(), 2);
    QCOMPARE(arguments.at(0).text(), u"1"_s);
    QCOMPARE(arguments.at(0).playerText(), std::nullopt);
    QCOMPARE(arguments.at(1).text(), std::nullopt);
    QCOMPARE(arguments.at(1).playerText(), std::nullopt);
    QCOMPARE(arguments.at(1).entryOf({{u"names"_s, u"name"_s}}), u"Maya"_s);
    QCOMPARE(arguments.at(1).entryOf({{u"name"_s, u"name"_s}, {u"names"_s, u"id"_s}, {u"others."_s, u"name"_s}}),
             std::nullopt);
}

void LiveTest::aChoiceChangesNoOtherValue()
{
    show(u"<input id=\"a\" type=\"checkbox\" bind=\"note\"><input id=\"b\" type=\"checkbox\" bind=\"nobody\">"
         "<input id=\"c\" type=\"checkbox\" bind=\"known\"><input bind=\"note\">"_s,
         {.texts = {{u"known"_s, QString()}}, .lists = {}});
    QVERIFY(m_screen != nullptr);
    m_screen->setModel({.texts = {{u"known"_s, QString()}}, .lists = {}, .fields = {{u"note"_s, QString()}}});
    update();
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"note"_s));
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"nobody"_s));
    click(u"a"_s);
    click(u"b"_s);
    click(u"c"_s);
    QCOMPARE(edits.size(), 1);
    QCOMPARE(edits.constFirst().constFirst().toString(), u"known"_s);
}

void LiveTest::aFieldCanOnlyShow()
{
    show(u"<input id=\"a\" readonly=\"yes\" bind=\"line\">"_s,
         {.texts = {}, .lists = {}, .fields = {{u"line"_s, u"/roll"_s}}});
    QVERIFY(m_screen != nullptr);
    const QSignalSpy edits(m_screen, &Screen::valueEdited);
    click(u"a"_s);
    QTest::keyClick(m_window.get(), 'x');
    QTest::keyClick(m_window.get(), Qt::Key_Backspace);
    QVERIFY(edits.isEmpty());
    QCOMPARE(m_screen->model().fields.value(u"line"_s), u"/roll"_s);
}

void LiveTest::typingSurvivesAChange()
{
    show(u"<div if=\"address\">{address}</div><input id=\"a\" bind=\"address\">"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);

    // Every letter changes the page around the field.
    for (const char letter : {'a', 'c'}) {
        QTest::keyClick(m_window.get(), letter);
        update();
    }
    QTest::keyClick(m_window.get(), Qt::Key_Left);
    update();
    QTest::keyClick(m_window.get(), 'b');
    update();

    QCOMPARE(m_window->activeFocusItem()->property("text").toString(), u"abc"_s);
}

void LiveTest::aFocusedFieldCanDisappear()
{
    show(u"<input id=\"a\" bind=\"x\" if=\"!hidden\">"_s, {}, u"input:focus { width: 5px; }"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);

    m_screen->setValue(u"hidden"_s, u"true"_s);
    update();

    QVERIFY(m_screen->item(u"a"_s) == nullptr);
}

void LiveTest::anOpenListCanDisappear()
{
    show(u"<select id=\"a\" bind=\"x\" if=\"!hidden\"><option id=\"o\">one</option></select><div id=\"b\">.</div>"_s);
    QVERIFY(m_screen != nullptr);
    click(u"a"_s);
    update();
    QVERIFY(m_screen->item(u"o"_s)->isVisible());

    m_screen->setValue(u"hidden"_s, u"true"_s);
    update();

    QVERIFY(m_screen->item(u"o"_s) == nullptr);
    // Nothing invisible is left that would catch the next click.
    const auto items = m_screen->childItems();
    QVERIFY(std::ranges::none_of(items, [](const QQuickItem *item) { return item->isVisible() && item->z() > 1; }));
}

void LiveTest::aClickCanRemoveWhatWasClicked()
{
    show(u"<div id=\"a\" on-click=\"hide\" if=\"!hidden\">Hide me</div>"_s);
    QVERIFY(m_screen != nullptr);
    connect(m_screen, &Screen::actionRequested, m_screen, [this] { m_screen->setValue(u"hidden"_s, u"true"_s); });

    click(u"a"_s);
    update();

    QVERIFY(m_screen->item(u"a"_s) == nullptr);
}

// Tab goes through the elements as they stand on the page, not as they came.
void LiveTest::newElementsStandInOrder()
{
    show(u"<input id=\"a\" bind=\"a\"><input id=\"b\" bind=\"b\" if=\"more\"><input id=\"c\" bind=\"c\">"_s, {},
         u"input:focus { height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double focusedHeight = 50;
    m_screen->setValue(u"more"_s, u"true"_s);
    update();

    click(u"a"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Tab);
    update();

    QCOMPARE(m_screen->item(u"b"_s)->height(), focusedHeight);
}

void LiveTest::aClassGivesOtherElementsTheirGeneratedBoxes()
{
    show(
        u"<div class=\"card\" class.on=\"{on}\"><div id=\"inside\" class=\"mark\"></div></div>"
        "<div id=\"next\" class=\"mark\"></div>"_s,
        {},
        u"screen { display: flex; } .on .mark::before, .on + .mark::after { content: \"x\"; display: block; width: 30px; }"_s);
    QCOMPARE(m_screen->item(u"inside"_s)->width(), 0.0);

    m_screen->setModel({.texts = {{u"on"_s, u"true"_s}}, .lists = {}});
    update();

    constexpr double boxWidth = 30;
    QCOMPARE(m_screen->item(u"inside"_s)->width(), boxWidth);
    QCOMPARE(m_screen->item(u"next"_s)->width(), boxWidth);
}

void LiveTest::whatAppearsLaterFinishesItsAnimation()
{
    show(u"<div id=\"box\" if=\"on\"></div>"_s, {},
         u"@keyframes appear { from { opacity: 0; } to { opacity: 1; } }"
         " #box { width: 30px; height: 30px; animation: appear 60ms ease-out; }"_s);

    m_screen->setValue(u"on"_s, u"true"_s);

    QTRY_VERIFY(m_screen->item(u"box"_s) != nullptr);
    QVERIFY(m_screen->item(u"box"_s)->opacity() < 1);
    // Only the window draws from here on, as in the program.
    QTRY_COMPARE(m_screen->item(u"box"_s)->opacity(), 1.0);
}

void LiveTest::siblingSelectorsFollowTheList()
{
    show(u"<div id=\"list\"><repeat model=\"players\" as=\"p\"><div id=\"{p.name}\"></div></repeat></div>"_s,
         withNames({u"a"_s, u"b"_s}),
         u"#list > div { width: 100px; height: 5px; } #list > div:nth-child(odd) { height: 10px; } "
         "#list > div:first-child { width: 20px; } #list > div:last-child { width: 30px; } "
         "#list > div:nth-last-child(2) + div { width: 40px; }"_s);
    QVERIFY(m_screen != nullptr);
    const auto sizeOf
        = [this](const QString &id) { return QSizeF(m_screen->item(id)->width(), m_screen->item(id)->height()); };

    QCOMPARE(sizeOf(u"a"_s), QSizeF(20, 10));
    QCOMPARE(sizeOf(u"b"_s), QSizeF(40, 5));

    m_screen->setModel(withNames({u"a"_s, u"b"_s, u"c"_s}));
    update();
    QCOMPARE(sizeOf(u"a"_s), QSizeF(20, 10));
    QCOMPARE(sizeOf(u"b"_s), QSizeF(100, 5));
    QCOMPARE(sizeOf(u"c"_s), QSizeF(40, 10));

    m_screen->setModel(withNames({u"b"_s, u"c"_s}));
    update();
    QCOMPARE(sizeOf(u"b"_s), QSizeF(20, 10));
    QCOMPARE(sizeOf(u"c"_s), QSizeF(40, 5));

    m_screen->setModel(withNames({u"c"_s}));
    update();
    QCOMPARE(sizeOf(u"c"_s), QSizeF(30, 10));
}

void LiveTest::emptinessFollowsTheContent()
{
    show(u"<div id=\"box\" class=\"b\"><span if=\"full\">x</span></div><div id=\"text\" class=\"b\">{words}</div>"_s,
         {}, u".b { height: 3px; } .b:empty { height: 7px; }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double filled = 3;
    constexpr double empty = 7;
    QCOMPARE(m_screen->item(u"box"_s)->height(), empty);
    QCOMPARE(m_screen->item(u"text"_s)->height(), empty);

    m_screen->setValue(u"full"_s, u"true"_s);
    m_screen->setValue(u"words"_s, u"some"_s);
    update();
    QCOMPARE(m_screen->item(u"box"_s)->height(), filled);
    QCOMPARE(m_screen->item(u"text"_s)->height(), filled);

    m_screen->setValue(u"full"_s, QString());
    m_screen->setValue(u"words"_s, QString());
    update();
    QCOMPARE(m_screen->item(u"box"_s)->height(), empty);
    QCOMPARE(m_screen->item(u"text"_s)->height(), empty);
}

void LiveTest::focusSelectorsFollowTheFocus()
{
    show(u"<div id=\"wrap\"><div id=\"btn\" on-click=\"go\">b</div></div><input id=\"field\" bind=\"f\">"_s, {},
         u"#btn { width: 10px; height: 10px; } #btn:focus { width: 20px; } #btn:focus-visible { height: 30px; } "
         "#wrap { width: 5px; } #wrap:focus-within { width: 77px; } "
         "#field { height: 10px; } #field:focus-visible { height: 44px; }"_s);
    QVERIFY(m_screen != nullptr);
    const auto sizeOf
        = [this](const QString &id) { return QSizeF(m_screen->item(id)->width(), m_screen->item(id)->height()); };
    QCOMPARE(sizeOf(u"btn"_s), QSizeF(10, 10));
    QCOMPARE(sizeOf(u"wrap"_s).width(), 5.0);

    // A click focuses it, but nobody needs to be told where the focus is.
    click(u"btn"_s);
    update();
    QCOMPARE(sizeOf(u"btn"_s), QSizeF(20, 10));
    QCOMPARE(sizeOf(u"wrap"_s).width(), 77.0);

    // A text field always shows it.
    click(u"field"_s);
    update();
    QCOMPARE(sizeOf(u"btn"_s), QSizeF(10, 10));
    QCOMPARE(sizeOf(u"wrap"_s).width(), 5.0);
    QCOMPARE(sizeOf(u"field"_s).height(), 44.0);

    QTest::keyClick(m_window.get(), Qt::Key_Backtab);
    update();
    QCOMPARE(sizeOf(u"btn"_s), QSizeF(20, 30));
    QCOMPARE(sizeOf(u"wrap"_s).width(), 77.0);
    QCOMPARE(sizeOf(u"field"_s).height(), 10.0);
}

void LiveTest::whatIsInheritedOnRequestFollowsTheParent()
{
    show(u"<div id=\"a\" class.tall=\"{tall}\"><div id=\"b\"><div id=\"c\">x</div></div></div>"
         "<div id=\"other\"><div id=\"d\">x</div></div>"_s,
         {},
         u"#a { height: 10px } #a.tall { height: 30px } #b, #c { height: inherit } "
         "#other { height: 12px } #d { height: inherit }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double before = 10;
    constexpr double after = 30;
    constexpr double beside = 12;
    QCOMPARE(m_screen->item(u"c"_s)->height(), before);
    QCOMPARE(m_screen->item(u"d"_s)->height(), beside);

    m_screen->setValue(u"tall"_s, u"true"_s);
    update();

    QCOMPARE(m_screen->item(u"c"_s)->height(), after);
    QCOMPARE(m_screen->item(u"d"_s)->height(), beside);
}

// The heights are whole numbers of lines, as Edge lays out the same markup.
void LiveTest::textFollowsHowItIsWritten_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<int>("lines");

    QTest::newRow("run together") << u""_s << 1;
    QTest::newRow("kept") << u"#a { white-space: pre }"_s << 3;
    QTest::newRow("kept and wrapped") << u"#a { white-space: pre-wrap }"_s << 3;
    QTest::newRow("lines kept") << u"#a { white-space: pre-line }"_s << 3;
    QTest::newRow("long words kept whole") << u"#a { width: 30px; overflow-wrap: normal }"_s << 4;
}

void LiveTest::textFollowsHowItIsWritten()
{
    QFETCH(QString, css);
    QFETCH(int, lines);
    show(u"<div id=\"a\">one\ntwo   three\nfourandfiveandsix</div>"_s, {},
         u"#a { width: 2000px; line-height: 20px; font-size: 16px } "_s + css);
    QVERIFY(m_screen != nullptr);
    constexpr double lineHeight = 20;

    QCOMPARE(m_screen->item(u"a"_s)->height(), lines * lineHeight);
}

// A row measures how wide the text would like to be before it places it.
void LiveTest::shortTextsKeepTheirLines()
{
    show(u"<div id=\"row\"><div id=\"a\">\n\nlonger line\nend</div></div>"_s, {},
         u"#row { display: flex; width: 300px } #a { white-space: pre-wrap; line-height: 20px; font-size: 16px }"_s);
    QVERIFY(m_screen != nullptr);
    constexpr double lineHeight = 20;
    QCOMPARE(m_screen->item(u"a"_s)->height(), 4 * lineHeight);
    QCOMPARE_GT(m_screen->item(u"a"_s)->width(), 50);
    QCOMPARE_LT(m_screen->item(u"a"_s)->width(), 200);
}

// Edge gave the same sizes, with "border-box" as the default there too.
void LiveTest::sizesFollowBoxSizingAndAspectRatio_data()
{
    QTest::addColumn<QString>("css");
    QTest::addColumn<double>("width");
    QTest::addColumn<double>("height");

    QTest::newRow("content box")
        << u"#a { box-sizing: content-box; width: 100px; height: 20px; padding: 10px; border-width: 2px; border-style: solid }"_s
        << 124.0 << 44.0;
    QTest::newRow("content box limits")
        << u"#a { box-sizing: content-box; width: 10px; min-width: 50px; max-height: 30px; height: 80px; padding: 5px }"_s
        << 60.0 << 40.0;
    QTest::newRow("content box percent") << u"#a { box-sizing: content-box; width: 50%; height: 10px; padding: 10px }"_s
                                         << 120.0 << 30.0;
    QTest::newRow("border box") << u"#a { box-sizing: border-box; width: 100px; height: 40px; padding: 10px }"_s
                                << 100.0 << 40.0;
    QTest::newRow("ratio from width") << u"#a { aspect-ratio: 2 }"_s << 200.0 << 100.0;
    QTest::newRow("ratio as two numbers") << u"#a { aspect-ratio: 1 / 2; width: 40px }"_s << 40.0 << 80.0;
    QTest::newRow("ratio from height") << u"#a { aspect-ratio: 2; height: 50px }"_s << 100.0 << 50.0;
    QTest::newRow("ratio with both sizes") << u"#a { aspect-ratio: 2; width: 30px; height: 30px }"_s << 30.0 << 30.0;
    QTest::newRow("ratio and a limit") << u"#a { aspect-ratio: 2; max-height: 60px }"_s << 120.0 << 60.0;
    QTest::newRow("ratio in a row")
        << u"#w { display: flex; align-items: flex-start } #a { aspect-ratio: 4 / 3; width: 80px }"_s << 80.0 << 60.0;
    QTest::newRow("ratio of the content box")
        << u"#a { box-sizing: content-box; aspect-ratio: 2; width: 100px; padding: 10px }"_s << 120.0 << 70.0;
}

void LiveTest::sizesFollowBoxSizingAndAspectRatio()
{
    QFETCH(QString, css);
    QFETCH(double, width);
    QFETCH(double, height);
    show(u"<div id=\"w\"><div id=\"a\"></div></div>"_s, {}, u"#w { width: 200px } "_s + css);
    QVERIFY(m_screen != nullptr);

    QCOMPARE(m_screen->item(u"a"_s)->width(), width);
    QCOMPARE(m_screen->item(u"a"_s)->height(), height);
}

void LiveTest::thePointerFollowsTheStyle()
{
    show(u"<div id=\"a\" on-click=\"go\">a</div><div id=\"b\" on-click=\"go\">b</div><div id=\"c\" class.off=\"{off}\" "
         "on-click=\"go\">c</div>"_s,
         {}, u"div { width: 50px; height: 20px } #b { cursor: grab } #c.off { pointer-events: none }"_s);
    QVERIFY(m_screen != nullptr);
    QCOMPARE(m_screen->item(u"a"_s)->cursor().shape(), Qt::PointingHandCursor);
    QCOMPARE(m_screen->item(u"b"_s)->cursor().shape(), Qt::OpenHandCursor);
    QCOMPARE(m_screen->item(u"c"_s)->acceptedMouseButtons(), Qt::LeftButton);

    m_screen->setValue(u"off"_s, u"true"_s);
    update();

    QCOMPARE(m_screen->item(u"c"_s)->acceptedMouseButtons(), Qt::NoButton);
    QCOMPARE(m_screen->item(u"c"_s)->cursor().shape(), Qt::ArrowCursor);
}

// The first keyframe waits for the end of its own step, long after the animation's own timing would have moved.
void LiveTest::keyframesTimeThemselves()
{
    show(u"<div id=\"a\">a</div>"_s, {},
         u"#a { animation: fade 1000s linear forwards; animation-delay: -250s } "
         "@keyframes fade { from { opacity: 0.2; animation-timing-function: steps(1) } to { opacity: 1 } }"_s);
    QVERIFY(m_screen != nullptr);
    update();

    QCOMPARE(m_screen->item(u"a"_s)->opacity(), 0.2);
}

void LiveTest::fixedElementsStayWhileThePageScrolls()
{
    show(u"<div id=\"page\"><div id=\"long\"><div id=\"fixed\"></div>"
         "<div id=\"list\"><div id=\"inside\"></div><div id=\"tall\"></div></div></div></div>"_s,
         {},
         u"#page { overflow: auto; height: 300px; } #long { height: 2000px; } #tall { height: 2000px; }"
         "#list { overflow: auto; height: 100px; } #fixed, #inside { position: fixed; top: 10px; height: 5px; }"
         "#fixed { left: 20px; } #inside { left: 40px; }"_s);
    QVERIFY(m_screen != nullptr);
    update();
    const auto placeOf = [this](const QString &id) { return m_screen->item(id)->mapToItem(m_screen, QPointF()); };
    QCOMPARE(placeOf(u"fixed"_s), QPointF(20, 10));
    QCOMPARE(placeOf(u"inside"_s), QPointF(40, 10));

    m_screen->scrollBy(150);

    QTRY_COMPARE(placeOf(u"long"_s).y(), -150.0);
    QCOMPARE(placeOf(u"fixed"_s), QPointF(20, 10));
    QCOMPARE(placeOf(u"inside"_s), QPointF(40, 10));
}

void LiveTest::wideContentScrollsToTheSide()
{
    show(
        u"<div id=\"list\"><div id=\"wide\"></div></div>"_s, {},
        u"#list { overflow: auto; padding: 0; width: 100px; height: 100px; } #wide { width: 1000px; height: 300px; }"_s);
    QVERIFY(m_screen != nullptr);
    update();
    const auto place = [this] { return m_screen->item(u"wide"_s)->mapToItem(m_screen->item(u"list"_s), QPointF()); };
    const QPoint origin = m_screen->item(u"list"_s)->mapToScene({}).toPoint();

    m_screen->scrollBy(QPointF(120, 40));
    QTRY_COMPARE(place(), QPointF(-120, -40));

    // The thumb is 32 wide, so it can go 68 to the right while the content moves by 900.
    m_screen->scrollBy(QPointF(-1000, 0));
    QTRY_COMPARE(place(), QPointF(0, -40));
    constexpr QPoint onThumb(10, 96);
    constexpr QPoint halfWay(44, 96);
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, origin + onThumb);
    QTest::mouseMove(m_window.get(), origin + halfWay);
    QTRY_COMPARE(place(), QPointF(-450, -40));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, origin + halfWay);
}

void LiveTest::onlyWhatCanScrollTakesTheWheel()
{
    show(u"<div id=\"page\"><div id=\"wide\"><div id=\"inside\"></div></div><div id=\"long\"></div></div>"_s, {},
         u"#page { overflow: auto; height: 300px; } #long { height: 2000px; }"
         "#wide { overflow-x: auto; overflow-y: hidden; width: 200px; height: 100px; }"
         "#inside { width: 900px; height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    update();
    const auto turn = [this](Qt::KeyboardModifiers modifiers) {
        const QPointF at = m_screen->item(u"wide"_s)->mapToScene(QPointF(10, 10));
        QWheelEvent event(at, at, {}, QPoint(0, -QWheelEvent::DefaultDeltasPerStep), Qt::NoButton, modifiers,
                          Qt::NoScrollPhase, false);
        QCoreApplication::sendEvent(m_window.get(), &event);
    };
    turn(Qt::ShiftModifier);
    QTRY_COMPARE(m_screen->item(u"inside"_s)->mapToItem(m_screen->item(u"wide"_s), QPointF()), QPointF(-100, 0));

    turn({});
    QTRY_COMPARE(m_screen->item(u"long"_s)->mapToItem(m_screen->item(u"page"_s), QPointF()).y(), 0.0);
}

void LiveTest::hiddenOverflowIsCutOff()
{
    show(
        u"<div id=\"box\"><div id=\"inside\"></div></div>"_s, {},
        u"#box { overflow: hidden; padding: 0; width: 100px; height: 100px; } #inside { width: 50px; height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    update();
    // Cutting off costs a drawing step of its own, so it is only done where it shows.
    QVERIFY(!m_screen->item(u"box"_s)->clip());

    show(
        u"<div id=\"box\"><div id=\"inside\"></div></div>"_s, {},
        u"#box { overflow: hidden; padding: 0; width: 100px; height: 100px; } #inside { width: 150px; height: 50px; }"_s);
    QVERIFY(m_screen != nullptr);
    update();
    QVERIFY(m_screen->item(u"box"_s)->clip());
}

void LiveTest::markedTextIsCopied()
{
    show(u"<div id=\"log\"><div id=\"a\"><span id=\"name\">Ben</span><span>: </span> <span>Hold <b>it</b>!</span></div>"
         "<div id=\"b\">What?</div></div><div id=\"other\"></div>"_s,
         {}, u"#log { user-select: text; } #other { height: 50px; }"_s);
    QCOMPARE(copied(), u"nothing"_s);
    const QImage before = m_window->grabWindow();
    mark(u"a"_s, u"b"_s);
    update();
    QVERIFY(m_window->grabWindow() != before);
    QCOMPARE(copied(), u"Ben: Hold it!\nWhat?"_s);

    // The same from the end to the start.
    const ElementItem *last = m_screen->item(u"b"_s);
    const QPoint end = last->mapToScene({last->width() - 1, last->height() / 2}).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, end);
    QTest::mouseMove(m_window.get(), {0, 5});
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, {0, 5});
    QCOMPARE(copied(), u"Ben: Hold it!\nWhat?"_s);

    mark(u"name"_s, u"name"_s);
    QCOMPARE(copied(), u"Ben"_s);

    click(u"other"_s);
    update();
    QCOMPARE(copied(), u"nothing"_s);
    QCOMPARE(m_window->grabWindow(), before);
}

void LiveTest::aWrappedLineIsCopiedWhole()
{
    show(u"<div id=\"a\"><span>one two three four</span> <span>five six seven eight nine</span></div>"
         "<div id=\"b\">one two three four five six seven</div>"_s,
         {}, u"screen { user-select: text; } #a, #b { width: 80px; }"_s);
    const QPoint end = m_screen->item(u"b"_s)->mapToScene({79, m_screen->item(u"b"_s)->height() - 3}).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, {0, 3});
    QTest::mouseMove(m_window.get(), end);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, end);
    QCOMPARE(copied(), u"one two three four five six seven eight nine\none two three four five six seven"_s);
}

void LiveTest::aDoubleClickMarksAWord()
{
    show(u"<div id=\"a\"><span>Hold </span><span id=\"word\">everything</span><span> now</span></div>"_s, {},
         u"#a { user-select: text; }"_s);
    const ElementItem *word = m_screen->item(u"word"_s);
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, word->mapToScene(word->boundingRect().center()).toPoint());
    QCOMPARE(copied(), u"everything"_s);
}

void LiveTest::onlySelectableTextIsMarked()
{
    show(u"<div id=\"a\">one</div><div id=\"log\"><div id=\"b\">two</div><div id=\"c\">three</div>"
         "<div id=\"d\">four</div></div><div id=\"e\">five</div>"_s,
         {}, u"#log { user-select: text; } #c { user-select: none; }"_s);
    mark(u"a"_s, u"d"_s);
    QCOMPARE(copied(), u"nothing"_s);
    mark(u"b"_s, u"e"_s);
    QCOMPARE(copied(), u"two\nfour"_s);
}

void LiveTest::linksInMarkedTextStillWork()
{
    show(u"<div id=\"log\"><span id=\"a\">See </span><a id=\"link\" on-click=\"open\"><b id=\"inside\">this</b></a>"
         "<span id=\"b\"> page</span></div>"_s,
         {}, u"#log { user-select: text; }"_s);
    const QSignalSpy actions(m_screen, &Screen::actionRequested);
    mark(u"a"_s, u"b"_s);
    QCOMPARE(copied(), u"See this page"_s);
    QVERIFY(actions.isEmpty());
    click(u"inside"_s);
    QCOMPARE(actions.count(), 1);
}

void LiveTest::aFieldKeepsTheKeyboardWhileTextIsMarked()
{
    Model model;
    model.texts.insert(u"written"_s, u"mine"_s);
    show(u"<div id=\"a\">theirs</div><input id=\"field\" bind=\"written\">"_s, model, u"#a { user-select: text; }"_s);
    click(u"field"_s);
    QTest::keySequence(m_window.get(), QKeySequence::SelectAll);
    QCOMPARE(copied(), u"mine"_s);
    mark(u"a"_s, u"a"_s);
    QCOMPARE(copied(), u"theirs"_s);
    QCOMPARE(m_screen->focusedId(), u"field"_s);
}

void LiveTest::markedTextStaysWhileLinesCome()
{
    Model model = withNames({u"one"_s, u"two"_s, u"three"_s});
    show(u"<div id=\"log\">"_s + playerList() + u"</div>"_s, model, u"#log { user-select: text; }"_s);
    mark(u"two"_s, u"three"_s);
    QCOMPARE(copied(), u"two\nthree"_s);

    m_screen->setModel(withNames({u"two"_s, u"three"_s, u"four"_s}));
    update();
    QCOMPARE(copied(), u"two\nthree"_s);

    m_screen->setModel(withNames({u"three"_s, u"four"_s}));
    update();
    QCOMPARE(copied(), u"nothing"_s);
}

void LiveTest::markingScrollsAtTheEdge()
{
    QStringList names;
    constexpr int count = 60;
    for (int i = 0; i < count; ++i) {
        names.append(u"line%1"_s.arg(i));
    }
    show(u"<div id=\"log\">"_s + playerList() + u"</div>"_s, withNames(names),
         u"#log { user-select: text; overflow: auto; height: 100px; }"_s);
    constexpr QPoint outside(200, 280);
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, {0, 5});
    QTest::mouseMove(m_window.get(), outside);
    const auto lastIsSeen = [this] {
        const ElementItem *last = m_screen->item(u"line59"_s);
        return last->mapToItem(m_screen->item(u"log"_s), QPointF()).y() < 100;
    };
    QTRY_VERIFY(lastIsSeen());
    QTRY_COMPARE(copied(), names.join(u'\n'));
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, outside);
}

void LiveTest::theMouseComesAndGoes()
{
    show(u"<repeat model=\"names\" as=\"n\"><div class=\"row\" preview=\"{n.name}\"><div class=\"inside\" "
         "on-click=\"x\"></div></div></repeat><div id=\"none\"></div>"_s,
         {.texts = {}, .lists = {{u"names"_s, {{{u"name"_s, u"a"_s}}, {{u"name"_s, u"b"_s}}}}}},
         u".row, #none { height: 50px; } .inside { width: 20px; height: 20px; }"_s);
    QStringList shown;
    const QSignalSpy actions(m_screen, &Screen::actionRequested);
    connect(m_screen, &Screen::pointedAt, this, [&shown](const Argument &preview) { shown.append(preview.shown()); });
    const auto moveTo = [this](const QPoint &place) {
        QTest::mouseMove(m_window.get(), place);
        m_screen->ensurePolished();
        QCoreApplication::processEvents();
    };
    moveTo({100, 30});
    QTRY_COMPARE(shown, QStringList(u"a"_s));
    // What is inside belongs to it.
    moveTo({10, 10});
    moveTo({100, 80});
    QTRY_COMPARE(shown, QStringList({u"a"_s, u"b"_s}));
    moveTo({100, 120});
    QTRY_COMPARE(shown, QStringList({u"a"_s, u"b"_s, QString()}));
    QVERIFY(actions.isEmpty());
}

void LiveTest::aDoubleClickIsNoSecondClick()
{
    show(
        u"<div id=\"both\" on-click=\"one\" on-double-click=\"two\">b</div><div id=\"single\" on-click=\"one\">s</div>"_s);
    QStringList actions;
    connect(m_screen, &Screen::actionRequested, this,
            [&actions](const Request &request) { actions.append(textOf(request)); });
    const auto placeOf = [this](const QString &id) { return m_screen->item(id)->mapToScene({5, 5}).toPoint(); };
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, placeOf(u"both"_s));
    QCOMPARE(actions, QStringList({u"one"_s, u"two"_s}));
    actions.clear();
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, placeOf(u"single"_s));
    QCOMPARE(actions, QStringList({u"one"_s, u"one"_s}));
}

void LiveTest::theRightButtonHasItsOwnAction()
{
    show(u"<div id=\"both\" on-click=\"one\" on-right-click=\"menu\"><div id=\"inside\" on-click=\"in\">b</div></div>"
         u"<div id=\"left\" on-click=\"one\">l</div>"_s);
    QStringList actions;
    connect(m_screen, &Screen::actionRequested, this,
            [&actions](const Request &request) { actions.append(textOf(request)); });
    const auto placeOf = [this](const QString &id) { return m_screen->item(id)->mapToScene({5, 5}).toPoint(); };
    // What is inside does not know the right button and leaves it to what is around it.
    QTest::mouseClick(m_window.get(), Qt::RightButton, {}, placeOf(u"inside"_s));
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, placeOf(u"inside"_s));
    QTest::mouseClick(m_window.get(), Qt::RightButton, {}, placeOf(u"left"_s));
    QCOMPARE(actions, QStringList({u"menu"_s, u"in"_s}));
}

void LiveTest::aClickIsHeard()
{
    show(u"<div id=\"a\" if=\"!gone\" on-click=\"go\" click-sound=\"blip\">a</div><button id=\"b\" on-click=\"x\" "
         u"disabled=\"yes\" "
         "click-sound=\"blip\">b</button>"_s);
    const QSignalSpy heard(m_screen, &Screen::soundWanted);
    connect(m_screen, &Screen::actionRequested, this,
            [this] { m_screen->setModel({.texts = {{u"gone"_s, u"1"_s}}, .lists = {}}); });
    click(u"b"_s);
    QCOMPARE(heard.size(), 0);
    click(u"a"_s);
    QCOMPARE(heard.size(), 1);
    QCOMPARE(heard.constFirst().constFirst().toString(), u"blip"_s);
}

void LiveTest::whatIsCommonStaysWithEveryModel()
{
    show(u"<div>{a}{b}{c}</div>"_s, {.texts = {{u"a"_s, u"1"_s}}, .lists = {}});
    const auto value = [this](const QString &name) { return m_screen->model().texts.value(name); };
    m_screen->setValue(u"b"_s, u"2"_s);
    m_screen->setCommonModel({.texts = {{u"c"_s, u"3"_s}}, .lists = {}});
    QCOMPARE(value(u"a"_s) + value(u"b"_s) + value(u"c"_s), u"123"_s);
    m_screen->setModel({.texts = {{u"a"_s, u"4"_s}}, .lists = {}});
    QCOMPARE(value(u"a"_s) + value(u"b"_s) + value(u"c"_s), u"43"_s);
    m_screen->setCommonModel({});
    QCOMPARE(value(u"a"_s) + value(u"b"_s) + value(u"c"_s), u"4"_s);
}

void LiveTest::theZoomChangesPixelsOnly()
{
    // The window is 400 wide and 300 high.
    show(u"<div id=\"fixed\"></div><div id=\"part\"></div><div id=\"em\"></div><div id=\"wide\"></div>"_s, {},
         u"#fixed { width: 40px; height: 10px; } #part { width: 50vw; height: 10px; }"
         "#em { font-size: 20px; width: 2em; height: 1rem; } #wide { width: 10px; height: 10px; }"
         "@media (width >= 300px) { #wide { width: 20px; } }"_s);
    const auto sizeOf = [this](const QString &id) {
        m_screen->ensurePolished();
        return m_screen->areaOf(id)->size();
    };
    QCOMPARE(sizeOf(u"wide"_s), QSizeF(20, 10));
    m_screen->setZoom(1.5);
    QCOMPARE(sizeOf(u"fixed"_s), QSizeF(60, 15));
    QCOMPARE(sizeOf(u"part"_s), QSizeF(200, 15));
    QCOMPARE(sizeOf(u"em"_s), QSizeF(60, 24));
    // The window is only 267 of those pixels wide.
    QCOMPARE(sizeOf(u"wide"_s), QSizeF(15, 15));
    m_screen->setZoom(1);
    QCOMPARE(sizeOf(u"fixed"_s), QSizeF(40, 10));
    QCOMPARE(sizeOf(u"em"_s), QSizeF(40, 16));
    QCOMPARE(sizeOf(u"wide"_s), QSizeF(20, 10));
}

void LiveTest::anEdgeIsPulled_data()
{
    QTest::addColumn<QString>("edge");
    QTest::addColumn<QPoint>("way");
    QTest::addColumn<QString>("value");
    // The window is 400 wide and 300 high, the element 100 and 60.
    QTest::newRow("right") << u"right"_s << QPoint(40, 50) << u"35.00vw"_s;
    QTest::newRow("left") << u"left"_s << QPoint(40, 50) << u"15.00vw"_s;
    QTest::newRow("top") << u"top"_s << QPoint(40, -30) << u"30.00vh"_s;
    QTest::newRow("bottom") << u"bottom"_s << QPoint(40, 30) << u"30.00vh"_s;
    QTest::newRow("too far") << u"left"_s << QPoint(190, 0) << u"0.00vw"_s;
}

void LiveTest::anEdgeIsPulled()
{
    QFETCH(const QString, edge);
    QFETCH(const QPoint, way);
    QFETCH(const QString, value);
    show(u"<div id=\"part\"><div id=\"grip\" resize=\"--size\" edge=\"%1\"></div></div>"_s.arg(edge), {},
         u"#part { position: relative; margin: 100px; width: var(--size, 100px); height: 60px; }"
         "#grip { position: absolute; left: 10px; top: 10px; width: 9px; height: 9px; }"_s);
    QHash<QString, QString> sizes;
    connect(m_screen, &Screen::variableEdited, this, [this, &sizes](const QString &name, const QString &size) {
        sizes.insert(name, size);
        m_screen->setVariables(sizes);
    });
    const QPoint grip = m_screen->item(u"grip"_s)->mapToScene({4, 4}).toPoint();
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, grip);
    QVERIFY(sizes.isEmpty());
    // In two steps, because the element moves along.
    QTest::mouseMove(m_window.get(), grip + (way / 2));
    update();
    QTest::mouseMove(m_window.get(), grip + way);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, grip + way);
    QCOMPARE(sizes.value(u"--size"_s), value);
    if (value.endsWith(u"vw")) {
        update();
        QCOMPARE(m_screen->item(u"part"_s)->width(), value.chopped(2).toDouble() * windowSize.width() / 100);
    }
    if (m_screen->item(u"part"_s)->width() == 0) {
        return;
    }

    sizes.clear();
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, m_screen->item(u"grip"_s)->mapToScene({4, 4}).toPoint());
    update();
    QVERIFY(sizes.contains(u"--size"_s) && sizes.value(u"--size"_s).isEmpty());
    QCOMPARE(m_screen->item(u"part"_s)->width(), 100);
}

void LiveTest::aLockedLayoutStays()
{
    show(u"<div id=\"part\"><div id=\"grip\" resize=\"--size\" edge=\"right\"></div></div>"
         "<div id=\"tab\" drag=\"tab\" on-click=\"open\"></div><div id=\"place\" drop=\"tab\"></div>"_s,
         {},
         u"#part { position: relative; width: 100px; height: 60px; }"
         "#grip { position: absolute; left: 10px; top: 10px; width: 9px; height: 9px; opacity: 0.5; }"
         "#grip:disabled { opacity: 0; } #tab, #place { width: 100px; height: 40px; }"_s);
    const QSignalSpy sizes(m_screen, &Screen::variableEdited);
    const QSignalSpy drags(m_screen, &Screen::dragged);
    const QSignalSpy clicks(m_screen, &Screen::actionRequested);
    const auto middleOf = [this](const QString &id) {
        const auto *item = m_screen->item(id);
        return item->mapToScene(item->boundingRect().center()).toPoint();
    };
    const auto pull = [this, &middleOf](const QString &id) {
        const QPoint start = middleOf(id);
        // Out of the element, or it would only be a click.
        const QPoint end = start + QPoint(120, 0);
        QTest::mousePress(m_window.get(), Qt::LeftButton, {}, start);
        QTest::mouseMove(m_window.get(), end);
        QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, end);
    };

    m_screen->setLayoutLocked(true);
    update();
    pull(u"grip"_s);
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, middleOf(u"grip"_s));
    pull(u"tab"_s);
    QCOMPARE(sizes.size(), 0);
    QCOMPARE(drags.size(), 0);
    QVERIFY(!m_screen->takes(u"tab"_s, middleOf(u"place"_s)));
    QVERIFY(!m_screen->item(u"grip"_s)->isEnabled());
    const auto clicksBefore = clicks.size();
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, middleOf(u"tab"_s));
    QCOMPARE(clicks.size(), clicksBefore + 1);

    m_screen->setLayoutLocked(false);
    update();
    QVERIFY(m_screen->takes(u"tab"_s, middleOf(u"place"_s)));
    pull(u"grip"_s);
    QVERIFY(!sizes.isEmpty());
    pull(u"tab"_s);
    QVERIFY(!drags.isEmpty());
}

void LiveTest::thePlayersStyleComesLast()
{
    show(u"<div id=\"a\"></div>"_s, {}, u":root { --w: 10px; } #a { width: var(--w); height: 9px; }"_s);
    const auto withStyle = [this](const QByteArray &css) {
        QFile file(m_folder->filePath(u"user.css"_s));
        if (file.open(QIODevice::WriteOnly)) {
            file.write(css);
        }
        file.close();
        m_theme = loadTheme(m_folder->path(), {.userStyle = file.fileName()});
        return m_theme.has_value() ? freshScreen({}) : nullptr;
    };
    auto screen = withStyle(":root { --w: 70px; } #a { height: 20px; }");
    QVERIFY(screen != nullptr);
    QCOMPARE(screen->item(u"a"_s)->size(), QSizeF(70, 20));
    QVERIFY(!(*m_theme)->userStyleError);

    // A mistake costs only what the player wrote.
    screen = withStyle("#a { height: 20px; } #a { widht: 3px; }");
    QVERIFY(screen != nullptr);
    QCOMPARE(screen->item(u"a"_s)->size(), QSizeF(10, 9));
    QVERIFY((*m_theme)->userStyleError.has_value());

    m_theme = loadTheme(m_folder->path(), {.userStyle = m_folder->filePath(u"nothing.css"_s)});
    QVERIFY(m_theme.has_value() && !(*m_theme)->userStyleError);
}

void LiveTest::theScrollbarFollowsTheMouse()
{
    show(u"<div id=\"list\"><div id=\"long\"></div></div>"_s, {},
         u"#list { overflow: auto; height: 100px; width: 100px; } #long { height: 1000px; }"_s);
    const auto scrolled = [this] {
        return m_screen->item(u"list"_s)->mapToScene({}).y() - m_screen->item(u"long"_s)->mapToScene({}).y();
    };
    const QPoint origin = m_screen->item(u"list"_s)->mapToScene({}).toPoint();
    // The thumb is 32 high, so it can go down by 68 while the content moves by 900.
    constexpr QPoint onThumb(96, 10);
    constexpr QPoint halfWay(96, 44);
    constexpr QPoint outside(300, 500);
    constexpr double farthest = 900;
    QTest::mousePress(m_window.get(), Qt::LeftButton, {}, origin + onThumb);
    QTest::mouseMove(m_window.get(), origin + halfWay);
    QTRY_COMPARE(scrolled(), farthest / 2);
    // It stays in the hand beside the track and below its end.
    QTest::mouseMove(m_window.get(), origin + outside);
    QTRY_COMPARE(scrolled(), farthest);
    QTest::mouseRelease(m_window.get(), Qt::LeftButton, {}, origin + outside);
    QTest::mouseMove(m_window.get(), origin + onThumb);
    QTest::qWait(200);
    QCOMPARE(scrolled(), farthest);

    // Next to the thumb, a click brings it there.
    constexpr QPoint middle(96, 50);
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, origin + middle);
    QTRY_COMPARE(scrolled(), farthest / 2);
}

namespace {

// A generated box of the element.
const QQuickItem *partOf(const QQuickItem &item, const QString &name)
{
    const QList<QQuickItem *> children = item.childItems();
    const auto part = std::ranges::find_if(
        children, [&name](const QQuickItem *child) { return child->objectName().endsWith(u"|"_s + name); });
    return part != children.end() ? *part : nullptr;
}

} // namespace

void LiveTest::theThemeStylesTheScrollbar()
{
    show(u"<div id=\"list\"><div id=\"long\"></div></div><div id=\"short\"></div>"_s, {},
         u"#list, #short { overflow: auto; height: 100px; width: 100px; } #long { height: 200px; }"
         "::scrollbar { width: 20px; top: 10px; bottom: 10px; background: #00f; }"
         "#list::scrollbar-thumb { width: 20px; opacity: 1; background: #0f0; border-radius: 0; }"
         "#list::scrollbar-thumb:hover { background: #f00; }"_s);
    const QQuickItem &list = *m_screen->item(u"list"_s);
    const QQuickItem *track = partOf(list, u"scrollbar"_s);
    const QQuickItem *thumb = partOf(list, u"scrollbar-thumb"_s);
    QVERIFY(track != nullptr && thumb != nullptr);
    QCOMPARE(QRectF(track->position(), track->size()), QRectF(80, 10, 20, 80));
    // Half of the content is shown, so it is half as long as the track.
    QCOMPARE(QRectF(thumb->position(), thumb->size()), QRectF(80, 10, 20, 40));
    // Nothing to scroll, nothing to see.
    QVERIFY(!partOf(*m_screen->item(u"short"_s), u"scrollbar"_s)->isVisible());
    QVERIFY(!partOf(*m_screen->item(u"short"_s), u"scrollbar-thumb"_s)->isVisible());

    const QPoint onThumb = thumb->mapToScene({10, 20}).toPoint();
    const QPoint onTrack = track->mapToScene({10, 70}).toPoint();
    QCOMPARE(m_window->grabWindow().pixelColor(onThumb), QColor(0, 255, 0));
    QCOMPARE(m_window->grabWindow().pixelColor(onTrack), QColor(0, 0, 255));
    QTest::mouseMove(m_window.get(), onThumb);
    QTRY_COMPARE(m_window->grabWindow().pixelColor(onThumb), QColor(255, 0, 0));
    QTest::mouseMove(m_window.get(), onTrack);
    QTRY_COMPARE(m_window->grabWindow().pixelColor(onThumb), QColor(0, 255, 0));

    m_screen->scrollBy(100);
    QTRY_COMPARE(thumb->y(), 50.0);
    QCOMPARE(track->y(), 10.0);
}

void LiveTest::aThemeHidesTheScrollbar()
{
    show(u"<div id=\"list\"><div id=\"long\"></div></div>"_s, {},
         u"#list { overflow: auto; height: 100px; width: 100px; } #long { height: 200px; }"
         "#list::scrollbar { display: none; }"_s);
    QVERIFY(!partOf(*m_screen->item(u"list"_s), u"scrollbar"_s)->isVisible());
    QVERIFY(!partOf(*m_screen->item(u"list"_s), u"scrollbar-thumb"_s)->isVisible());
    m_screen->scrollBy(100);
    QTRY_COMPARE(m_screen->item(u"long"_s)->mapToScene({}).y(), m_screen->item(u"list"_s)->mapToScene({}).y() - 100);
    QVERIFY(!partOf(*m_screen->item(u"list"_s), u"scrollbar-thumb"_s)->isVisible());
}

// Without a graphics card nothing else limits them, and this one would have 40 gigabytes.
void LiveTest::picturesOfElementsHaveALimit()
{
    const auto sizeWith = [this](const QString &shadow) {
        show(u"<div id=\"a\"><div></div></div>"_s, {},
             u"#a { width: 100px; height: 50px; opacity: 0.5; box-shadow: %1; }"_s.arg(shadow));
        const QList<QQuickItem *> items = m_window->contentItem()->findChildren<QQuickItem *>();
        const auto capture = std::ranges::find_if(
            items, [](const QQuickItem *item) { return item->inherits("QQuickShaderEffectSource"); });
        return capture != items.end() ? (*capture)->property("textureSize").toSize() : QSize(-1, -1);
    };

    // Its own size.
    QCOMPARE(sizeWith(u"5px 0 #0f0"_s), QSize(0, 0));
    const QSize limited = sizeWith(u"50000px 0 #0f0"_s);
    QVERIFY(!limited.isEmpty());
    constexpr int most = 1 << 24;
    QCOMPARE_LE(limited.width() * limited.height(), most * 1.01);
}

void LiveTest::picturesOfTheProgramAreAskedForInView()
{
    QStringList names;
    for (int i = 0; i < 100; ++i) {
        names.append(u"n%1"_s.arg(i));
    }
    show(
        u"<div id=\"list\"><repeat model=\"players\" as=\"p\"><img id=\"{p.name}\" asset=\"{p.name}\"></repeat></div>"_s,
        {}, u"#list { overflow: auto; height: 300px; } img { display: block; height: 30px; }"_s);
    const QSignalSpy wanted(m_screen, &Screen::assetWanted);

    m_screen->setModel(withNames(names));
    update();
    const qsizetype atFirst = wanted.size();
    QVERIFY(atFirst >= 10);
    QVERIFY(atFirst < 60);
    QCOMPARE(wanted.constFirst().constFirst().toString(), u"n0"_s);

    const auto isWanted = [this, &wanted](const QString &name) {
        // Without a screen no frame comes by itself.
        Q_EMIT m_window->afterAnimating();
        m_screen->ensurePolished();
        return std::ranges::any_of(wanted, [&name](const auto &call) { return call.constFirst().toString() == name; });
    };
    QVERIFY(!isWanted(u"n99"_s));
    m_screen->scrollBy(100'000);
    QTRY_VERIFY(isWanted(u"n99"_s));
    // Each only once, however often it comes into view.
    m_screen->scrollBy(-100'000);
    QTest::qWait(500);
    QSet<QString> asked;
    for (const auto &call : wanted) {
        asked.insert(call.constFirst().toString());
    }
    QCOMPARE(asked.size(), wanted.size());
}

namespace {

const QString lazyList = u"<div id=\"list\"><repeat model=\"players\" as=\"p\"><div class=\"entry\" lazy=\"yes\" "
                         "id=\"{p.name}\"><div class=\"inside\" id=\"in-{p.name}\"></div>"
                         "<input id=\"field-{p.name}\" bind=\"field-{p.name}\"></div></repeat></div>"_s;
const QString lazyStyle = u"#list { overflow: auto; height: 300px; } .entry { height: 30px; } "
                          ".inside { width: 20px; height: 10px; } .inside:first-child { width: 40px; } "
                          "input { height: 10px; border: none; padding: 0; } .entry:empty { opacity: 0.5; }"_s;

QStringList manyNames()
{
    constexpr int count = 200;
    QStringList names;
    for (int i = 0; i < count; ++i) {
        names.append(u"n%1"_s.arg(i));
    }
    return names;
}

} // namespace

void LiveTest::aListStaysWhenWhatIsBeforeItGoes()
{
    const QList<Model::Entry> names{{{u"id"_s, u"one"_s}}, {{u"id"_s, u"two"_s}}};
    show(u"<div if=\"note\">Note</div><repeat model=\"names\" as=\"n\"><div id=\"{n.id}\">x</div></repeat>"_s,
         {.texts = {{u"note"_s, u"yes"_s}}, .lists = {{u"names"_s, names}}}, {});
    const auto *one = m_screen->item(u"one"_s);
    const auto *two = m_screen->item(u"two"_s);
    m_screen->setModel({.texts = {}, .lists = {{u"names"_s, names}}});
    update();
    QCOMPARE(m_screen->item(u"one"_s), one);
    QCOMPARE(m_screen->item(u"two"_s), two);
    QCOMPARE(one->y(), 0);
}

void LiveTest::whatComesIsHeard()
{
    show(u"<div id=\"a\" if=\"verdict\" key=\"{verdict}\" sound=\"gavel\"></div>"
         "<repeat model=\"notes\" as=\"n\"><div if=\"n.sound == 'there'\" sound=\"there\">x</div>"
         "<div if=\"n.sound == 'new'\" sound=\"new\">x</div></repeat>"_s,
         {.texts = {}, .lists = {{u"notes"_s, {{{u"sound"_s, u"there"_s}}}}}}, u"#a { height: 9px; }"_s);
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    const auto change = [this, &heard](const QString &verdict, const QStringList &notes) {
        Model model;
        model.texts.insert(u"verdict"_s, verdict);
        for (const QString &sound : notes) {
            model.lists.append(u"notes"_s, {{u"sound"_s, sound}});
        }
        heard.clear();
        m_screen->setModel(model);
        update();
        QStringList names;
        for (const QList<QVariant> &sound : std::as_const(heard)) {
            names.append(sound.constFirst().toString());
        }
        return names;
    };
    QCOMPARE(change(u"1"_s, {u"there"_s}), QStringList{u"gavel"_s});
    const auto *first = m_screen->item(u"a"_s);
    QCOMPARE(change(u"1"_s, {u"there"_s, u"new"_s, QString()}), QStringList{u"new"_s});
    QCOMPARE(m_screen->item(u"a"_s), first);
    // Another key is another element.
    QCOMPARE(change(u"2"_s, {u"there"_s}), QStringList{u"gavel"_s});
    QCOMPARE(change({}, {}), QStringList());
    QCOMPARE(change(u"2"_s, {}), QStringList{u"gavel"_s});
}

void LiveTest::aLongListOpensWithoutWhatIsFar()
{
    show(lazyList, withNames(manyNames()), lazyStyle);
    QVERIFY(m_screen->item(u"in-n0"_s) != nullptr);
    QVERIFY(m_screen->item(u"n199"_s) == nullptr);
    QCOMPARE(m_screen->areaOf(u"n199"_s).value_or(QRectF()), QRectF(0, 199 * 30.0, windowSize.width(), 30));
}

void LiveTest::lazyElementsAreFilledCloseToTheView()
{
    show(lazyList, {}, lazyStyle);
    m_screen->setModel(withNames(manyNames()));
    update();
    QVERIFY(m_screen->item(u"in-n0"_s) != nullptr);
    QVERIFY(m_screen->item(u"in-n9"_s) != nullptr);
    QCOMPARE(m_screen->item(u"in-n0"_s)->size(), QSizeF(40, 10));
    QVERIFY(m_screen->item(u"in-n199"_s) == nullptr);
    // Every entry has its place, filled or not, and none counts as empty.
    QVERIFY(m_screen->item(u"n199"_s) == nullptr);
    const auto last = m_screen->areaOf(u"n199"_s);
    QVERIFY(last.has_value());
    QCOMPARE(last.value_or(QRectF()).top(), 199 * 30.0);
    QCOMPARE(last.value_or(QRectF()).height(), 30.0);
    QCOMPARE(m_screen->item(u"n0"_s)->opacity(), 1.0);

    m_screen->scrollBy(100'000);
    QTRY_VERIFY(m_screen->item(u"in-n199"_s) != nullptr);
    QCOMPARE(m_screen->item(u"in-n199"_s)->size(), QSizeF(40, 10));
    QTRY_VERIFY(m_screen->item(u"in-n0"_s) == nullptr);

    m_screen->scrollBy(-100'000);
    QTRY_VERIFY(m_screen->item(u"in-n0"_s) != nullptr);
}

void LiveTest::lazyElementsFollowTheirValues()
{
    show(lazyList, {}, lazyStyle);
    QStringList names = manyNames();
    m_screen->setModel(withNames(names));
    update();
    // The filled and the unfilled ones both change.
    names.removeFirst();
    names[0] = u"first"_s;
    names.last() = u"last"_s;
    m_screen->setModel(withNames(names));
    update();
    QVERIFY(m_screen->item(u"in-first"_s) != nullptr);
    QVERIFY(m_screen->item(u"in-n0"_s) == nullptr);
    m_screen->scrollBy(100'000);
    QTRY_VERIFY(m_screen->item(u"in-last"_s) != nullptr);
}

void LiveTest::farLazyElementsFollowTheirStyle()
{
    show(lazyList, {},
         lazyStyle + u" .entry:last-child { height: 50px; } @media (max-width: 300px) { .entry { height: 40px; } }"_s);
    QStringList names = manyNames();
    m_screen->setModel(withNames(names));
    update();
    QCOMPARE(m_screen->areaOf(u"n199"_s).value_or(QRectF()).height(), 50.0);
    names.append(u"new"_s);
    m_screen->setModel(withNames(names));
    update();
    QCOMPARE(m_screen->areaOf(u"n199"_s).value_or(QRectF()).height(), 30.0);
    QCOMPARE(m_screen->areaOf(u"new"_s).value_or(QRectF()).height(), 50.0);
    m_screen->setWidth(200);
    update();
    QCOMPARE(m_screen->areaOf(u"n198"_s).value_or(QRectF()).height(), 40.0);
    QCOMPARE(m_screen->areaOf(u"n198"_s).value_or(QRectF()).top(), 198 * 40.0);
}

void LiveTest::aFarLazyElementCanBeRevealed()
{
    show(lazyList, {}, lazyStyle);
    m_screen->setModel(withNames(manyNames()));
    update();
    QVERIFY(m_screen->item(u"n150"_s) == nullptr);
    m_screen->reveal(u"n150"_s);
    const auto isInView = [this] {
        const auto *item = m_screen->item(u"n150"_s);
        const double top = item != nullptr ? item->mapToItem(m_screen, QPointF()).y() : -1;
        return top >= 0 && top <= 270;
    };
    QTRY_VERIFY(isInView());
    QTRY_VERIFY(m_screen->item(u"in-n150"_s) != nullptr);
}

void LiveTest::lazyElementsKeepTheirOrder()
{
    show(lazyList, {}, lazyStyle);
    m_screen->setModel(withNames(manyNames()));
    update();
    m_screen->scrollBy(3000);
    QTRY_VERIFY(m_screen->item(u"n100"_s) != nullptr);
    QTest::qWait(300);
    m_screen->scrollBy(-600);
    QTest::qWait(600);
    // Tab goes through them in the order of the items.
    QList<int> order;
    const auto items = m_screen->item(u"n90"_s)->parentItem()->childItems();
    for (const auto *item : items) {
        if (item->objectName().contains(u"entry")) {
            order.append(qRound(item->y()));
        }
    }
    QVERIFY(order.size() > 10);
    QVERIFY(std::ranges::is_sorted(order));
}

void LiveTest::aLazyElementKeepsItsFocusedField()
{
    show(lazyList, {}, lazyStyle);
    m_screen->setModel(withNames(manyNames()));
    update();
    m_window->requestActivate();
    click(u"field-n0"_s);
    m_screen->scrollBy(100'000);
    QTRY_VERIFY(m_screen->item(u"in-n199"_s) != nullptr);
    QTRY_VERIFY(m_screen->item(u"in-n1"_s) == nullptr);
    QVERIFY(m_screen->item(u"field-n0"_s) != nullptr);
}

void LiveTest::lazyElementsWithoutAHeightWork()
{
    show(lazyList, {},
         u"#list { overflow: auto; height: 300px; } .inside { height: 30px; } input { display: none; }"_s);
    m_screen->setModel(withNames({u"a"_s, u"b"_s, u"c"_s}));
    update();
    QTRY_COMPARE(m_screen->item(u"c"_s)->y(), 60.0);
    QCOMPARE(m_screen->item(u"c"_s)->height(), 30.0);
}

void LiveTest::aPictureOfTheProgramTakesThePlaceOfItsPlaceholder()
{
    show(u"<div><img id=\"icon\" asset=\"{name}\"><div id=\"text\"></div></div>"_s,
         {.texts = {{u"name"_s, u"red"_s}}, .lists = {}},
         u"img { width: 20px; height: 20px; position: absolute; left: 0; top: 0; } #text { width: 5px; } "
         "img:placeholder-shown + #text { width: 50px; }"_s);
    QCOMPARE(m_screen->item(u"text"_s)->width(), 50.0);

    QImage picture(4, 4, QImage::Format_ARGB32_Premultiplied);
    picture.fill(QColor(255, 0, 0));
    m_screen->setAsset(u"red"_s, picture);
    // Nobody asked for it.
    m_screen->setAsset(u"other"_s, picture);
    update();
    QCOMPARE(m_screen->item(u"text"_s)->width(), 5.0);
    QCOMPARE(m_window->grabWindow().pixelColor(5, 5), QColor(255, 0, 0));

    const QSignalSpy wanted(m_screen, &Screen::assetWanted);
    m_screen->setValue(u"name"_s, u"other"_s);
    update();
    QCOMPARE(m_screen->item(u"text"_s)->width(), 50.0);
    QCOMPARE(wanted.size(), 1);
    // It was gone from the page, so it is asked for again.
    m_screen->setValue(u"name"_s, u"red"_s);
    update();
    QCOMPARE(wanted.size(), 2);
}

void LiveTest::aClassComesFromTheModel()
{
    show(u"<div id=\"a\" class=\"folder {color}\"></div>"_s, {.texts = {{u"color"_s, u"red"_s}}, .lists = {}},
         u"div { width: 1px; } .folder.red { width: 20px; } .folder.big.blue { width: 30px; }"_s);
    QCOMPARE(m_screen->item(u"a"_s)->width(), 20.0);

    m_screen->setValue(u"color"_s, u"big blue"_s);
    update();
    QCOMPARE(m_screen->item(u"a"_s)->width(), 30.0);

    m_screen->setValue(u"color"_s, QString());
    update();
    QCOMPARE(m_screen->item(u"a"_s)->width(), 1.0);
}

void LiveTest::keysArriveAfterTheFocusedElementWent()
{
    show(
        u"<button id=\"a\" on-click=\"x\" if=\"!gone\"></button><button id=\"b\" on-click=\"x\" class.hidden=\"{hidden}\"></button>"_s,
        {}, u"button { width: 20px; height: 10px; } .hidden { display: none; }"_s);
    QSignalSpy pressed(m_screen, &Screen::keyPressed);

    const auto clickOn = [this](const QString &id) {
        const ElementItem *item = m_screen->item(id);
        QTest::mouseClick(m_window.get(), Qt::LeftButton, {},
                          item->mapToScene(item->boundingRect().center()).toPoint());
        update();
    };
    clickOn(u"a"_s);
    QCOMPARE(m_screen->focusedId(), u"a"_s);
    m_screen->setValue(u"gone"_s, u"yes"_s);
    update();
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QCOMPARE(pressed.size(), 1);

    clickOn(u"b"_s);
    QCOMPARE(m_screen->focusedId(), u"b"_s);
    m_screen->setValue(u"hidden"_s, u"yes"_s);
    update();
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QCOMPARE(pressed.size(), 2);
}

void LiveTest::manyElementsGoAtOnce()
{
#ifdef NDEBUG
    constexpr int count = 4000;
#else
    constexpr int count = 1000;
#endif
    constexpr std::chrono::seconds limit{1};
    Model model{.texts = {}, .lists = {{u"cards"_s, {}}}};
    for (int i = 0; i < count; ++i) {
        model.lists.append(u"cards"_s, {{u"id"_s, QString::number(i)}});
    }
    show(u"<repeat model=\"cards\" as=\"c\"><div id=\"c{c.id}\"><div></div></div></repeat><div id=\"last\"></div>"_s,
         model, u"div { height: 1px; }"_s);
    QCOMPARE(m_screen->item(u"last"_s)->y(), count);

    // Every second one stays.
    Model fewer{.texts = {}, .lists = {{u"cards"_s, {}}}};
    for (int i = 0; i < count; i += 2) {
        fewer.lists.append(u"cards"_s, {{u"id"_s, QString::number(i)}});
    }
    QElapsedTimer timer;
    timer.start();
    m_screen->setModel(fewer);
    update();
    QVERIFY(timer.durationElapsed() < limit);
    QCOMPARE(m_screen->item(u"last"_s)->y(), count / 2);
    QVERIFY(m_screen->item(u"c1"_s) == nullptr);
}

void LiveTest::aLongTextIsCutToItsLines()
{
    show(u"<div id=\"a\">{text}</div>"_s, {.texts = {{u"text"_s, u"one two three four five six seven"_s}}, .lists = {}},
         u"#a { width: 90px; line-height: 20px; line-clamp: 2; }"_s);
    const ElementItem *item = m_screen->item(u"a"_s);
    QCOMPARE(item->height(), 40.0);

    m_screen->setValue(u"text"_s, u"one"_s);
    update();
    QCOMPARE(item->height(), 20.0);

    m_screen->setValue(u"text"_s, u"one two three four five six seven"_s);
    update();
    QCOMPARE(item->height(), 40.0);
}

void LiveTest::anItemOfTheProgramLiesInItsElement()
{
    show(u"<div id=\"stage\"><div id=\"scene\" if=\"!closed\"></div><div id=\"chat\"></div></div>"_s, {},
         u"#stage { width: 100px; height: 80px; } #scene { width: 100px; height: 80px; padding: 5px; }"
         "#chat { position: absolute; left: 0; top: 40px; width: 100px; height: 40px; background-color: #00ff00; }"_s);
    RedItem scene;
    m_screen->embed(u"scene"_s, scene);
    update();
    QCOMPARE(scene.parentItem(), m_screen->item(u"scene"_s));
    QCOMPARE(QRectF(scene.position(), scene.size()), QRectF(5, 5, 90, 70));
    const auto colorAt = [this, &scene](QPointF place) {
        const QImage picture = m_window->grabWindow();
        return picture.pixelColor((scene.mapToScene(place) * picture.devicePixelRatio()).toPoint());
    };
    QCOMPARE(colorAt({20, 10}), QColor(Qt::red));
    // What stands after it lies over it.
    QCOMPARE(colorAt({20, 50}), QColor(0, 255, 0));

    m_screen->setValue(u"closed"_s, u"true"_s);
    update();
    QVERIFY(scene.parentItem() == nullptr);
    m_screen->setValue(u"closed"_s, {});
    update();
    QCOMPARE(scene.parentItem(), m_screen->item(u"scene"_s));
}

void LiveTest::aButtonInsideAppearsUnderTheMouse_data()
{
    QTest::addColumn<QString>("rule");
    QTest::newRow("nothing else reacts") << QString();
    QTest::newRow("the button reacts") << u"#tool:hover { color: red; }"_s;
    QTest::newRow("another element reacts") << u".other:not(:hover) { color: red; }"_s;
    QTest::newRow("every element reacts") << u"div:hover { color: red; }"_s;
}

void LiveTest::aButtonInsideAppearsUnderTheMouse()
{
    QFETCH(const QString, rule);
    show(u"<div id=\"row\"><div id=\"name\">Name</div><div id=\"tool\" on-click=\"tool\"></div></div>"
         "<div class=\"other\"></div>"_s,
         {},
         u"#row { display: flex; width: 200px; height: 30px; } #name { flex: 1; } "
         "#tool { display: none; width: 30px; height: 30px; } #row:hover #tool { display: block; } "_s
             + rule);
    const QSignalSpy actions(m_screen, &Screen::actionRequested);
    const ElementItem *row = m_screen->item(u"row"_s);
    QTest::mouseMove(m_window.get(), row->mapToScene({20, 10}).toPoint());
    update();
    const ElementItem *tool = m_screen->item(u"tool"_s);
    QVERIFY(tool->isVisible());
    const QPoint place = tool->mapToScene(tool->boundingRect().center()).toPoint();
    QTest::mouseMove(m_window.get(), place);
    update();
    QVERIFY(tool->isVisible());
    QTest::mouseClick(m_window.get(), Qt::LeftButton, {}, place);
    QCOMPARE(actions.size(), 1);

    QTest::mouseMove(m_window.get(), {300, 300});
    update();
    QVERIFY(!tool->isVisible());
}

void LiveTest::aSecondListScrollsUnderTheMouse()
{
    show(u"<div id=\"page\" class=\"list\"><div id=\"first\"></div></div>"
         "<div id=\"side\" class=\"list\"><div id=\"second\"></div></div>"_s,
         {}, u".list { overflow: auto; height: 100px; } .list > div { height: 1000px; }"_s);
    const auto topOf = [this](const QString &id) { return m_screen->item(id)->mapToItem(m_screen, QPointF()).y(); };
    const double side = topOf(u"second"_s);

    QTest::wheelEvent(m_window.get(), QPointF(50, 150), QPoint(0, -120));
    QTRY_VERIFY(topOf(u"second"_s) < side);
    QCOMPARE(topOf(u"first"_s), 0.0);

    QTest::wheelEvent(m_window.get(), QPointF(50, 50), QPoint(0, -120));
    QTRY_VERIFY(topOf(u"first"_s) < 0);
}

void LiveTest::aLogStaysAtItsEnd()
{
    QStringList names;
    const auto add = [&names](int count) {
        for (int i = 0; i < count; ++i) {
            names.append(QString::number(names.size()));
        }
    };
    add(10);
    show(u"<div id=\"page\" class=\"list\"></div><div id=\"side\" class=\"list\" stays-at-end=\"yes\">"
         "<repeat model=\"players\" as=\"p\"><div id=\"line-{p.name}\"></div></repeat></div>"_s,
         withNames(names), u".list { overflow: auto; height: 100px; } .list > div { height: 40px; }"_s);
    const auto endOf = [this](int line) {
        const auto *item = m_screen->item(u"line-%1"_s.arg(line));
        return item->mapToItem(m_screen, QPointF(0, item->height())).y();
    };
    QCOMPARE(endOf(9), 200.0);
    add(5);
    m_screen->setModel(withNames(names));
    update();
    QCOMPARE(endOf(14), 200.0);

    // Whoever reads further up is left alone.
    QTest::wheelEvent(m_window.get(), QPointF(50, 150), QPoint(0, 120));
    QTRY_COMPARE(endOf(14), 300.0);
    add(1);
    m_screen->setModel(withNames(names));
    update();
    QCOMPARE(endOf(14), 300.0);

    QTest::wheelEvent(m_window.get(), QPointF(50, 150), QPoint(0, -240));
    QTRY_COMPARE(endOf(15), 200.0);
    add(1);
    m_screen->setModel(withNames(names));
    update();
    QCOMPARE(endOf(16), 200.0);
}

void LiveTest::hasFollowsWhatIsInside()
{
    Model model;
    const auto entry = [](const QString &name, const QString &kind) {
        Model::Entry values;
        values.insert(u"name"_s, name);
        values.insert(u"kind"_s, kind);
        return values;
    };
    model.lists.insert(u"items"_s, {entry(u"a"_s, u"plain"_s), entry(u"b"_s, u"plain"_s)});
    show(u"<div id=\"list\"><repeat model=\"items\" as=\"i\"><div class=\"{i.kind}\">{i.name}</div></repeat></div>"
         "<div id=\"after\">x</div><div id=\"other\">y</div>"_s,
         model,
         u"#list { width: 100px; } #list:has(.marked) { width: 200px; } #list:has(.marked) + #after { width: 50px; }"
         "#list:not(:has(div)) { width: 10px; } #list:has(.marked)::after { content: \"z\"; display: block; }"_s);
    const auto widthOf = [this](const QString &id) { return m_screen->item(id)->width(); };
    QCOMPARE(widthOf(u"list"_s), 100.0);
    const double height = m_screen->item(u"list"_s)->height();

    edit(model, u"items"_s, [&entry](QList<Model::Entry> &list) { list[1] = entry(u"b"_s, u"marked"_s); });
    m_screen->setModel(model);
    update();
    QCOMPARE(widthOf(u"list"_s), 200.0);
    QCOMPARE(widthOf(u"after"_s), 50.0);
    QVERIFY(m_screen->item(u"list"_s)->height() > height);

    edit(model, u"items"_s, [](QList<Model::Entry> &list) { list.removeLast(); });
    m_screen->setModel(model);
    update();
    QCOMPARE(widthOf(u"list"_s), 100.0);
    QVERIFY(widthOf(u"after"_s) > 50);

    edit(model, u"items"_s, [](QList<Model::Entry> &list) { list.clear(); });
    m_screen->setModel(model);
    update();
    QCOMPARE(widthOf(u"list"_s), 10.0);
}

void LiveTest::hasFollowsStatesInside()
{
    show(
        u"<div id=\"form\"><div><input id=\"box\" type=\"checkbox\" bind=\"on\"></div><div id=\"hint\">x</div></div>"_s,
        {}, u"#hint { width: 20px; } #form:has(:checked) #hint { width: 70px; }"_s);
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 20.0);
    m_screen->setValue(u"on"_s, u"true"_s);
    update();
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 70.0);
    m_screen->setValue(u"on"_s, {});
    update();
    QCOMPARE(m_screen->item(u"hint"_s)->width(), 20.0);
}

void LiveTest::containerRulesFollowTheSize()
{
    show(u"<div id=\"side\"><div id=\"inner\"><div id=\"leaf\">x</div></div></div>"_s, {},
         u"#side { container: side / inline-size; width: 50vw; }"
         "#inner { width: 40px; transition: width 10s; container-type: inline-size; }"
         "@container side (min-width: 150px) { #inner { width: 120px; } }"
         "#leaf { height: 10px; } @container (min-width: 100px) { #leaf { height: 30px; } }"_s);
    // At once, although the width has a transition.
    QCOMPARE(m_screen->item(u"inner"_s)->width(), 120.0);
    QCOMPARE(m_screen->item(u"leaf"_s)->height(), 30.0);
}

QTEST_MAIN(LiveTest)
#include "tst_live.moc"
