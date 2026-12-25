#include "app/fonts.h"
#include "config/settings.h"

#include <QDir>
#include <QFile>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::Fonts;
using ao::config::Settings;

namespace {

const QString family = u"OpenDyslexic"_s;

} // namespace

class PlayerFontsTest : public QObject
{
    Q_OBJECT

public:
    static void initMain() { qputenv("QT_QPA_PLATFORM", "offscreen"); }

private Q_SLOTS:
    void filesAreFoundInAllPlaces_data();
    void filesAreFoundInAllPlaces();
    void whatIsNoFontIsPassedOver();
    void theChoiceIsForTheTheme();

private:
    static void putFont(const QString &folder);
};

void PlayerFontsTest::putFont(const QString &folder)
{
    QVERIFY(QDir().mkpath(folder));
    QVERIFY(QFile::copy(QStringLiteral(FONTS_FOLDER "/OpenDyslexic-Regular.otf"), folder + u"/a.otf"_s));
}

void PlayerFontsTest::filesAreFoundInAllPlaces_data()
{
    QTest::addColumn<QString>("place");
    QTest::newRow("next to the program") << u"fonts"_s;
    QTest::newRow("in a folder inside") << u"fonts/more"_s;
    QTest::newRow("in a package") << u"packages/one/fonts"_s;
    QTest::newRow("in a folder of the player") << u"mine/fonts"_s;
}

void PlayerFontsTest::filesAreFoundInAllPlaces()
{
    QFETCH(const QString, place);
    const QTemporaryDir folder;
    putFont(folder.filePath(place));
    Settings settings(folder.filePath(u"settings.json"_s));
    Fonts fonts(settings, folder.filePath(u"fonts"_s), folder.filePath(u"packages"_s));
    const QSignalSpy changed(&fonts, &Fonts::changed);
    // Also one that is added later.
    settings.mediaFolders.set(QStringList{folder.filePath(u"mine"_s)});
    QTRY_COMPARE(fonts.own(), QStringList{family});
    QCOMPARE(changed.size(), 1);
    QVERIFY(!fonts.ofSystem().contains(family));
}

void PlayerFontsTest::whatIsNoFontIsPassedOver()
{
    const QTemporaryDir folder;
    putFont(folder.filePath(u"fonts"_s));
    QFile broken(folder.filePath(u"fonts/0.ttf"_s));
    QVERIFY(broken.open(QIODevice::WriteOnly));
    broken.write("no font");
    broken.close();
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"0.ttf is not a font"_s));
    Settings settings(folder.filePath(u"settings.json"_s));
    const Fonts fonts(settings, folder.filePath(u"fonts"_s), {});
    QTRY_COMPARE(fonts.own(), QStringList{family});
}

void PlayerFontsTest::theChoiceIsForTheTheme()
{
    const QTemporaryDir folder;
    Settings settings(folder.filePath(u"settings.json"_s));
    const Fonts fonts(settings, {}, {});
    const QHash<QString, QString> usual = fonts.variables();
    for (const QString &value : usual) {
        QCOMPARE(value, QString());
    }
    const QSignalSpy changed(&fonts, &Fonts::changed);
    settings.messageFont.set(family);
    settings.logSize.set(150);
    QCOMPARE(changed.size(), 2);
    QCOMPARE(fonts.variables().value(u"--own-message-font"_s), u"\"OpenDyslexic\""_s);
    QCOMPARE(fonts.variables().value(u"--own-log-size"_s), u"1.5"_s);
    // A name that would end the quotes of the style sheet is not used.
    settings.messageFont.set(u"a\"; color: red"_s);
    QCOMPARE(fonts.variables().value(u"--own-message-font"_s), QString());
}

QTEST_MAIN(PlayerFontsTest)
#include "tst_playerfonts.moc"
