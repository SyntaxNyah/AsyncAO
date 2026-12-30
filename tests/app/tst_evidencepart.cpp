// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

#include <QDir>
#include <QFile>

using namespace Qt::StringLiterals;
using ao::app::CourtroomPage;
using ao::app::stubs::CourtroomTest;
using ao::app::stubs::windowSize;
using ao::ui::Screen;

namespace {

const QString features = u"cccc_ic_support#deskmod#flipping"_s;
const QString knifeAndNote = u"LE#Knife&Sharp.&knife.png#Note&Read me&note.png#%"_s;

} // namespace

class EvidencePartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void init();
    void cleanup() { leave(); }

    void evidenceIsReadAndPresented();
    void theMouseShowsWhatItIsOver();
    void aDoubleClickOpensAPiece();
    void changesAreNotLostByAccident();
    void aPictureIsPicked();
    void theThemeGetsNothingTyped();
    void aServerCanListItsPicturesInAFile();
    void aTypedPictureIsLookedForAfterAPause();
    void presentingEndsWithTheMessage();
    void newEvidenceIsAdded();
    void evidenceIsEditedAndDeleted();
    void whatIsPresentedIsShownAndLogged();
    void theSameEvidenceComesWithoutASound();
    void evidenceThatIsNotThere();
    void theChosenOneIsFollowed_data();
    void theChosenOneIsFollowed();
    void anotherVersionIsTold();
    void whatIsWrittenSurvivesADeletion();
    void whoWatchesCannotPresent();
    void ownEvidenceIsOnlyThePlayers();
    void evidenceIsCopiedBothWays();
    void ownEvidenceIsSavedUnderAName();
    void anEmptyThemeWorks();
    void hostileEvidenceDoesNoHarm();

private:
    void use(const QString &evidence);
    void act(const QString &action);
    // The last packet that begins like this.
    [[nodiscard]] QString lastSent(const QString &start) const;
    void present(int number, const QString &position = u"wit"_s);
    [[nodiscard]] QStringList log() const;
};

void EvidencePartTest::init()
{
    enter(features);
    m_web->serve(u"/base/evidence/knife.png"_s, ao::app::stubs::picture(Qt::red));
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    use(knifeAndNote);
    m_places->put(u"evidence"_s, ao::app::PanelPlaces::Place::Tab);
    m_places->choose(u"evidence"_s);
    m_screen->ensurePolished();
}

void EvidencePartTest::use(const QString &evidence)
{
    QSignalSpy changed(m_room.get(), &ao::app::Room::evidenceChanged);
    send(evidence);
    QTRY_COMPARE(changed.size(), 1);
    m_screen->ensurePolished();
}

void EvidencePartTest::act(const QString &action)
{
    Q_EMIT m_screen->actionRequested(written(action));
    m_screen->ensurePolished();
}

QString EvidencePartTest::lastSent(const QString &start) const
{
    for (qsizetype i = m_received->size() - 1; i >= 0; --i) {
        if (const QString frame = m_received->at(i).constFirst().toString(); frame.startsWith(start)) {
            return frame;
        }
    }
    return {};
}

void EvidencePartTest::present(int number, const QString &position)
{
    send(u"MS#1#-#Maya#happy#Look#%1#1#0#1#0#0#%2#0#0#0#Maya#-1#0#0#%"_s.arg(position).arg(number));
}

QStringList EvidencePartTest::log() const
{
    QStringList lines;
    for (const ao::ui::Model::Entry &line : m_page->model().lists.value(u"log"_s)) {
        const bool isEvidence = !line.value(u"evidence"_s).isEmpty();
        lines.append(line.value(u"name"_s) + (isEvidence ? u" evidence: "_s : u": "_s) + line.value(u"text"_s));
    }
    return lines;
}

void EvidencePartTest::evidenceIsReadAndPresented()
{
    QVERIFY(m_screen->item(u"evidence-1"_s) != nullptr);
    click(u"evidence-0"_s);
    QCOMPARE(text(u"evidence.name"_s), u"Knife"_s);
    QCOMPARE(text(u"evidence.description"_s), u"Sharp."_s);
    QVERIFY(text(u"evidence.picture"_s).endsWith(u"/base/evidence/knife.png"));
    m_screen->ensurePolished();
    QTRY_VERIFY(!m_web->asked().filter(u"/base/evidence/knife.png"_s).isEmpty());

    click(u"evidence-present"_s);
    QVERIFY(!text(u"evidence.presented"_s).isEmpty());
    act(u"say"_s);
    QTRY_COMPARE(lastSaid().value(11), u"1"_s);
    // Again takes it back.
    click(u"evidence-present"_s);
    QVERIFY(text(u"evidence.presented"_s).isEmpty());
    QTest::qWait(350);
    act(u"say"_s);
    QTRY_COMPARE(lastSaid().value(11), u"0"_s);
}

void EvidencePartTest::theMouseShowsWhatItIsOver()
{
    const auto moveTo = [this](const QString &id) {
        m_screen->ensurePolished();
        const auto *item = m_screen->item(id);
        QTest::mouseMove(m_window.get(), item->mapToScene(item->boundingRect().center()).toPoint());
        m_screen->ensurePolished();
    };
    act(u"evidence.choose(0)"_s);
    moveTo(u"evidence-1"_s);
    QTRY_COMPARE(text(u"evidence.name"_s), u"Note"_s);
    QCOMPARE(m_courtroom->evidence().chosen(), 0);
    moveTo(u"say"_s);
    QTRY_COMPARE(text(u"evidence.name"_s), u"Knife"_s);
}

void EvidencePartTest::aDoubleClickOpensAPiece()
{
    const auto *item = m_screen->item(u"evidence-1"_s);
    const QPoint place = item->mapToScene(item->boundingRect().center()).toPoint();
    QTest::mouseDClick(m_window.get(), Qt::LeftButton, {}, place);
    m_screen->ensurePolished();
    QCOMPARE(text(u"evidence.draft.name"_s), u"Note"_s);
    // There is nothing to save yet.
    QVERIFY(m_screen->item(u"evidence-save"_s) == nullptr);
    click(u"evidence-close"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"evidence-1"_s) != nullptr);
    QCOMPARE(text(u"evidence.name"_s), u"Note"_s);
}

void EvidencePartTest::changesAreNotLostByAccident()
{
    const auto writeSomething = [this] {
        act(u"evidence.examine(1)"_s);
        Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"Burnt"_s));
    };
    writeSomething();
    for (const QString &action : {u"evidence.close"_s, u"evidence.show(own)"_s, u"evidence.add"_s}) {
        act(action);
        QVERIFY2(!text(u"evidence.asks"_s).isEmpty(), qPrintable(action));
        QCOMPARE(text(u"evidence.draft.description"_s), u"Burnt"_s);
        click(u"evidence-stay"_s);
        QVERIFY(text(u"evidence.asks"_s).isEmpty());
    }
    act(u"evidence.close"_s);
    click(u"evidence-discard"_s);
    QVERIFY(text(u"evidence.open"_s).isEmpty());
    QVERIFY(lastSent(u"EE#"_s).isEmpty());

    writeSomething();
    act(u"evidence.close"_s);
    click(u"evidence-asked-save"_s);
    QVERIFY(text(u"evidence.open"_s).isEmpty());
    QTRY_COMPARE(lastSent(u"EE#"_s), u"EE#1#Note#Burnt#note.png#%"_s);
}

void EvidencePartTest::aPictureIsPicked()
{
    m_web->serve(u"/base/evidence/"_s,
                 R"(<a href="../">../</a><a href="gun%201.png">x</a><a href="Knife.png">x</a><a href="a.txt">x</a>)");
    const QTemporaryDir own;
    QVERIFY(QDir(own.path()).mkpath(u"evidence"_s));
    for (const QString &name : {u"gun 1.png"_s, u"mine.png"_s}) {
        QFile file(own.filePath(u"evidence/"_s + name));
        QVERIFY(file.open(QIODevice::WriteOnly) && file.write(ao::app::stubs::picture(Qt::blue)) > 0);
    }
    m_settings->mediaFolders.set(QStringList(own.path()));
    act(u"evidence.examine(0)"_s);
    click(u"evidence-choose-picture"_s);
    const auto names = [this] {
        QStringList names;
        for (const ao::ui::Model::Entry &entry : m_page->model().lists.value(u"evidence.pictures"_s)) {
            names.append(entry.value(u"name"_s) + (entry.value(u"own"_s).isEmpty() ? u""_s : u" (own)"_s));
        }
        return names;
    };
    QTRY_COMPARE(names(), QStringList({u"gun 1.png"_s, u"Knife.png"_s, u"mine.png (own)"_s, u"note.png"_s}));
    Q_EMIT m_screen->valueEdited(u"evidence.search"_s, typed(u"GUN"_s));
    QCOMPARE(text(u"evidence.search"_s), u"GUN"_s);
    QCOMPARE(names(), QStringList(u"gun 1.png"_s));
    click(u"evidence-pick-gun 1.png"_s);
    QCOMPARE(text(u"evidence.draft.image"_s), u"gun 1.png"_s);
    QVERIFY(!text(u"evidence.picture"_s).contains(u"gun"));
    click(u"evidence-choose-picture"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"evidence-description"_s) != nullptr);
    click(u"evidence-save"_s);
    QTRY_COMPARE(lastSent(u"EE#"_s), u"EE#0#Knife#Sharp.#gun 1.png#%"_s);
}

void EvidencePartTest::aServerCanListItsPicturesInAFile()
{
    m_web->serve(u"/base/evidence.json"_s, R"(["2.png", "10.png", 7, "../x"])");
    act(u"evidence.add"_s);
    act(u"evidence.pictures"_s);
    QTRY_COMPARE(text(u"evidence.pictures.count"_s), u"4"_s);
    QCOMPARE(m_page->model().lists.value(u"evidence.pictures"_s).constFirst().value(u"name"_s), u"2.png"_s);
}

void EvidencePartTest::aTypedPictureIsLookedForAfterAPause()
{
    act(u"evidence.examine(0)"_s);
    const QString before = text(u"evidence.picture"_s);
    for (const QString &name : {u"g"_s, u"gu"_s, u"gun.png"_s}) {
        Q_EMIT m_screen->valueEdited(u"evidence.draft.image"_s, typed(name));
    }
    QCOMPARE(text(u"evidence.picture"_s), before);
    QTRY_VERIFY(m_web->asked().join(u' ').contains(u"/evidence/gun.png"));
    QVERIFY(!m_web->asked().join(u' ').contains(u"/evidence/gu."));
    // The page has no name of it that says what is typed.
    QVERIFY(text(u"evidence.picture"_s) != before);
    QVERIFY(!text(u"evidence.picture"_s).contains(u"gun"));
}

void EvidencePartTest::presentingEndsWithTheMessage()
{
    act(u"evidence.choose(1)"_s);
    act(u"evidence.present"_s);
    // Not with that of another player.
    present(0);
    QTRY_COMPARE(text(u"chat.name"_s), u"Maya"_s);
    QVERIFY(!text(u"evidence.presented"_s).isEmpty());
    send(u"MS#1#-#Phoenix#normal#Hi#def#1#0#0#0#0#2#0#0#0#Nick#-1#0#0#%"_s);
    QTRY_VERIFY(text(u"evidence.presented"_s).isEmpty());
    QCOMPARE(text(u"evidence.name"_s), u"Note"_s);
}

void EvidencePartTest::newEvidenceIsAdded()
{
    click(u"evidence-add"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"evidence-name"_s);
    // Without a name there is nothing to add.
    QVERIFY(m_screen->item(u"evidence-save"_s) == nullptr);
    act(u"evidence.save"_s);
    QVERIFY(!text(u"evidence.open"_s).isEmpty());
    m_screen->ensurePolished();
    QTRY_COMPARE(m_screen->focusedId(), u"evidence-name"_s);
    for (const char letter : QByteArray("Gun")) {
        QTest::keyClick(m_window.get(), letter);
    }
    Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"Loud\n& heavy"_s));
    Q_EMIT m_screen->valueEdited(u"evidence.draft.image"_s, typed(QString()));
    click(u"evidence-save"_s);
    QTRY_COMPARE(lastSent(u"PE#"_s), u"PE#Gun#Loud\n<and> heavy#empty.png#%"_s);
    QVERIFY(text(u"evidence.open"_s).isEmpty());
}

void EvidencePartTest::evidenceIsEditedAndDeleted()
{
    act(u"evidence.examine(1)"_s);
    QCOMPARE(text(u"evidence.draft.description"_s), u"Read me"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"Burnt"_s));
    click(u"evidence-save"_s);
    QTRY_COMPARE(lastSent(u"EE#"_s), u"EE#1#Note#Burnt#note.png#%"_s);
    use(u"LE#Knife&Sharp.&knife.png#Note&Burnt&note.png#%"_s);
    QCOMPARE(text(u"evidence.description"_s), u"Burnt"_s);

    // It stays open, with nothing left to save.
    QVERIFY(text(u"evidence.modified"_s).isEmpty());
    click(u"evidence-delete"_s);
    QTRY_COMPARE(lastSent(u"DE#"_s), u"DE#1#%"_s);
    QVERIFY(text(u"evidence.chosen"_s).isEmpty());
}

void EvidencePartTest::whatIsPresentedIsShownAndLogged()
{
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    present(1);
    QTRY_COMPARE(text(u"shown.name"_s), u"Knife"_s);
    QCOMPARE(log(), QStringList({u"Maya evidence: Knife"_s, u"Maya: Look"_s}));
    QVERIFY(!text(u"shown.left"_s).isEmpty());
    m_screen->ensurePolished();
    const auto middle = [this] {
        const auto *shown = m_screen->item(u"shown-evidence"_s);
        return shown == nullptr ? 0 : shown->mapToScene({}).x() + (shown->width() / 2);
    };
    const double stage = m_courtroom->viewports().scene.mapToScene({m_courtroom->viewports().scene.width() / 2, 0}).x();
    QVERIFY(middle() < stage);
    QCOMPARE(heard.size(), 1);

    // On the other side for the defense, and gone with the next message.
    present(2, u"def"_s);
    QTRY_COMPARE(text(u"shown.name"_s), u"Note"_s);
    m_screen->ensurePolished();
    QVERIFY(middle() > stage);
    click(u"shown-evidence"_s);
    QCOMPARE(text(u"evidence.name"_s), u"Note"_s);
    present(0);
    QTRY_VERIFY(text(u"shown.evidence"_s).isEmpty());
}

void EvidencePartTest::theSameEvidenceComesWithoutASound()
{
    QSignalSpy heard(m_screen, &Screen::soundWanted);
    const auto isShown = [this] {
        m_screen->ensurePolished();
        return !text(u"shown.evidence"_s).isEmpty();
    };
    present(1);
    QTRY_VERIFY(isShown());
    QCOMPARE(heard.size(), 1);
    present(1);
    QTRY_VERIFY(isShown() && !text(u"shown.again"_s).isEmpty());
    QCOMPARE(heard.size(), 1);
    // A message without evidence comes between them.
    present(0);
    QTRY_VERIFY(!isShown());
    present(1);
    QTRY_VERIFY(isShown());
    QVERIFY(text(u"shown.again"_s).isEmpty());
    QCOMPARE(heard.size(), 2);
}

void EvidencePartTest::evidenceThatIsNotThere()
{
    present(3);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    QCOMPARE(log(), QStringList({u"Maya: Look"_s}));
    QVERIFY(text(u"shown.evidence"_s).isEmpty());
    for (const QString &action :
         {u"evidence.choose(2)"_s, u"evidence.choose(-1)"_s, u"evidence.open(9)"_s, u"evidence.present"_s,
          u"evidence.examine"_s, u"evidence.save"_s, u"evidence.delete"_s, u"evidence.newer"_s}) {
        act(action);
        QVERIFY2(text(u"evidence.chosen"_s).isEmpty() && text(u"evidence.open"_s).isEmpty(), qPrintable(action));
    }
    QVERIFY(lastSent(u"DE#"_s).isEmpty() && lastSent(u"PE#"_s).isEmpty());
}

void EvidencePartTest::theChosenOneIsFollowed_data()
{
    QTest::addColumn<QString>("evidence");
    QTest::addColumn<QString>("name");
    QTest::addColumn<QString>("sent");

    QTest::newRow("one before it goes") << u"LE#Note&Read me&note.png#%"_s << u"Note"_s << u"1"_s;
    QTest::newRow("one comes before it") << u"LE#Gun&&gun.png#Knife&Sharp.&knife.png#Note&Read me&note.png#%"_s
                                         << u"Note"_s << u"3"_s;
    QTest::newRow("it changes") << u"LE#Knife&Sharp.&knife.png#Note&Torn&torn.png#%"_s << u"Note"_s << u"2"_s;
    QTest::newRow("it gets another name")
        << u"LE#Knife&Sharp.&knife.png#Letter&Read me&note.png#%"_s << u"Letter"_s << u"2"_s;
    QTest::newRow("it goes") << u"LE#Knife&Sharp.&knife.png#%"_s << QString() << u"0"_s;
    QTest::newRow("another area") << u"LE#A&1&a.png#B&2&b.png#C&3&c.png#%"_s << QString() << u"0"_s;
    QTest::newRow("nothing is left") << u"LE#%"_s << QString() << u"0"_s;
}

void EvidencePartTest::theChosenOneIsFollowed()
{
    QFETCH(QString, evidence);
    QFETCH(QString, name);
    QFETCH(QString, sent);
    act(u"evidence.choose(1)"_s);
    act(u"evidence.present"_s);
    use(evidence);
    QCOMPARE(text(u"evidence.name"_s), name);
    act(u"say"_s);
    QTRY_COMPARE(lastSaid().value(11), sent);
}

void EvidencePartTest::anotherVersionIsTold()
{
    act(u"evidence.choose(1)"_s);
    act(u"evidence.examine"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"Mine"_s));
    // The others are no matter.
    use(u"LE#Knife&Blunt.&knife.png#Note&Read me&note.png#%"_s);
    QVERIFY(text(u"evidence.changed"_s).isEmpty());
    use(u"LE#Knife&Blunt.&knife.png#Note&Theirs&note.png#%"_s);
    QVERIFY(!text(u"evidence.changed"_s).isEmpty());
    QCOMPARE(text(u"evidence.draft.description"_s), u"Mine"_s);
    click(u"evidence-newer"_s);
    QCOMPARE(text(u"evidence.draft.description"_s), u"Theirs"_s);
    QVERIFY(text(u"evidence.changed"_s).isEmpty());
}

void EvidencePartTest::whatIsWrittenSurvivesADeletion()
{
    act(u"evidence.choose(1)"_s);
    act(u"evidence.examine"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"A long text"_s));
    use(u"LE#Knife&Sharp.&knife.png#%"_s);
    QVERIFY(!text(u"evidence.new"_s).isEmpty());
    click(u"evidence-save"_s);
    QTRY_COMPARE(lastSent(u"PE#"_s), u"PE#Note#A long text#note.png#%"_s);
    QVERIFY(lastSent(u"EE#"_s).isEmpty());
}

void EvidencePartTest::whoWatchesCannotPresent()
{
    send(u"PV#1#CID#-1#%"_s);
    QTRY_VERIFY(!m_room->character());
    act(u"evidence.choose(0)"_s);
    QVERIFY(m_screen->item(u"evidence-present"_s) == nullptr);
    act(u"evidence.present"_s);
    QVERIFY(text(u"evidence.presented"_s).isEmpty());
}

void EvidencePartTest::ownEvidenceIsOnlyThePlayers()
{
    click(u"evidence-own"_s);
    QVERIFY(!text(u"evidence.none"_s).isEmpty());
    m_received->clear();
    act(u"evidence.add"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.draft.name"_s, typed(u"Idea"_s));
    act(u"evidence.save"_s);
    QCOMPARE(m_inventory->list().value(0).name, u"Idea"_s);
    click(u"evidence-0"_s);
    m_screen->ensurePolished();
    QVERIFY(m_screen->item(u"evidence-present"_s) == nullptr);
    act(u"evidence.present"_s);
    QVERIFY(!m_courtroom->evidence().presented());

    act(u"evidence.examine"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.draft.description"_s, typed(u"Mine"_s));
    // The area's evidence is another matter.
    use(u"LE#Letter&Torn.&letter.png#%"_s);
    act(u"evidence.save"_s);
    QCOMPARE(text(u"evidence.name"_s), u"Idea"_s);
    QCOMPARE(text(u"evidence.description"_s), u"Mine"_s);
    act(u"evidence.delete"_s);
    QVERIFY(m_inventory->list().isEmpty());
    act(u"evidence.show(area)"_s);
    QCOMPARE(m_page->model().lists.value(u"evidence"_s).size(), 1);
    act(u"say"_s);
    QTRY_VERIFY(!lastSaid().isEmpty());
    QCOMPARE(m_received->size(), 1);
}

void EvidencePartTest::evidenceIsCopiedBothWays()
{
    click(u"evidence-1"_s);
    click(u"evidence-copy"_s);
    QVERIFY(!text(u"evidence.copied"_s).isEmpty());
    QCOMPARE(m_inventory->list().value(0).name, u"Note"_s);
    act(u"evidence.show(own)"_s);
    act(u"evidence.choose(0)"_s);
    QVERIFY(text(u"evidence.copied"_s).isEmpty());
    act(u"evidence.copy"_s);
    QTRY_COMPARE(lastSent(u"PE#"_s), u"PE#Note#Read me#note.png#%"_s);
}

void EvidencePartTest::ownEvidenceIsSavedUnderAName()
{
    m_inventory->add({.name = u"Idea"_s, .description = {}, .image = u"empty.png"_s});
    click(u"evidence-own"_s);
    click(u"evidence-files"_s);
    Q_EMIT m_screen->valueEdited(u"evidence.file"_s, typed(u"../case"_s));
    act(u"evidence.files.save"_s);
    QVERIFY(!text(u"evidence.file.failed"_s).isEmpty());
    Q_EMIT m_screen->valueEdited(u"evidence.file"_s, typed(u"Case 1"_s));
    act(u"evidence.files.save"_s);
    QVERIFY(text(u"evidence.file.failed"_s).isEmpty());
    QTRY_VERIFY(!text(u"evidence.file.known"_s).isEmpty());
    m_inventory->remove(0);
    m_screen->ensurePolished();
    click(u"evidence-load-Case 1"_s);
    QTRY_COMPARE(m_page->model().lists.value(u"evidence"_s).size(), 1);
    act(u"evidence.files.load(gone)"_s);
    QTRY_VERIFY(!text(u"evidence.file.failed"_s).isEmpty());
}

void EvidencePartTest::anEmptyThemeWorks()
{
    delete std::exchange(m_screen, nullptr);
    const QTemporaryDir folder;
    const auto theme = ao::app::stubs::emptyTheme(folder, u"courtroom"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_screen = new Screen(*theme, u"courtroom"_s, {}, m_window->contentItem());
    m_page = new CourtroomPage(*m_screen, m_courtroom, m_places, *m_pictures, *m_hotkeys);
    m_screen->setSize(windowSize);
    act(u"evidence.choose(0)"_s);
    act(u"evidence.present"_s);
    present(1);
    QTRY_VERIFY(!text(u"shown.evidence"_s).isEmpty());
    act(u"evidence.examine"_s);
    act(u"evidence.save"_s);
    QTRY_COMPARE(lastSent(u"EE#"_s), u"EE#0#Knife#Sharp.#knife.png#%"_s);
}

void EvidencePartTest::hostileEvidenceDoesNoHarm()
{
    const QString longText(20000, u'w');
    use(u"LE#<img src=x>{say}&{evidence.name}&../../secret.png#%1&%1&%1#incomplete#&&#%"_s.arg(longText));
    (void)m_window->grabWindow();
    act(u"evidence.choose(0)"_s);
    QCOMPARE(text(u"evidence.name"_s), u"<img src=x>{say}"_s);
    // Never out of the server's folder.
    QVERIFY(text(u"evidence.picture"_s).endsWith(u"/base/secret.png"));
    (void)m_window->grabWindow();
    act(u"evidence.choose(1)"_s);
    (void)m_window->grabWindow();
    act(u"evidence.examine"_s);
    (void)m_window->grabWindow();
    QVERIFY(m_screen->item(u"evidence-close"_s) != nullptr);
    QVERIFY(m_screen->item(u"evidence-close"_s)->width() > 20);
    QVERIFY(m_screen->item(u"say"_s)->width() >= 200);
}

// Not in anything that a theme can show, or give to an action.
void EvidencePartTest::theThemeGetsNothingTyped()
{
    act(u"evidence.examine(0)"_s);
    act(u"evidence.pictures"_s);
    QVERIFY(typeEverywhere(*m_screen).contains(u"evidence.draft.image"_s));
    QTRY_VERIFY(m_web->asked().join(u' ').contains(typedMarker()));
    QCOMPARE(readableIn(m_page->model()), QStringList());
}

QTEST_MAIN(EvidencePartTest)

#include "tst_evidencepart.moc"
