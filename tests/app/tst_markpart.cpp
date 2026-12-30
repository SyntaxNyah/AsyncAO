// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroomserver.h"
#include "input.h"

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

namespace {

const QString allFeatures = u"cccc_ic_support#deskmod#flipping#looping_sfx#additive#effects#message_extras"_s;

} // namespace

// The popup for the words that are selected in the message.
class MarkPartTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void itShowsForSelectedWords();
    void buttonsAddUp();
    void colorsAndLettersHaveMenus();
    void escapeClosesIt();
    void anotherActionClosesIt();
    void theCursorGetsWhatHappensThere();
    void aRightClickOpensAMenuThere();
    void itAvoidsTheScene();

private:
    void play(const QString &written);
    void select(qsizetype start, qsizetype length);
    [[nodiscard]] bool shows(const QString &id);
};

void MarkPartTest::play(const QString &written)
{
    enter(allFeatures);
    send(u"PV#1#CID#0#%"_s);
    QTRY_VERIFY(!m_courtroom->emotes().isEmpty());
    m_courtroom->write(written);
    Q_EMIT m_courtroom->changed();
    m_screen->ensurePolished();
}

void MarkPartTest::select(qsizetype start, qsizetype length)
{
    m_screen->selectText(u"say"_s, start, length);
    m_screen->ensurePolished();
}

bool MarkPartTest::shows(const QString &id)
{
    m_screen->ensurePolished();
    return m_screen->item(id) != nullptr;
}

void MarkPartTest::itShowsForSelectedWords()
{
    play(u"I am innocent"_s);
    QVERIFY(!shows(u"marks"_s));
    select(5, 8);
    QCOMPARE(m_courtroom->selectedText(), u"innocent"_s);
    QVERIFY(shows(u"marks"_s));
    select(5, 0);
    QVERIFY(!shows(u"marks"_s));
}

void MarkPartTest::buttonsAddUp()
{
    play(u"I am innocent"_s);
    select(5, 8);
    click(u"marks-bold"_s);
    QCOMPARE(text(u"say"_s), u"I am \\binnocent\\b"_s);
    // The same word stays selected.
    QCOMPARE(m_courtroom->selectedText(), u"innocent"_s);
    QVERIFY(shows(u"marks"_s));
    QCOMPARE(text(u"marks.bold"_s), u"true"_s);
    click(u"marks-slower"_s);
    click(u"marks-slower"_s);
    QCOMPARE(text(u"marks.slower"_s), u"2"_s);
    click(u"marks-shake"_s);
    QCOMPARE(text(u"say"_s), u"I am \\b{{\\sinnocent}}\\b"_s);
    click(u"marks-bold"_s);
    click(u"marks-faster"_s);
    QCOMPARE(text(u"say"_s), u"I am {\\sinnocent}"_s);
    QCOMPARE(text(u"marks.bold"_s), QString());
}

void MarkPartTest::colorsAndLettersHaveMenus()
{
    play(u"I am innocent"_s);
    select(5, 8);
    click(u"marks-color"_s);
    QVERIFY(shows(u"marks-color-red"_s));
    click(u"marks-letters"_s);
    QVERIFY(!shows(u"marks-color-red"_s));
    click(u"marks-letters-wave"_s);
    QVERIFY(!shows(u"marks-letters-wave"_s));
    QCOMPARE(text(u"marks.letters"_s), u"wave"_s);
    QCOMPARE(m_courtroom->wordEffects().size(), 1);

    click(u"marks-color"_s);
    click(u"marks-color-red"_s);
    QCOMPARE(text(u"say"_s), u"I am ~innocent~"_s);
    QCOMPARE(text(u"marks.color"_s), u"red"_s);
    // The effect is still on the word.
    QCOMPARE(text(u"marks.letters"_s), u"wave"_s);
    click(u"marks-color"_s);
    click(u"marks-color-white"_s);
    click(u"marks-letters"_s);
    click(u"marks-letters-none"_s);
    QCOMPARE(text(u"say"_s), u"I am innocent"_s);
    QVERIFY(m_courtroom->wordEffects().isEmpty());
}

void MarkPartTest::escapeClosesIt()
{
    play(u"I am innocent"_s);
    m_screen->focus(u"say"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    select(5, 8);
    click(u"marks-color"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QVERIFY(!shows(u"marks-color-red"_s));
    QVERIFY(shows(u"marks"_s));
    m_screen->focus(u"say"_s);
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QVERIFY(!shows(u"marks"_s));
    QCOMPARE(m_courtroom->selectedText(), u"innocent"_s);
    // Something else is selected.
    select(0, 1);
    QVERIFY(shows(u"marks"_s));
    // What is typed replaces it, as without the popup.
    QTest::keyClick(m_window.get(), 'W');
    QCOMPARE(text(u"say"_s), u"W am innocent"_s);
    QVERIFY(!shows(u"marks"_s));
}

void MarkPartTest::anotherActionClosesIt()
{
    play(u"I am innocent"_s);
    select(5, 8);
    click(u"emote-2"_s);
    QVERIFY(!shows(u"marks"_s));
}

void MarkPartTest::theCursorGetsWhatHappensThere()
{
    play(u"No"_s);
    select(2, 0);
    click(u"insert"_s);
    click(u"insert-shake"_s);
    QCOMPARE(text(u"say"_s), u"No\\s"_s);
    QVERIFY(!shows(u"insert-shake"_s));
    click(u"insert"_s);
    click(u"insert-line"_s);
    QCOMPARE(text(u"say"_s), u"No\\s\\n"_s);
    // The cursor is behind it.
    QTRY_COMPARE(m_screen->focusedId(), u"say"_s);
    QTest::keyClick(m_window.get(), '!');
    QCOMPARE(text(u"say"_s), u"No\\s\\n!"_s);
}

void MarkPartTest::aRightClickOpensAMenuThere()
{
    play(u"I am innocent"_s);
    const auto *field = m_screen->item(u"say"_s);
    const auto rightClickAt = [this, field](double x) {
        QTest::mouseClick(m_window.get(), Qt::RightButton, {},
                          field->mapToScene(QPointF(x, field->height() / 2)).toPoint());
        m_screen->ensurePolished();
    };
    // Behind the text.
    rightClickAt(field->width() - 20);
    QCOMPARE(m_courtroom->draft().start, u"I am innocent"_s.size());
    QVERIFY(shows(u"here"_s));
    QVERIFY(!shows(u"marks"_s));
    click(u"insert-flash"_s);
    QCOMPARE(text(u"say"_s), u"I am innocent\\f"_s);
    QVERIFY(!shows(u"here"_s));

    // In front of it; typing closes the menu.
    rightClickAt(1);
    QCOMPARE(m_courtroom->draft().start, 0);
    QVERIFY(shows(u"here"_s));
    QTest::keyClick(m_window.get(), 'A');
    QCOMPARE(text(u"say"_s), u"AI am innocent\\f"_s);
    QVERIFY(!shows(u"here"_s));

    // On selected words it brings their popup back.
    select(0, 6);
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QVERIFY(!shows(u"marks"_s));
    rightClickAt(20);
    QVERIFY(shows(u"marks"_s));
    QVERIFY(!shows(u"here"_s));
    QCOMPARE(m_courtroom->selectedText(), u"AI am "_s);
    // Beside them they are no longer selected.
    rightClickAt(field->width() - 20);
    QVERIFY(!shows(u"marks"_s));
    QVERIFY(shows(u"here"_s));
    QTest::keyClick(m_window.get(), Qt::Key_Escape);
    QVERIFY(!shows(u"here"_s));
}

void MarkPartTest::itAvoidsTheScene()
{
    play(u"I am innocent"_s);
    select(5, 8);
    const auto areaOf = [this](const QString &id) {
        const auto *item = m_screen->item(id);
        return item->mapRectToItem(m_screen, QRectF({0, 0}, item->size()));
    };
    QVERIFY(!areaOf(u"marks"_s).intersects(areaOf(u"viewport"_s)));
    QVERIFY(!areaOf(u"marks"_s).intersects(areaOf(u"write"_s)));
    QVERIFY(QRectF({0, 0}, m_screen->size()).contains(areaOf(u"marks"_s)));
}

QTEST_MAIN(MarkPartTest)

#include "tst_markpart.moc"
