#include "app/opt/all.h"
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
using ao::config::haveDifferentNames;
using ao::config::Setting;
using ao::config::Settings;
using ao::network::ProxyMode;
using ao::network::ProxySettings;

namespace {

constexpr int defaultVolume = 80;
constexpr Setting<int> volume{"audio.volume"_L1, [] { return defaultVolume; }};
constexpr Setting<bool> isMuted{"audio.isMuted"_L1};
constexpr Setting<QStringList> favourites{"servers.favourites"_L1};

template<typename T, typename Value>
concept CanSet
    = requires(Settings &settings, const Setting<T> &setting, const Value &value) { settings.set(setting, value); };

// What the compiler has to refuse.
static_assert(CanSet<int, int>);
static_assert(!CanSet<int, double>);
static_assert(!CanSet<bool, int>);
static_assert(!CanSet<ProxySettings, QString>);
static_assert(haveDifferentNames(volume, isMuted, favourites));
static_assert(!haveDifferentNames(volume, isMuted, Setting<bool>("audio.volume"_L1)));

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
    void changesAreAnnouncedOnce();
    void settingsOfOtherVersionsStay();
    void anUnreadableValueIsTheDefault_data();
    void anUnreadableValueIsTheDefault();
    void aDamagedFileIsKept();
    void everyProxySettingIsKept_data();
    void everyProxySettingIsKept();

private:
    void write(const QByteArray &content);
    [[nodiscard]] QByteArray saved() const;

    std::unique_ptr<QTemporaryDir> m_folder;
    QString m_file;
};

void SettingsTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_file = m_folder->filePath(u"settings.json"_s);
}

void SettingsTest::write(const QByteArray &content)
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

    QCOMPARE(settings.get(volume), defaultVolume);
    QCOMPARE(settings.get(isMuted), false);
    QCOMPARE(settings.get(favourites), QStringList());
}

void SettingsTest::changesOutliveTheProgram()
{
    constexpr int loud = 100;
    const QStringList servers{u"wss://example.com"_s, u"ws://käse.example"_s};
    {
        Settings settings(m_file);
        settings.set(volume, loud);
        settings.set(isMuted, true);
        settings.set(favourites, servers);
        QCOMPARE(settings.get(volume), loud);
    }

    const Settings settings(m_file);

    QCOMPARE(settings.get(volume), loud);
    QCOMPARE(settings.get(isMuted), true);
    QCOMPARE(settings.get(favourites), servers);
}

void SettingsTest::onlyChangesAreSaved()
{
    constexpr int loud = 100;
    {
        Settings settings(m_file);
        settings.set(volume, loud);
        settings.set(isMuted, true);
        settings.set(volume, defaultVolume);
    }

    QCOMPARE(saved(), R"({"audio.isMuted":true})");
}

void SettingsTest::manyChangesAreSavedByThemselves()
{
    Settings settings(m_file);
    constexpr int steps = 50;

    for (int i = 0; i <= steps; ++i) {
        settings.set(volume, i);
    }

    QVERIFY(!QFile::exists(m_file));
    QTRY_COMPARE(saved(), R"({"audio.volume":50})");
}

void SettingsTest::changesAreAnnouncedOnce()
{
    Settings settings(m_file);
    const QSignalSpy changes(&settings, &Settings::changed);

    settings.set(isMuted, true);
    settings.set(isMuted, true);
    settings.set(volume, defaultVolume);

    QCOMPARE(changes.size(), 1);
    QCOMPARE(changes.constFirst().constFirst().value<QLatin1StringView>(), isMuted.name());
}

void SettingsTest::settingsOfOtherVersionsStay()
{
    write(R"({"future.setting":{"a":[1,2]}})");
    {
        Settings settings(m_file);
        settings.set(isMuted, true);
    }

    QCOMPARE(saved(), R"({"audio.isMuted":true,"future.setting":{"a":[1,2]}})");
}

void SettingsTest::anUnreadableValueIsTheDefault_data()
{
    QTest::addColumn<QByteArray>("value");

    QTest::newRow("text") << QByteArray(R"("loud")");
    QTest::newRow("fraction") << QByteArray("1.5");
    QTest::newRow("too large") << QByteArray("1e300");
    QTest::newRow("nothing") << QByteArray("null");
}

void SettingsTest::anUnreadableValueIsTheDefault()
{
    QFETCH(QByteArray, value);
    write(R"({"audio.isMuted":true,"audio.volume":)" + value + "}");
    QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"audio.volume"_s));
    const Settings settings(m_file);

    QCOMPARE(settings.get(volume), defaultVolume);
    QCOMPARE(settings.get(isMuted), true);
}

void SettingsTest::aDamagedFileIsKept()
{
    const QByteArray damaged = R"({"audio.volume":)";
    for (int i = 0; i < 2; ++i) {
        write(damaged);
        QTest::ignoreMessage(QtWarningMsg, QRegularExpression(u"damaged"_s));
        Settings settings(m_file);
        QCOMPARE(settings.get(volume), defaultVolume);
        settings.set(isMuted, true);
    }

    QCOMPARE(saved(), R"({"audio.isMuted":true})");
    const QDir folder(m_folder->path());
    const QStringList backups = folder.entryList({u"settings.json.broken*"_s});
    QCOMPARE(backups.size(), 2);
    for (const QString &name : backups) {
        QFile backup(folder.filePath(name));
        QVERIFY(backup.open(QIODevice::ReadOnly));
        QCOMPARE(backup.readAll(), damaged);
    }
}

void SettingsTest::everyProxySettingIsKept_data()
{
    QTest::addColumn<ProxySettings>("proxy");

    QTest::newRow("direct") << ProxySettings{.mode = ProxyMode::Direct, .address = {}, .bypass = {}};
    QTest::newRow("manual") << ProxySettings{
        .mode = ProxyMode::Manual, .address = u"http://proxy.example:8080"_s, .bypass = u"localhost, .lan"_s};
}

void SettingsTest::everyProxySettingIsKept()
{
    QFETCH(ProxySettings, proxy);
    {
        Settings settings(m_file);
        QCOMPARE(settings.get(ao::opt::networkProxy).mode, ProxyMode::System);
        settings.set(ao::opt::networkProxy, proxy);
    }

    QVERIFY(Settings(m_file).get(ao::opt::networkProxy) == proxy);
}

QTEST_GUILESS_MAIN(SettingsTest)
#include "tst_settings.moc"
