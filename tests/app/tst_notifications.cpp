// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/notifications.h"

#include <QTemporaryDir>
#include <QTest>
#include <QWindow>

using namespace Qt::StringLiterals;
using ao::app::Notifications;
using ao::config::Settings;

class NotificationsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theyShowOnlyWhileThePlayerIsAway();
    void theSettingTurnsThemOff();
};

void NotificationsTest::theyShowOnlyWhileThePlayerIsAway()
{
    const QTemporaryDir folder;
    const Settings settings(folder.filePath(u"settings.json"_s));
    QStringList shown;
    const auto show = [&shown](const QString &title, const QString &text) { shown.append(title + u'|' + text); };
    Notifications notifications(settings, show);
    // No window of this program is open.
    notifications.notify(u"Court"_s, u"Nick:\n  Hello "_s + QString(1000, u'!'));
    QCOMPARE(shown.size(), 1);
    QVERIFY(shown.constFirst().startsWith(u"Court|Nick: Hello !"_s));
    QVERIFY(shown.constFirst().size() < 250);
    // Too soon after the first one.
    notifications.notify(u"Court"_s, u"Again"_s);
    QCOMPARE(shown.size(), 1);

    QWindow window;
    window.show();
    window.requestActivate();
    QVERIFY(QTest::qWaitForWindowActive(&window));
    Notifications others(settings, show);
    others.notify(u"Court"_s, u"In front"_s);
    QCOMPARE(shown.size(), 1);
}

void NotificationsTest::theSettingTurnsThemOff()
{
    const QTemporaryDir folder;
    Settings settings(folder.filePath(u"settings.json"_s));
    settings.showsNotifications.set(false);
    int shown = 0;
    Notifications notifications(settings, [&shown](const QString &, const QString &) { ++shown; });
    notifications.notify(u"Court"_s, u"Hello"_s);
    QCOMPARE(shown, 0);
}

QTEST_MAIN(NotificationsTest)

#include "tst_notifications.moc"
