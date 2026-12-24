#include "app/hotkeys.h"

#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>
#include <QWindow>

#include <algorithm>
#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Hotkeys;
using ao::config::Settings;

class HotkeysTest : public QObject
{
    Q_OBJECT

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void init();

    void aKeyRequestsItsAction();
    void aKeyCanBeChanged();
    void aKeyOnlyDoesOneThing();
    void keysForWritingAreRefused_data();
    void keysForWritingAreRefused();
    void aHotkeyCanGo();
    void theUsualKeysAreAllDifferent();

private:
    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<Hotkeys> m_hotkeys;
    std::unique_ptr<QSignalSpy> m_pressed;
    QWindow m_window;
};

void HotkeysTest::init()
{
    m_pressed.reset();
    m_hotkeys.reset();
    m_settings.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_hotkeys = std::make_unique<Hotkeys>(*m_settings);
    m_pressed = std::make_unique<QSignalSpy>(m_hotkeys.get(), &Hotkeys::pressed);
    m_window.show();
}

void HotkeysTest::aKeyRequestsItsAction()
{
    QTest::keyClick(&m_window, Qt::Key_1);
    QCOMPARE(m_pressed->count(), 0);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(m_pressed->takeFirst().constFirst().toString(), u"shouts.choose(holdit)"_s);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier | Qt::KeypadModifier);
    QCOMPARE(m_pressed->count(), 1);
}

void HotkeysTest::aKeyCanBeChanged()
{
    m_hotkeys->change(u"silence"_s);
    QCOMPARE(m_hotkeys->changing(), u"silence"_s);
    // The modifier comes first.
    QTest::keyClick(&m_window, Qt::Key_Control, Qt::ControlModifier);
    QTest::keyClick(&m_window, Qt::Key_F7);
    QCOMPARE(m_hotkeys->changing(), QString());
    QCOMPARE(m_hotkeys->keyOf(u"silence"_s), u"F7"_s);
    QCOMPARE(m_pressed->count(), 0);
    QTest::keyClick(&m_window, Qt::Key_M, Qt::ControlModifier);
    QCOMPARE(m_pressed->count(), 0);
    QTest::keyClick(&m_window, Qt::Key_F7);
    QCOMPARE(m_pressed->takeFirst().constFirst().toString(), u"music.stop"_s);

    m_hotkeys->change(u"silence"_s);
    QTest::keyClick(&m_window, Qt::Key_Escape);
    QCOMPARE(m_hotkeys->changing(), QString());
    QCOMPARE(m_hotkeys->keyOf(u"silence"_s), u"F7"_s);
    m_hotkeys->reset();
    QTest::keyClick(&m_window, Qt::Key_M, Qt::ControlModifier);
    QCOMPARE(m_pressed->count(), 1);
}

void HotkeysTest::aKeyOnlyDoesOneThing()
{
    m_hotkeys->change(u"silence"_s);
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(m_hotkeys->keyOf(u"holdit"_s), QString());
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(m_pressed->count(), 1);
    QCOMPARE(m_pressed->takeFirst().constFirst().toString(), u"music.stop"_s);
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
    m_hotkeys->change(u"silence"_s);
    QTest::keyClick(&m_window, key, modifiers);
    QCOMPARE(m_hotkeys->changing(), u"silence"_s);
    QVERIFY(m_settings->hotkeys().isEmpty());
}

void HotkeysTest::aHotkeyCanGo()
{
    m_hotkeys->clear(u"holdit"_s);
    QCOMPARE(m_hotkeys->keyOf(u"holdit"_s), QString());
    QTest::keyClick(&m_window, Qt::Key_1, Qt::ControlModifier);
    QCOMPARE(m_pressed->count(), 0);
}

void HotkeysTest::theUsualKeysAreAllDifferent()
{
    QStringList keys;
    for (const Hotkeys::Hotkey &hotkey : Hotkeys::all) {
        QVERIFY(!m_hotkeys->keyOf(hotkey.name).isEmpty());
        keys.append(m_hotkeys->keyOf(hotkey.name));
    }
    QCOMPARE(keys.removeDuplicates(), 0);
}

QTEST_MAIN(HotkeysTest)
#include "tst_hotkeys.moc"
