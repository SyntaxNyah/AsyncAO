// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/userstyle.h"

#include <QFile>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::UserStyle;
using ao::app::withSavedVariables;

class UserStyleTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void whatThePlayerWroteStays();
    void whatIsDoneTwiceChangesNothing();
    void aBlockThatIsBrokenIsLeftAlone();
    void itIsSavedWhenItGoes();
};

void UserStyleTest::whatThePlayerWroteStays()
{
    const QString own = u".chatbox { opacity: 0.5; }"_s;
    const QString first = withSavedVariables(own, {{u"--b"_s, u"2vw"_s}, {u"--a"_s, u"1vh"_s}});
    QVERIFY(first.startsWith(own + u'\n'));
    QVERIFY(first.contains(u":root {\n  --a: 1vh;\n  --b: 2vw;\n}\n"));

    // Other sizes stay, also when an editor has changed the line ends and more was written below.
    QString edited = first + u"#log { color: red; }\n"_s;
    edited.replace(u"\n"_s, u"\r\n"_s);
    const QString second = withSavedVariables(edited, {{u"--b"_s, u"3vw"_s}});
    QCOMPARE(second.count(u":root"), 1);
    QVERIFY(second.contains(u"--a: 1vh;") && second.contains(u"--b: 3vw;") && !second.contains(u"2vw"));
    QVERIFY(second.contains(own) && second.contains(u"#log { color: red; }"));

    const QString none = withSavedVariables(second, {{u"--a"_s, QString()}, {u"--b"_s, QString()}});
    QVERIFY(!none.contains(u":root") && !none.contains(u"AsyncAO"));
    QVERIFY(none.contains(own) && none.contains(u"#log"));
}

void UserStyleTest::whatIsDoneTwiceChangesNothing()
{
    const QHash<QString, QString> sizes{{u"--a"_s, u"1vh"_s}};
    const QString once = withSavedVariables(u"p { color: red; }"_s, sizes);
    QCOMPARE(withSavedVariables(once, sizes), once);
    QCOMPARE(withSavedVariables({}, {}), QString());
}

void UserStyleTest::aBlockThatIsBrokenIsLeftAlone()
{
    // Its end is gone, so nobody knows what belongs to it.
    QString broken = withSavedVariables({}, {{u"--a"_s, u"1vh"_s}});
    broken.truncate(broken.indexOf(u"/* The end"));
    const QString saved = withSavedVariables(broken, {{u"--b"_s, u"2vh"_s}});
    QVERIFY(saved.startsWith(broken));
    QVERIFY(saved.contains(u"--b: 2vh;"));
}

void UserStyleTest::itIsSavedWhenItGoes()
{
    const QTemporaryDir folder;
    const QString path = folder.filePath(u"themes/night/user.css"_s);
    {
        UserStyle style(path);
        style.setVariable(u"--side-width"_s, u"30.00vw"_s);
        QCOMPARE(style.changes().value(u"--side-width"_s), u"30.00vw"_s);
        QVERIFY(!QFile::exists(path));
    }
    QFile file(path);
    QVERIFY(file.open(QIODevice::ReadOnly));
    QVERIFY(file.readAll().contains("--side-width: 30.00vw;"));
}

QTEST_GUILESS_MAIN(UserStyleTest)
#include "tst_userstyle.moc"
