// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "guide.h"
#include "ui/theme.h"

#include <QDir>
#include <QDirIterator>
#include <QFile>
#include <QFileInfo>
#include <QRegularExpression>
#include <QTemporaryDir>
#include <QTest>

#include <utility>

using namespace Qt::StringLiterals;
using namespace ao::app::stubs;

// The themes that come with the program, and the guide for those who make their own.
class ThemesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void everyThemeIsWhole_data();
    void everyThemeIsWhole();
    void theGuideKnowsWhatTheThemesUse();
    void theExamplesOfTheGuideWork_data();
    void theExamplesOfTheGuideWork();
    void theSnippetsOfTheGuideWork_data();
    void theSnippetsOfTheGuideWork();
    void theGuideHasItsPictures();
};

namespace {

// The actions, values and lists in the HTML files of a theme that the guide says nothing about.
QStringList namesTheGuideLacks(const QString &folder)
{
    static const QRegularExpression used(uR"re( (?:on-[a-z-]+|bind|model|drag)="([a-z][a-z0-9.-]*)(?:\([^"]*)?")re"_s);
    const QString text = guide();
    QStringList names;
    QDirIterator files(folder, {u"*.html"_s}, QDir::Files, QDirIterator::Subdirectories);
    while (files.hasNext()) {
        const QString html = read(files.next());
        for (const QRegularExpressionMatch &match : used.globalMatch(html)) {
            const QString name = match.captured(1);
            if (!text.contains(u'`' + name + u'`') && !text.contains(u'`' + name + u'(')) {
                names.append(name);
            }
        }
    }
    names.removeDuplicates();
    return names;
}

} // namespace

void ThemesTest::everyThemeIsWhole_data()
{
    QTest::addColumn<QString>("name");
    QTest::addColumn<QString>("subtheme");
    QTest::newRow("default") << u"default"_s << QString();
    QTest::newRow("square") << u"square"_s << QString();
    QTest::newRow("starter") << u"starter"_s << QString();
    QTest::newRow("default, OpenDyslexic") << u"default"_s << u"opendyslexic"_s;
    QTest::newRow("square, OpenDyslexic") << u"square"_s << u"opendyslexic"_s;
    QTest::newRow("starter, OpenDyslexic") << u"starter"_s << u"opendyslexic"_s;
    QTest::newRow("starter, light") << u"starter"_s << u"light"_s;
}

void ThemesTest::everyThemeIsWhole()
{
    QFETCH(QString, name);
    QFETCH(QString, subtheme);

    const auto theme = ao::ui::loadTheme(u":/themes/"_s + name, {.userStyle = {}, .subtheme = subtheme});

    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    QCOMPARE((*theme)->subtheme, subtheme);
    QVERIFY(!(*theme)->info.title.isEmpty() && !(*theme)->info.author.isEmpty());
    for (const QString &screen :
         {u"servers"_s, u"wardrobe"_s, u"courtroom"_s, u"panel"_s, u"settings"_s, u"about"_s, u"update"_s}) {
        QVERIFY2((*theme)->screen(screen) != nullptr, qPrintable(screen));
    }
    QVERIFY(QFile::exists(u":/themes/%1/README.md"_s.arg(name)));
}

void ThemesTest::theGuideKnowsWhatTheThemesUse()
{
    QCOMPARE(namesTheGuideLacks(u":/themes/default"_s).join(u' '), QString());
}

void ThemesTest::theExamplesOfTheGuideWork_data()
{
    QTest::addColumn<QString>("example");
    const QStringList examples = partsOfGuide(u"Examples"_s);
    QVERIFY(!examples.isEmpty());
    for (const QString &example : examples) {
        QTest::newRow(qPrintable(example.section(u'\n', 0, 0))) << example;
    }
}

void ThemesTest::theExamplesOfTheGuideWork()
{
    QFETCH(QString, example);
    // The log says so when a value of the CSS cannot be used.
    QTest::failOnWarning(QRegularExpression(u".*"_s));
    const QTemporaryDir folder;
    makeExample(example, folder.path());
    if (QTest::currentTestFailed()) {
        return;
    }

    const auto info = ao::ui::readThemeInfo(folder.path());
    QVERIFY2(info.has_value(), info.has_value() ? "" : qPrintable(info.error().message));
    QStringList subthemes{QString()};
    for (const ao::ui::Subtheme &subtheme : info->subthemes) {
        subthemes.append(subtheme.name);
    }
    for (const QString &subtheme : std::as_const(subthemes)) {
        const auto theme = ao::ui::loadTheme(folder.path(), {.userStyle = {}, .subtheme = subtheme});
        QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    }
    QCOMPARE(namesTheGuideLacks(folder.path()).join(u' '), QString());
}

void ThemesTest::theSnippetsOfTheGuideWork_data()
{
    QTest::addColumn<QString>("part");
    const QStringList parts = partsOfGuide(u"Layout"_s) + partsOfGuide(u"Ready-made parts"_s);
    QVERIFY(!parts.isEmpty());
    for (const QString &part : parts) {
        QTest::newRow(qPrintable(part.section(u'\n', 0, 0))) << part;
    }
}

void ThemesTest::theSnippetsOfTheGuideWork()
{
    QFETCH(QString, part);
    QTest::failOnWarning(QRegularExpression(u".*"_s));
    const QTemporaryDir folder;

    makeSnippet(part, boxesOfLayout(), folder.path());
    if (QTest::currentTestFailed()) {
        return;
    }

    const auto theme = ao::ui::loadTheme(folder.path());
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    QCOMPARE(picturesIn(part).size(), 1);
}

// The program guide_pictures draws them.
void ThemesTest::theGuideHasItsPictures()
{
    QStringList named = picturesIn(guide());
    QStringList there;
    for (const QString &file : QDir(u":/themes/default/guide"_s).entryList(QDir::Files)) {
        there.append(u"guide/"_s + file);
    }
    named.sort();
    there.sort();
    QCOMPARE(there, named);
}

QTEST_MAIN(ThemesTest)

#include "tst_themes.moc"
