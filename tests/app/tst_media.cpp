// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/media.h"
#include "app/packages.h"
#include "stubs.h"

#include <QDir>
#include <QFile>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Media;
using ao::app::packagesIn;
using ao::app::stubs::PasswordStub;
using ao::app::stubs::WebStub;
using ao::config::Settings;
using ao::media::Group;
using ao::media::MediaResult;
using ao::network::ProxyMode;
using ao::passwords::PasswordStore;

class MediaTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void packagesFollowTheirSortingFile();
    void theSettingsDecideWhereItSearches();
    void extraHostsHaveWhatTheServerLacks();

private:
    void write(const QString &file, const QByteArray &bytes) const;
    // What it finds under that name, or "-".
    [[nodiscard]] QByteArray find(const QString &name);

    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
    std::unique_ptr<PasswordStore> m_passwords;
    std::unique_ptr<WebStub> m_web;
    std::unique_ptr<Media> m_media;
};

void MediaTest::init()
{
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    m_settings->proxyMode.set(ProxyMode::Direct);
    m_passwords = std::make_unique<PasswordStore>(std::make_unique<PasswordStub>());
    m_web = std::make_unique<WebStub>();
    QVERIFY(m_web->isListening());
    m_web->answerWith({{.status = "404 Not Found", .body = {}}});
    m_media = std::make_unique<Media>(*m_settings, *m_passwords, ao::media::MediaOptions(),
                                      m_folder->filePath(u"packages"_s));
}

void MediaTest::cleanup()
{
    m_media.reset();
    m_web.reset();
    m_passwords.reset();
    m_settings.reset();
}

void MediaTest::write(const QString &file, const QByteArray &bytes) const
{
    const QString path = m_folder->filePath(file);
    QVERIFY(QDir().mkpath(QFileInfo(path).path()));
    QFile target(path);
    QVERIFY(target.open(QIODevice::WriteOnly));
    QCOMPARE(target.write(bytes), bytes.size());
}

QByteArray MediaTest::find(const QString &name)
{
    const QUrl address(u"http://127.0.0.1:%1/base/%2"_s.arg(m_web->port()).arg(name));
    QFuture<MediaResult> found = m_media->manager().get({.name = address});
    const MediaResult result = QTest::qWaitFor([&found] { return found.isFinished(); }) && found.resultCount() > 0
        ? found.result()
        : MediaResult(std::unexpect);
    return result ? result->bytes : "-"_ba;
}

void MediaTest::packagesFollowTheirSortingFile()
{
    for (const auto *file : {"packages/b/x", "packages/a/x", "packages/c/x", "packages/d/x"}) {
        write(QString::fromLatin1(file), "x");
    }
    const QDir packages(m_folder->filePath(u"packages"_s));
    const auto names = [&packages] {
        QStringList names;
        const QStringList paths = packagesIn(packages.path());
        for (const QString &path : paths) {
            names.append(packages.relativeFilePath(path));
        }
        return names.join(u' ');
    };
    QCOMPARE(names(), u"a b c d"_s);

    write(u"packages/sorting.txt"_s, "# mine\r\n c \r\n\r\nmissing\r\nb\r\nc\r\n");
    QCOMPARE(names(), u"c b a d"_s);
    QCOMPARE(packagesIn(m_folder->filePath(u"nowhere"_s)), QStringList());
}

void MediaTest::theSettingsDecideWhereItSearches()
{
    write(u"mine/one.txt"_s, "own");
    m_web->serve(u"/base/one.txt"_s, "web");
    m_web->serve(u"/base/two.txt"_s, "web two");
    m_media->useServer(QUrl(u"http://127.0.0.1:%1/base/"_s.arg(m_web->port())), u"Court"_s);
    m_settings->mediaFolders.set(QStringList{m_folder->filePath(u"mine"_s)});

    QCOMPARE(find(u"one.txt"_s), "own");
    QCOMPARE(find(u"two.txt"_s), "web two");

    m_settings->mediaUsesFolders.set(false);
    QCOMPARE(find(u"one.txt"_s), "web");

    m_settings->mediaUsesFolders.set(true);
    m_settings->mediaUsesWeb.set(false);
    m_web->serve(u"/base/three.txt"_s, "web three");
    QCOMPARE(find(u"three.txt"_s), "-");
}

void MediaTest::extraHostsHaveWhatTheServerLacks()
{
    const QString address = u"http://127.0.0.1:%1/"_s.arg(m_web->port());
    m_web->serve(u"/base/one.txt"_s, "server");
    m_web->serve(u"/copy/one.txt"_s, "copy");
    m_web->serve(u"/copy/two.txt"_s, "copy two");
    m_web->serve(u"/late/three.txt"_s, "late");
    const auto use = [&](const QStringList &hosts) {
        m_settings->extraHosts.set(
            QVariantMap{{address + u"base/"_s, hosts}, {u"http://elsewhere/"_s, QStringList{address}}});
    };
    use({address + u"copy/"_s});
    m_media->useServer(QUrl(address + u"base/"_s), u"Court"_s);

    QCOMPARE(find(u"one.txt"_s), "server");
    QCOMPARE(find(u"two.txt"_s), "copy two");
    QCOMPARE(find(u"three.txt"_s), "-");
    // Works at once for a server that is joined.
    use({address + u"copy/"_s, address + u"late/"_s});
    QCOMPARE(find(u"three.txt"_s), "late");
}

QTEST_GUILESS_MAIN(MediaTest)
#include "tst_media.moc"
