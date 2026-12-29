// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/hotkeys.h"

#include <QElapsedTimer>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWindow>

#include <memory>
#include <utility>

using namespace Qt::StringLiterals;
using ao::app::Hotkeys;
using ao::config::Settings;

class HotkeysTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void thereAreNoneAtFirst();
    void aKeyDoesItsSteps();
    void aStepCanWait();
    void whatIsLeftCanBeStopped();
    void aKeyCanBeChanged();
    void aKeyBelongsToOneOnly();
    void keysForWritingAreRefused_data();
    void keysForWritingAreRefused();
    void stepsCanBeMovedAndRemoved();
    void theyAreKept();
    void aButtonDoesTheSameAsTheKey();
    void aBrokenPlaceDoesNoHarm();

private:
    // The first step of a new one.
    void add(Qt::Key key, const QString &action, const QString &text = {});
    // What was asked for since the last call.
    [[nodiscard]] QStringList requested();

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<Hotkeys> m_hotkeys;
    std::unique_ptr<QSignalSpy> m_requested;
    QWindow m_window;
};

void HotkeysTest::init()
{
    m_requested.reset();
    m_hotkeys.reset();
    m_settings.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_hotkeys = std::make_unique<Hotkeys>(*m_settings);
    m_requested = std::make_unique<QSignalSpy>(m_hotkeys.get(), &Hotkeys::requested);
    m_window.show();
}

void HotkeysTest::add(Qt::Key key, const QString &action, const QString &text)
{
    m_hotkeys->add();
    QTest::keyClick(&m_window, key, Qt::ControlModifier);
    const qsizetype hotkey = m_hotkeys->list().size() - 1;
    m_hotkeys->setAction(hotkey, 0, action);
    m_hotkeys->setText(hotkey, 0, text);
}

QStringList HotkeysTest::requested()
{
    QStringList actions;
    for (const QList<QVariant> &arguments : std::as_const(*m_requested)) {
        const auto request = arguments.constFirst().value<ao::ui::Request>();
        const QString text = request.argument().shown();
        actions.append(text.isEmpty() ? request.name() : request.name() + u'(' + text + u')');
    }
    m_requested->clear();
    return actions;
}

void HotkeysTest::thereAreNoneAtFirst()
{
    QVERIFY(m_hotkeys->list().isEmpty());
    for (int key = Qt::Key_0; key <= Qt::Key_Z; ++key) {
        QTest::keyClick(&m_window, static_cast<Qt::Key>(key), Qt::ControlModifier);
    }
    QCOMPARE(requested(), QStringList());
}

void HotkeysTest::aKeyDoesItsSteps()
{
    add(Qt::Key_1, u"emote.use"_s, u"3"_s);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 1, u"shouts.use(objection)"_s);
    // Nothing was chosen for this one.
    m_hotkeys->addStep(0);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 3, u"say"_s);
    m_hotkeys->setText(0, 3, u"Look (here)!"_s);
    QCOMPARE(requested(), QStringList());

    QTest::keyClick(&m_window, Qt::Key_1);
    QCOMPARE(requested(), QStringList());
    const QStringList all{u"emote.use(3)"_s, u"shouts.use(objection)"_s, u"say(Look (here)!)"_s};
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(requested(), all);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier | Qt::KeypadModifier);
    QCOMPARE(requested(), all);
}

void HotkeysTest::aStepCanWait()
{
    add(Qt::Key_1, u"music.stop"_s);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 1, u"wait"_s);
    m_hotkeys->setText(0, 1, u"0,1"_s);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 2, u"music.any"_s);

    QElapsedTimer timer;
    timer.start();
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(requested(), QStringList{u"music.stop"_s});
    QTRY_COMPARE(m_requested->count(), 1);
    QCOMPARE(requested(), QStringList{u"music.any"_s});
    QCOMPARE_GE(timer.elapsed(), 90);
}

void HotkeysTest::whatIsLeftCanBeStopped()
{
    add(Qt::Key_1, u"wait"_s, u"0.05"_s);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 1, u"say"_s);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    m_hotkeys->stop();
    QTest::qWait(150);
    QCOMPARE(requested(), QStringList());
}

void HotkeysTest::aKeyCanBeChanged()
{
    add(Qt::Key_1, u"music.stop"_s);
    m_hotkeys->change(0);
    // The modifier comes first.
    QTest::keyClick(&m_window, Qt::Key_Control, Qt::ControlModifier);
    QVERIFY(m_hotkeys->changing().has_value());
    QTest::keyClick(&m_window, Qt::Key_F7);
    QVERIFY(!m_hotkeys->changing().has_value());
    QCOMPARE(Hotkeys::textOf(m_hotkeys->list().constFirst().keys), u"F7"_s);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(requested(), QStringList());
    QTest::keyClick(&m_window, Qt::Key_F7);
    QCOMPARE(requested(), QStringList{u"music.stop"_s});

    m_hotkeys->change(0);
    QTest::keyClick(&m_window, Qt::Key_Escape);
    QVERIFY(!m_hotkeys->changing().has_value());
    QCOMPARE(Hotkeys::textOf(m_hotkeys->list().constFirst().keys), u"F7"_s);
}

void HotkeysTest::aKeyBelongsToOneOnly()
{
    add(Qt::Key_1, u"music.stop"_s);
    add(Qt::Key_1, u"music.any"_s);
    QCOMPARE(Hotkeys::textOf(m_hotkeys->list().constFirst().keys), QString());
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(requested(), QStringList{u"music.any"_s});
}

void HotkeysTest::keysForWritingAreRefused_data()
{
    QTest::addColumn<Qt::Key>("key");
    QTest::addColumn<Qt::KeyboardModifiers>("modifiers");
    QTest::newRow("a letter") << Qt::Key_A << Qt::KeyboardModifiers();
    QTest::newRow("a large letter") << Qt::Key_A << Qt::KeyboardModifiers(Qt::ShiftModifier);
    QTest::newRow("copy") << Qt::Key_C << Qt::KeyboardModifiers(Qt::ControlModifier);
    QTest::newRow("Enter") << Qt::Key_Return << Qt::KeyboardModifiers();
}

void HotkeysTest::keysForWritingAreRefused()
{
    QFETCH(const Qt::Key, key);
    QFETCH(const Qt::KeyboardModifiers, modifiers);
    m_hotkeys->add();
    QTest::keyClick(&m_window, key, modifiers);
    QVERIFY(m_hotkeys->changing().has_value());
    QVERIFY(m_hotkeys->wasRefused());
    QCOMPARE(Hotkeys::textOf(m_hotkeys->list().constFirst().keys), QString());
    QTest::keyClick(&m_window, Qt::Key_F1);
    QVERIFY(!m_hotkeys->wasRefused());
    QCOMPARE(Hotkeys::textOf(m_hotkeys->list().constFirst().keys), u"F1"_s);
}

void HotkeysTest::stepsCanBeMovedAndRemoved()
{
    add(Qt::Key_1, u"music.stop"_s);
    m_hotkeys->addStep(0);
    m_hotkeys->setAction(0, 1, u"music.any"_s);
    m_hotkeys->moveStepUp(0, 1);
    m_hotkeys->moveStepUp(0, 0);
    QCOMPARE(m_hotkeys->list().constFirst().steps.constFirst().action, u"music.any"_s);
    m_hotkeys->removeStep(0, 0);
    QCOMPARE(m_hotkeys->list().constFirst().steps, (QList<Hotkeys::Step>{{.action = u"music.stop"_s, .text = {}}}));
    // There is no such one.
    m_hotkeys->removeStep(0, 5);
    m_hotkeys->setText(7, 0, u"text"_s);
    m_hotkeys->remove(7);
    QCOMPARE(m_hotkeys->list().size(), 1);
    m_hotkeys->remove(0);
    QVERIFY(m_hotkeys->list().isEmpty());
}

void HotkeysTest::theyAreKept()
{
    add(Qt::Key_1, u"say"_s, u"Hello"_s);
    m_requested.reset();
    m_hotkeys = std::make_unique<Hotkeys>(*m_settings);
    m_requested = std::make_unique<QSignalSpy>(m_hotkeys.get(), &Hotkeys::requested);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(requested(), QStringList{u"say(Hello)"_s});
}

void HotkeysTest::aButtonDoesTheSameAsTheKey()
{
    add(Qt::Key_G, u"ooc-say"_s, u"/gas"_s);
    m_hotkeys->setName(0, u"Gas"_s);
    m_hotkeys->setPlace(0, QPointF(25, 100));
    m_hotkeys->setName(1, u"nobody"_s);
    m_hotkeys->setPlace(-1, QPointF());
    // They are in the file.
    {
        const Hotkeys others(*m_settings);
        QCOMPARE(others.list().constFirst().name, u"Gas"_s);
        QCOMPARE(others.list().constFirst().place, QPointF(25, 100));
    }
    static_cast<void>(requested());
    m_hotkeys->run(0);
    const QStringList byButton = requested();
    QCOMPARE(byButton.size(), 1);
    QTest::keyClick(&m_window, Qt::Key_G, Qt::ControlModifier);
    QCOMPARE(requested(), byButton);
    m_hotkeys->run(1);
    m_hotkeys->run(-1);
    QCOMPARE(requested(), QStringList());
    m_hotkeys->setPlace(0, std::nullopt);
    QVERIFY(!m_hotkeys->list().constFirst().place);
}

void HotkeysTest::aBrokenPlaceDoesNoHarm()
{
    const auto placeOf = [this](const QVariant &left, const QVariant &top) {
        m_settings->hotkeys.set(QVariantList{QVariantMap{{u"name"_s, u"x"_s}, {u"left"_s, left}, {u"top"_s, top}}});
        return m_hotkeys->list().constFirst().place;
    };
    QCOMPARE(placeOf(u"wrong"_s, -5), QPointF(0, 0));
    QCOMPARE(placeOf(qQNaN(), 1e300), QPointF(0, 100));
    QCOMPARE(placeOf(QVariantList{1}, qInf()), QPointF(0, 100));
}

QTEST_MAIN(HotkeysTest)
#include "tst_hotkeys.moc"
