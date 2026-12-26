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
};

namespace {

QString read(const QString &path)
{
    QFile file(path);
    return file.open(QIODevice::ReadOnly) ? QString::fromUtf8(file.readAll()) : QString();
}

QString guide()
{
    return read(u":/themes/default/README.md"_s);
}

bool write(const QString &path, const QString &text)
{
    QFile file(path);
    return QDir().mkpath(QFileInfo(path).path()) && file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) != -1;
}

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

// Does what an example says with the files of a theme: a block is a whole file, or belongs under or in place of a line.
void applyExample(const QString &example, const QString &folder)
{
    static const QRegularExpression block(
        uR"re(^`([^`\n]+)`(?:, (under|in place of) `([^`\n]+)`)?:[^\n]*\n\n```\w+\n(.*?)^```$)re"_s,
        QRegularExpression::MultilineOption | QRegularExpression::DotMatchesEverythingOption);
    int count = 0;
    for (const QRegularExpressionMatch &match : block.globalMatch(example)) {
        ++count;
        const QString path = folder + u'/' + match.captured(1);
        const QString place = match.captured(2);
        const QString line = match.captured(3);
        QString text = match.captured(4);
        if (!place.isEmpty()) {
            QString file = read(path);
            QVERIFY2(file.count(line) == 1, qPrintable(line));
            text = file.replace(line, place == u"under"_s ? line + u'\n' + text : text);
        }
        QVERIFY2(write(path, text), qPrintable(path));
    }
    QCOMPARE(count, example.count(u"\n```\n"_s));
    QVERIFY(count > 0);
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
    const QString text = guide();
    const qsizetype start = text.indexOf(u"\n## Examples\n"_s);
    const QStringList examples
        = text.sliced(start, text.indexOf(u"\n## "_s, start + 1) - start).split(u"\n### Example: "_s).sliced(1);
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
    if (!example.contains(u"\n`layout.html`:"_s)) {
        QDirIterator files(u":/themes/starter"_s, QDir::Files, QDirIterator::Subdirectories);
        while (files.hasNext()) {
            const QString file = files.next();
            const QString copy = folder.filePath(file.sliced(u":/themes/starter/"_s.size()));
            QVERIFY(QDir().mkpath(QFileInfo(copy).path()) && QFile::copy(file, copy));
            QVERIFY(QFile::setPermissions(copy, QFile::ReadOwner | QFile::WriteOwner));
        }
    }

    applyExample(example, folder.path());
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

QTEST_MAIN(ThemesTest)

#include "tst_themes.moc"
