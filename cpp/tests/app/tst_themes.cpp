#include "ui/theme.h"

#include <QDirIterator>
#include <QFile>
#include <QRegularExpression>
#include <QSet>
#include <QTest>

using namespace Qt::StringLiterals;

// The themes that come with the program, and the guide for those who make their own.
class ThemesTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void everyThemeIsWhole_data();
    void everyThemeIsWhole();
    void theGuideKnowsWhatTheThemesUse();
};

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
    QFile guideFile(u":/themes/default/README.md"_s);
    QVERIFY(guideFile.open(QIODevice::ReadOnly));
    const QString guide = QString::fromUtf8(guideFile.readAll());

    static const QRegularExpression used(uR"re( (?:on-[a-z-]+|bind|model|drag)="([a-z][a-z0-9.-]*)(?:\([^"]*)?")re"_s);
    QSet<QString> unknown;
    QDirIterator files(u":/themes/default"_s, {u"*.html"_s}, QDir::Files, QDirIterator::Subdirectories);
    while (files.hasNext()) {
        QFile file(files.next());
        QVERIFY(file.open(QIODevice::ReadOnly));
        const QString text = QString::fromUtf8(file.readAll());
        for (const QRegularExpressionMatch &match : used.globalMatch(text)) {
            const QString name = match.captured(1);
            if (!guide.contains(u'`' + name + u'`') && !guide.contains(u'`' + name + u'(')) {
                unknown.insert(name);
            }
        }
    }
    QCOMPARE(QStringList(unknown.cbegin(), unknown.cend()).join(u' '), QString());
}

QTEST_MAIN(ThemesTest)

#include "tst_themes.moc"
