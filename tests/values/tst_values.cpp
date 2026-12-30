// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "values/check.h"
#include "values/convert.h"
#include "values/savefile.h"
#include "values/search.h"
#include "values/webaddress.h"

#include <QDir>
#include <QFile>
#include <QTemporaryDir>
#include <QTest>

#include <limits>

using namespace Qt::StringLiterals;
using ao::values::Check;
using ao::values::converted;
using ao::values::fitted;
using ao::values::inRange;
using ao::values::isWebAddress;
using ao::values::isWebPage;
using ao::values::numberIn;
using ao::values::saveFile;
using ao::values::Search;

class ValuesTest : public QObject
{
    Q_OBJECT

public:
    enum class Mode {
        Quiet,
        Loud,
    };
    Q_ENUM(Mode)

private Q_SLOTS:
    void searching();
    void numbers();
    void conversion_data();
    void conversion();
    void limits_data();
    void limits();
    void ownCheck();
    void webAddresses();
    void savingFiles();
};

void ValuesTest::webAddresses()
{
    QVERIFY(isWebAddress(u"HTTP://example.org/song.opus"));
    QVERIFY(isWebAddress(u"https://example.org"));
    QVERIFY(!isWebAddress(u"http song.mp3"));
    QVERIFY(!isWebAddress(u"folder/song.mp3"));

    QVERIFY(isWebPage(QUrl(u"https://example.org"_s)));
    QVERIFY(!isWebPage(QUrl(u"https://"_s)));
    QVERIFY(!isWebPage(QUrl(u"file:///C:/a.exe"_s)));
    QVERIFY(!isWebPage(QUrl(u"steam://run/1"_s)));
    QVERIFY(!isWebPage(QUrl()));
}

void ValuesTest::savingFiles()
{
    const QTemporaryDir folder;
    const QString path = folder.filePath(u"new/folder/file.txt"_s);
    QVERIFY(saveFile(path, "first"));
    QVERIFY(saveFile(path, "second"));
    QFile file(path);
    QVERIFY(file.open(QIODevice::ReadOnly));
    QCOMPARE(file.readAll(), "second");
    // Nothing else stays there.
    QCOMPARE(QDir(folder.filePath(u"new/folder"_s)).entryList(QDir::Files), QStringList{u"file.txt"_s});

    // A file where the folder would have to be.
    const auto blocked = saveFile(path + u"/inside.txt"_s, "third");
    QVERIFY(!blocked);
    QVERIFY(!blocked.error().isEmpty());
}

void ValuesTest::conversion_data()
{
    QTest::addColumn<QVariant>("value");
    // An invalid result means that the value does not fit.
    QTest::addColumn<QVariant>("expected");
    QTest::addColumn<QMetaType>("type");

    const auto to = []<typename T>(const char *name, const QVariant &value, const T &expected) {
        QTest::newRow(name) << value << QVariant::fromValue(expected) << QMetaType::fromType<T>();
    };
    const auto refuse = [](const char *name, const QVariant &value, QMetaType type) {
        QTest::newRow(name) << value << QVariant() << type;
    };
    constexpr int number = 12;
    constexpr double fraction = 1.5;
    constexpr double tooLarge = 1e300;

    to("bool", true, true);
    to("bool from text", u"false"_s, false);
    refuse("bool from other text", u"maybe"_s, QMetaType::fromType<bool>());
    refuse("bool from nothing", QVariant(), QMetaType::fromType<bool>());
    to("int from a JSON number", static_cast<qlonglong>(number), number);
    to("int from text", u"12"_s, number);
    refuse("int from a fraction", fraction, QMetaType::fromType<int>());
    refuse("int from a large number", tooLarge, QMetaType::fromType<int>());
    refuse("int from a word", u"loud"_s, QMetaType::fromType<int>());
    refuse("int from a bool", true, QMetaType::fromType<int>());
    refuse("int from empty text", QString(), QMetaType::fromType<int>());
    to("double from text", u"1.5"_s, fraction);
    refuse("double from infinity", std::numeric_limits<double>::infinity(), QMetaType::fromType<double>());
    to("text from a number", number, u"12"_s);
    refuse("text from a list", QStringList{u"a"_s}, QMetaType::fromType<QString>());
    refuse("text from null", QVariant::fromValue(nullptr), QMetaType::fromType<QString>());
    to("texts from a JSON list", QVariantList{u"a"_s, u"b"_s}, QStringList{u"a"_s, u"b"_s});
    refuse("texts from a mixed list", QVariantList{u"a"_s, number}, QMetaType::fromType<QStringList>());
    to("enum from its name", u"Loud"_s, Mode::Loud);
    refuse("enum from another name", u"loudest"_s, QMetaType::fromType<Mode>());
    refuse("enum from empty text", QString(), QMetaType::fromType<Mode>());
    refuse("enum from a number", 1, QMetaType::fromType<Mode>());
}

void ValuesTest::conversion()
{
    QFETCH(QVariant, value);
    QFETCH(QVariant, expected);
    QFETCH(QMetaType, type);

    const auto result = converted(value, type);

    QCOMPARE(result.has_value(), expected.isValid());
    if (result) {
        QCOMPARE(*result, expected);
        QCOMPARE(result->metaType(), type);
    }
}

void ValuesTest::limits_data()
{
    QTest::addColumn<double>("value");
    QTest::addColumn<double>("low");
    QTest::addColumn<double>("high");
    QTest::addColumn<double>("both");

    // From 0, up to 100, and between the two.
    QTest::newRow("inside") << 50.0 << 50.0 << 50.0 << 50.0;
    QTest::newRow("below") << -5.0 << 0.0 << -5.0 << 0.0;
    QTest::newRow("above") << 500.0 << 500.0 << 100.0 << 100.0;
}

void ValuesTest::limits()
{
    QFETCH(double, value);
    QFETCH(double, low);
    QFETCH(double, high);
    QFETCH(double, both);
    constexpr double most = 100;
    constexpr Check notBelow{.smallest = 0, .largest = {}};
    constexpr Check notAbove{.smallest = {}, .largest = most};
    const auto fit = [value](const Check &check) { return fitted(value, QMetaType::fromType<int>(), check); };

    QCOMPARE(fit(notBelow).value().toDouble(), low);
    QCOMPARE(fit(notAbove).value().toDouble(), high);
    QCOMPARE(fit(inRange(0, most)).value().toDouble(), both);
    // Too large for an int, but the limit is not.
    QCOMPARE(fitted(1e300, QMetaType::fromType<int>(), notAbove).value().toDouble(), most);
    QVERIFY(!fitted(u"loud"_s, QMetaType::fromType<int>(), notAbove).has_value());
}

void ValuesTest::ownCheck()
{
    constexpr Check notEmpty{
        .smallest = {}, .largest = {}, .accepts = [](const QVariant &value) { return !value.toString().isEmpty(); }};

    QVERIFY(fitted(u"a"_s, QMetaType::fromType<QString>(), notEmpty).has_value());
    QVERIFY(!fitted(QString(), QMetaType::fromType<QString>(), notEmpty).has_value());
}

void ValuesTest::searching()
{
    const QString name = u"Phoenix Wright"_s;
    QVERIFY(Search(u" wright  PHOENIX "_s).finds(name));
    QVERIFY(Search(u"oeni"_s).finds(name));
    QVERIFY(!Search(u"phoenix edgeworth"_s).finds(name));
    QVERIFY(Search(u" phoenix  w"_s).isStartOf(name));
    QVERIFY(!Search(u"wright"_s).isStartOf(name));
    QVERIFY(Search(u"  "_s).isEmpty());
    QVERIFY(Search(u"  "_s).finds(name));
}

void ValuesTest::numbers()
{
    QCOMPARE(numberIn(u"12"_s), 12);
    QCOMPARE(numberIn(u" -3 "_s), -3);
    QVERIFY(!numberIn(QString()));
    QVERIFY(!numberIn(u"3a"_s));
    QVERIFY(!numberIn(u"1.5"_s));
}

QTEST_GUILESS_MAIN(ValuesTest)
#include "tst_values.moc"
