#include "config/settings.h"

#include <QDir>
#include <QFile>
#include <QJsonDocument>
#include <QRegularExpression>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::network::ProxySettings;

namespace {

template<typename Setting, typename Value>
concept CanSet = requires(Setting &setting, const Value &value) { setting.set(value); };

// What the compiler has to refuse.
static_assert(CanSet<Settings::Setting<ProxyMode>, ProxyMode>);
static_assert(!CanSet<Settings::Setting<ProxyMode>, QString>);
static_assert(!CanSet<Settings::Setting<QString>, const char *>);
static_assert(!CanSet<Settings::Setting<bool>, int>);

} // namespace

class SettingsTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();

    void untouchedSettingsHaveTheirDefault();
    void changesOutliveTheProgram();
    void onlyChangesAreSaved();
    void manyChangesAreSavedByThemselves();
    void savingLeavesTheGuiThreadAlone();
    void changesAreAnnouncedOnce();
    void keysWorkAsInQSettings();
    void settingsOfOtherVersionsStay();
    void aValueInPlaceOfAGroupStays();
    void changesOfAnotherProgramStay();
    void anUnusableValueIsTheDefault_data();
    void anUnusableValueIsTheDefault();
    void anEmptyFileIsNotDamaged();
    void aDamagedFileIsKept();

private:
    void write(const QByteArray &content) const;
    [[nodiscard]] QByteArray saved() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    QString m_file;
};

void SettingsTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_file = m_folder->filePath(u"settings.json"_s);
}

void SettingsTest::write(const QByteArray &content) const
{
    QFile file(m_file);
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(content), content.size());
}

QByteArray SettingsTest::saved() const
{
    QFile file(m_file);
    return file.open(QIODevice::ReadOnly) ? QJsonDocument::fromJson(file.readAll()).toJson(QJsonDocument::Compact)
                                          : QByteArray();
}

void SettingsTest::untouchedSettingsHaveTheirDefault()
{
    const Settings settings(m_file);

    QCOMPARE(settings.proxyMode(), ProxyMode::System);
    QCOMPARE(settings.proxyAddress(), QString());
    QVERIFY(settings.proxy() == ProxySettings());
}

void SettingsTest::changesOutliveTheProgram()
{
    const ProxySettings proxy{
        .mode = ProxyMode::Manual, .address = u"http://käse.example:8080"_s, .bypass = u"localhost, .lan"_s};
    {
        Settings settings(m_file);
        settings.proxyMode.set(proxy.mode);
        settings.proxyAddress.set(proxy.address);
        settings.proxyBypass.set(proxy.bypass);
        QVERIFY(settings.proxy() == proxy);
    }

    QVERIFY(Settings(m_file).proxy() == proxy);
}

void SettingsTest::onlyChangesAreSaved()
{
    {
        Settings settings(m_file);
        settings.proxyMode.set(ProxyMode::Direct);
        settings.proxyAddress.set(u"a"_s);
        settings.proxyAddress.set(QString());
    }

    QCOMPARE(saved(), R"({"network":{"proxy":{"mode":"Direct"}}})");
}

void SettingsTest::manyChangesAreSavedByThemselves()
{
    Settings settings(m_file);
    constexpr int steps = 50;

    for (int i = 0; i <= steps; ++i) {
        settings.proxyAddress.set(QString::number(i));
    }

    QTRY_COMPARE(saved(), R"({"network":{"proxy":{"address":"50"}}})");
    // Saving once must not be the end of it.
    settings.proxyAddress.set(u"51"_s);
    QTRY_COMPARE(saved(), R"({"network":{"proxy":{"address":"51"}}})");
}

void SettingsTest::savingLeavesTheGuiThreadAlone()
{
    Settings settings(m_file);
    settings.proxyMode.set(ProxyMode::Direct);

    // QSettings on its own would save as soon as events are handled.
    QCoreApplication::processEvents();

    QVERIFY(!QFile::exists(m_file));
}

void SettingsTest::changesAreAnnouncedOnce()
{
    Settings settings(m_file);
    const QSignalSpy changes(&settings, &Settings::valueChanged);

    settings.proxyMode.set(ProxyMode::Direct);
    settings.proxyMode.set(ProxyMode::Direct);
    settings.proxyAddress.set(QString());

    QCOMPARE(changes.size(), 1);
    QCOMPARE(changes.constFirst().constFirst().toString(), settings.proxyMode.key());
}

// Pages only know the keys, and everything in them is text.
void SettingsTest::keysWorkAsInQSettings()
{
    Settings settings(m_file);

    settings.setValue(u"network/proxy/mode"_s, u"Manual"_s);
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"cannot be"_s));
    settings.setValue(u"network/proxy/mode"_s, u"Fastest"_s);
    QCOMPARE(settings.proxyMode(), ProxyMode::Manual);
    QCOMPARE(settings.value(u"network/proxy/mode"_s).toString(), u"Manual"_s);
    QCOMPARE(settings.value(u"network/proxy/address"_s), QVariant(QString()));

    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"no setting"_s));
    QVERIFY(!settings.value(u"network/prxy"_s).isValid());
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"cannot be"_s));
    settings.setValue(u"network/prxy"_s, 1);
}

void SettingsTest::settingsOfOtherVersionsStay()
{
    write(R"({"empty":{},"future":{"a":[1,{"b":null}],"big":9007199254740991,"x":1.5},"network":{"other":true}})");
    {
        Settings settings(m_file);
        settings.proxyMode.set(ProxyMode::Direct);
    }

    QCOMPARE(saved(),
             R"({"empty":{},"future":{"a":[1,{"b":null}],"big":9007199254740991,"x":1.5},)"
             R"("network":{"other":true,"proxy":{"mode":"Direct"}}})");
}

void SettingsTest::aValueInPlaceOfAGroupStays()
{
    write(R"({"network":7})");
    {
        Settings settings(m_file);
        settings.proxyMode.set(ProxyMode::Direct);
    }

    QCOMPARE(saved(), R"({"network":7,"network/proxy/mode":"Direct"})");
    QCOMPARE(Settings(m_file).proxyMode(), ProxyMode::Direct);
}

// Several windows of AsyncAO can run at once.
void SettingsTest::changesOfAnotherProgramStay()
{
    Settings settings(m_file);
    settings.proxyMode.set(ProxyMode::Direct);
    write(R"({"network":{"proxy":{"bypass":".lan"}}})");

    QTRY_COMPARE(saved(), R"({"network":{"proxy":{"bypass":".lan","mode":"Direct"}}})");
}

void SettingsTest::anUnusableValueIsTheDefault_data()
{
    QTest::addColumn<QByteArray>("value");

    QTest::newRow("other name") << QByteArray(R"("Fastest")");
    QTest::newRow("number") << QByteArray("1");
    QTest::newRow("list") << QByteArray(R"(["Direct"])");
    QTest::newRow("nothing") << QByteArray("null");
}

void SettingsTest::anUnusableValueIsTheDefault()
{
    QFETCH(QByteArray, value);
    write(R"({"network":{"proxy":{"address":"a","mode":)" + value + "}}}");
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"network/proxy/mode"_s));
    const Settings settings(m_file);

    QCOMPARE(settings.proxyMode(), ProxyMode::System);
    QCOMPARE(settings.proxyAddress(), u"a"_s);
}

void SettingsTest::anEmptyFileIsNotDamaged()
{
    write({});
    const Settings settings(m_file);

    QCOMPARE(settings.proxyMode(), ProxyMode::System);
    QCOMPARE(QDir(m_folder->path()).entryList(QDir::Files), QStringList{u"settings.json"_s});
}

void SettingsTest::aDamagedFileIsKept()
{
    const QByteArray damaged = R"({"network":)";
    for (int i = 0; i < 2; ++i) {
        write(damaged);
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"cannot be read"_s));
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"damaged"_s));
        Settings settings(m_file);
        QCOMPARE(settings.proxyMode(), ProxyMode::System);
        settings.proxyMode.set(ProxyMode::Direct);
    }

    QCOMPARE(saved(), R"({"network":{"proxy":{"mode":"Direct"}}})");
    const QDir folder(m_folder->path());
    const QStringList backups = folder.entryList({u"settings.json.broken*"_s});
    QCOMPARE(backups.size(), 2);
    for (const QString &name : backups) {
        QFile backup(folder.filePath(name));
        QVERIFY(backup.open(QIODevice::ReadOnly));
        QCOMPARE(backup.readAll(), damaged);
    }
}

QTEST_GUILESS_MAIN(SettingsTest)
#include "tst_settings.moc"
