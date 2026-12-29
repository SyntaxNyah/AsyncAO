// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/accounts.h"
#include "app/login.h"
#include "courtroomserver.h"

#include <QJsonDocument>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::Accounts;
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
    void aRememberedLoginCanBeAutomatic();
    void itLogsInAgainAfterALostConnection();
    void aRefusedLoginIsNotRepeated();
    void withoutAPasswordItAsks();

private:
    void enterWith(const QString &method);
    void openWindow();
    void type(const QString &id, const QString &text);
    [[nodiscard]] bool isShown(const QString &id);
    [[nodiscard]] QString key(const QString &field) const;
    [[nodiscard]] QStringList sentLogins() const;
    void rememberAutomatically();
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
    // Only the player sends it, as they have not asked for more.
    const auto account = Accounts(*m_settings, *m_passwords).find(m_room->server().url);
    QVERIFY(account.has_value());
    QCOMPARE(account->name, u"Court"_s);
    QVERIFY(!account->isAutomatic);
    const ao::app::Login next(*m_room, *m_settings, *m_passwords);
    QTRY_COMPARE(sentLogins().size(), 1);
}

void LoginTest::aLoginIsForgotten()
{
    enterWith(u"#auth_password"_s);
    Accounts accounts(*m_settings, *m_passwords);
    const QUrl url = m_room->server().url;
    accounts.remember({.name = u"Court"_s, .url = url}, {.username = {}, .password = u"secret"_s});
    openWindow();

    click(u"login-remember"_s);
    click(u"login-send"_s);

    QTRY_COMPARE(sentLogins(), QStringList{u"AUTH#secret#%"_s});
    QCOMPARE(m_passwords->password(key(u"password"_s)), QString());
    QVERIFY(!accounts.find(url).has_value());
}

void LoginTest::noOtherServerGetsIt()
{
    enterWith(u"#auth_password"_s);
    m_passwords->set(u"login/username/wss://127.0.0.1:%1"_s.arg(m_game->serverPort()), {});
    m_passwords->set(u"login/password/wss://127.0.0.1:%1"_s.arg(m_game->serverPort()), u"secret"_s);

    openWindow();

    QCOMPARE(m_courtroom->login().password(), QString());
}

void LoginTest::rememberAutomatically()
{
    openWindow();
    type(u"login-username"_s, u"root"_s);
    type(u"login-password"_s, u"secret"_s);
    QVERIFY(!isShown(u"login-automatic"_s));
    click(u"login-remember"_s);
    click(u"login-automatic"_s);
    click(u"login-send"_s);
    QTRY_COMPARE(sentLogins().size(), 1);
}

void LoginTest::aRememberedLoginCanBeAutomatic()
{
    enterWith(u"#auth_basic"_s);
    rememberAutomatically();

    // As when the player joins the next time.
    const ao::app::Login next(*m_room, *m_settings, *m_passwords);
    QTRY_COMPARE(sentLogins(), QStringList(2, u"AUTH#root#secret#%"_s));
    QVERIFY(!next.isOpen());

    // Not in the settings, which others may see.
    for (const QString &name : m_settings->keys()) {
        const QString value = QString::fromUtf8(QJsonDocument::fromVariant(m_settings->value(name)).toJson());
        QVERIFY2(!value.contains(u"secret") && !value.contains(u"root"), qPrintable(name));
    }

    // Moderators are logged in already.
    send(u"AUTH#1#%"_s);
    QTRY_VERIFY(m_room->isModerator());
    const ao::app::Login another(*m_room, *m_settings, *m_passwords);
    m_courtroom->sendServerCommand(u"/about"_s);
    QTRY_VERIFY(m_received->constLast().constFirst().toString().contains(u"/about"));
    QCOMPARE(sentLogins().size(), 2);
}

void LoginTest::itLogsInAgainAfterALostConnection()
{
    enterWith(u"#auth_basic"_s);
    m_room->setReconnects(true);
    rememberAutomatically();
    send(u"AUTH#1#%"_s);
    QTRY_VERIFY(m_room->isModerator());

    m_player->close();
    QTRY_VERIFY(m_room->isAway());
    accept(u"auth_packet#auth_basic"_s);

    QTRY_COMPARE(sentLogins(), QStringList{u"AUTH#root#secret#%"_s});
}

void LoginTest::aRefusedLoginIsNotRepeated()
{
    enterWith(u"#auth_basic"_s);
    m_room->setReconnects(true);
    Accounts(*m_settings, *m_passwords)
        .remember({.name = {}, .url = m_room->server().url, .isAutomatic = true},
                  {.username = u"root"_s, .password = u"old"_s});
    m_player->close();
    QTRY_VERIFY(m_room->isAway());
    accept(u"auth_packet#auth_basic"_s);
    QTRY_COMPARE(sentLogins(), QStringList{u"AUTH#root#old#%"_s});

    send(u"AUTH#0#%"_s);
    QTRY_VERIFY(isShown(u"login-window"_s));
    QVERIFY(!text(u"login.refused"_s).isEmpty());
    QCOMPARE(m_courtroom->login().username(), u"root"_s);
    QVERIFY(m_courtroom->login().isAutomatic());

    m_player->close();
    QTRY_VERIFY(m_room->isAway());
    accept(u"auth_packet#auth_basic"_s);
    QTRY_VERIFY(!m_room->isAway());
    m_courtroom->sendServerCommand(u"/about"_s);
    QTRY_VERIFY(m_received->constLast().constFirst().toString().contains(u"/about"));
    QCOMPARE(sentLogins(), QStringList());
}

void LoginTest::withoutAPasswordItAsks()
{
    enterWith(u"#auth_basic"_s);
    // As after a login on a server that only wanted a password.
    Accounts(*m_settings, *m_passwords)
        .remember({.name = {}, .url = m_room->server().url, .isAutomatic = true},
                  {.username = {}, .password = u"secret"_s});

    const ao::app::Login next(*m_room, *m_settings, *m_passwords);

    QVERIFY(next.isOpen());
    QVERIFY(!next.wasRefused());
    QCOMPARE(sentLogins(), QStringList());
}

QTEST_MAIN(LoginTest)
#include "tst_login.moc"
