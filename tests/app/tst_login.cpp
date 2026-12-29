// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/login.h"
#include "courtroomserver.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::stubs::CourtroomTest;

// Logging in with AUTH, from the panel of the players.
class LoginTest : public CourtroomTest
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }
    void cleanup() { leave(); }

    void theServerSaysWhatItWants_data();
    void theServerSaysWhatItWants();
    void aRefusedLoginAsksAgain();
    void onlyTheOwnLoginAsksAgain();
    void moderatorsNeedNoLogin();
    void nothingIsSentWithoutAPassword();
    void aLoginIsRemembered();
    void aLoginIsForgotten();
    void noOtherServerGetsIt();

private:
    void enterWith(const QString &method);
    void openWindow();
    void type(const QString &id, const QString &text);
    [[nodiscard]] bool isShown(const QString &id);
    [[nodiscard]] QString key(const QString &field) const;
    [[nodiscard]] QStringList sentLogins() const;
};

void LoginTest::enterWith(const QString &method)
{
    enter(u"cccc_ic_support#auth_packet"_s + method);
    click(u"panel-players"_s);
}

void LoginTest::openWindow()
{
    click(u"players-login"_s);
    QVERIFY(isShown(u"login-window"_s));
}

void LoginTest::type(const QString &id, const QString &text)
{
    click(id);
    QTest::keyClick(m_window.get(), Qt::Key_A, Qt::ControlModifier);
    for (const QChar letter : text) {
        QTest::keyClick(m_window.get(), letter.toLatin1());
    }
}

bool LoginTest::isShown(const QString &id)
{
    m_screen->ensurePolished();
    return m_screen->item(id) != nullptr;
}

QString LoginTest::key(const QString &field) const
{
    return u"login/%1/ws://127.0.0.1:%2"_s.arg(field).arg(m_game->serverPort());
}

QStringList LoginTest::sentLogins() const
{
    QStringList frames;
    for (const QList<QVariant> &frame : *m_received) {
        if (const QString text = frame.constFirst().toString(); text.startsWith(u"AUTH#")) {
            frames.append(text);
        }
    }
    return frames;
}

void LoginTest::theServerSaysWhatItWants_data()
{
    QTest::addColumn<QString>("method");
    QTest::addColumn<bool>("isPossible");
    QTest::addColumn<bool>("isUnsupported");
    QTest::addColumn<QString>("frame");

    QTest::newRow("password") << u"#auth_password"_s << true << false << u"AUTH#x<num>1#%"_s;
    QTest::newRow("username") << u"#AUTH_BASIC"_s << true << false << u"AUTH#root#x<num>1#%"_s;
    QTest::newRow("nothing") << QString() << false << false << QString();
    QTest::newRow("another one") << u"#auth_oauth2"_s << false << true << QString();
    QTest::newRow("two") << u"#auth_basic#auth_password"_s << false << true << QString();
}

void LoginTest::theServerSaysWhatItWants()
{
    QFETCH(QString, method);
    QFETCH(bool, isPossible);
    QFETCH(bool, isUnsupported);
    QFETCH(QString, frame);
    enterWith(method);

    QCOMPARE(isShown(u"players-login"_s), isPossible);
    QCOMPARE(!text(u"login.unsupported"_s).isEmpty(), isUnsupported);
    if (!isPossible) {
        return;
    }
    openWindow();
    if (isShown(u"login-username"_s)) {
        type(u"login-username"_s, u"root"_s);
    }
    type(u"login-password"_s, u"x#1"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Return);

    QTRY_COMPARE(sentLogins(), QStringList{frame});
    QVERIFY(!isShown(u"login-window"_s));
    QCOMPARE(m_courtroom->login().password(), QString());
}

void LoginTest::aRefusedLoginAsksAgain()
{
    enterWith(u"#auth_basic"_s);
    openWindow();
    QVERIFY(text(u"login.refused"_s).isEmpty());
    // This server is on ws://.
    QVERIFY(!text(u"login.unencrypted"_s).isEmpty());
    type(u"login-username"_s, u"root"_s);
    type(u"login-password"_s, u"wrong"_s);
    click(u"login-send"_s);

    send(u"AUTH#0#%"_s);

    QTRY_VERIFY(!text(u"login.refused"_s).isEmpty());
    QVERIFY(isShown(u"login-window"_s));
    QCOMPARE(m_courtroom->login().username(), u"root"_s);
    QCOMPARE(m_courtroom->login().password(), QString());

    // Without a click, or it would end up in the chat.
    for (const char letter : QByteArray("right")) {
        QTest::keyClick(m_window.get(), letter);
    }
    QCOMPARE(m_courtroom->text(), QString());
    QCOMPARE(m_courtroom->login().password(), u"right"_s);
    click(u"login-send"_s);
    send(u"AUTH#1#%"_s);
    QTRY_COMPARE(text(u"players.moderator"_s), u"true"_s);
    QVERIFY(!isShown(u"login-window"_s));
}

void LoginTest::onlyTheOwnLoginAsksAgain()
{
    enterWith(u"#auth_basic"_s);
    const QSignalSpy refused(m_room.get(), &ao::app::Room::loginRefused);

    // Such as after a command.
    send(u"AUTH#0#%"_s);

    QTRY_COMPARE(refused.size(), 1);
    QVERIFY(!isShown(u"login-window"_s));
}

void LoginTest::moderatorsNeedNoLogin()
{
    enterWith(u"#auth_password"_s);
    QVERIFY(isShown(u"players-login"_s));

    send(u"AUTH#1#%"_s);
    QTRY_VERIFY(!isShown(u"players-login"_s));

    send(u"AUTH#-1#%"_s);
    QTRY_VERIFY(isShown(u"players-login"_s));
}

void LoginTest::nothingIsSentWithoutAPassword()
{
    enterWith(u"#auth_basic"_s);
    openWindow();
    type(u"login-username"_s, u"root"_s);

    click(u"login-send"_s);
    QTest::keyClick(m_window.get(), Qt::Key_Return);

    QVERIFY(isShown(u"login-window"_s));
    click(u"login-cancel"_s);
    QVERIFY(!isShown(u"login-window"_s));
    // The server answers in order, so a login would have come before this.
    m_courtroom->sendServerCommand(u"/about"_s);
    QTRY_VERIFY(m_received->constLast().constFirst().toString().contains(u"/about"));
    QCOMPARE(sentLogins(), QStringList());
}

void LoginTest::aLoginIsRemembered()
{
    enterWith(u"#auth_basic"_s);
    openWindow();
    // The username has the focus.
    for (const char letter : QByteArray("root")) {
        QTest::keyClick(m_window.get(), letter);
    }
    type(u"login-password"_s, u"secret"_s);
    click(u"login-remember"_s);
    click(u"login-send"_s);
    QCOMPARE(m_passwords->password(key(u"username"_s)), u"root"_s);
    QCOMPARE(m_passwords->password(key(u"password"_s)), u"secret"_s);

    openWindow();

    QCOMPARE(m_courtroom->login().username(), u"root"_s);
    QCOMPARE(m_courtroom->login().password(), u"secret"_s);
    QVERIFY(m_courtroom->login().remembers());
    // Only the player sends it.
    QTRY_COMPARE(sentLogins().size(), 1);
}

void LoginTest::aLoginIsForgotten()
{
    enterWith(u"#auth_password"_s);
    m_passwords->set(key(u"username"_s), {});
    m_passwords->set(key(u"password"_s), u"secret"_s);
    openWindow();

    click(u"login-remember"_s);
    click(u"login-send"_s);

    QTRY_COMPARE(sentLogins(), QStringList{u"AUTH#secret#%"_s});
    QCOMPARE(m_passwords->password(key(u"password"_s)), QString());
}

void LoginTest::noOtherServerGetsIt()
{
    enterWith(u"#auth_password"_s);
    m_passwords->set(u"login/username/wss://127.0.0.1:%1"_s.arg(m_game->serverPort()), {});
    m_passwords->set(u"login/password/wss://127.0.0.1:%1"_s.arg(m_game->serverPort()), u"secret"_s);

    openWindow();

    QCOMPARE(m_courtroom->login().password(), QString());
}

QTEST_MAIN(LoginTest)
#include "tst_login.moc"
