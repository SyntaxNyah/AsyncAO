// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "passwords/passwordstore.h"

#include <QSignalSpy>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::passwords::BackendStatus;
using ao::passwords::PasswordBackend;
using ao::passwords::PasswordStore;
using Storage = PasswordStore::Storage;

namespace {

const QString proxyKey = u"proxy"_s;
const QString secret = u"hunter2"_s;

// Keeps every call until the test answers it, so that an answer can come late or in any order.
class FakeBackend final : public PasswordBackend
{
public:
    enum class Kind {
        Read,
        Write,
        Remove,
    };
    struct Call
    {
        Kind kind;
        QString key;
        QString password;
        Answer answer;
    };

    explicit FakeBackend(std::shared_ptr<void> alive = {}) : m_alive(std::move(alive)) { }

    void read(const QString &key, Answer answer) override
    {
        m_calls.append({.kind = Kind::Read, .key = key, .password = {}, .answer = std::move(answer)});
    }
    void write(const QString &key, const QString &password, Answer answer) override
    {
        m_calls.append({.kind = Kind::Write, .key = key, .password = password, .answer = std::move(answer)});
    }
    void remove(const QString &key, Answer answer) override
    {
        m_calls.append({.kind = Kind::Remove, .key = key, .password = {}, .answer = std::move(answer)});
    }

    [[nodiscard]] qsizetype callCount() const { return m_calls.size(); }
    [[nodiscard]] const Call &call(qsizetype index) const { return m_calls.at(index); }
    void answer(qsizetype index, BackendStatus status, const QString &password = {}) const
    {
        m_calls.at(index).answer(status, password);
    }

private:
    QList<Call> m_calls;
    std::shared_ptr<void> m_alive; // lets a test see when the backend is gone
};

struct Fixture
{
    FakeBackend *backend = new FakeBackend;
    PasswordStore store{std::unique_ptr<PasswordBackend>(backend)};
};

QtMessageHandler previousHandler = nullptr;
Q_GLOBAL_STATIC(QStringList, loggedMessages)

void collectMessage(QtMsgType, const QMessageLogContext &, const QString &message)
{
    loggedMessages->append(message);
}

} // namespace

class PasswordStoreTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void readAnswers_data();
    void readAnswers();
    void readAsksOnce();
    void unreadKeyIsEmptyAndStored();
    void setWrites();
    void emptyPasswordRemoves();
    void writeOutcome_data();
    void writeOutcome();
    void failedWriteIsRetriedBySettingAgain();
    void quickSetsWriteOnlyTheLatest();
    void setWhileWritingKeepsKeysApart();
    void setWinsOverALateRead();
    void changedOnlyWhenSomethingChanged();
    void destroyedWhileJobsRun();
    void passwordIsNeverLogged();
};

void PasswordStoreTest::readAnswers_data()
{
    QTest::addColumn<BackendStatus>("status");
    QTest::addColumn<QString>("answered");
    QTest::addColumn<QString>("password");
    QTest::addColumn<Storage>("storage");

    QTest::newRow("found") << BackendStatus::Done << secret << secret << Storage::Stored;
    QTest::newRow("nothing saved") << BackendStatus::NotFound << QString() << QString() << Storage::Stored;
    QTest::newRow("no password store") << BackendStatus::Failed << QString() << QString() << Storage::SessionOnly;
}

void PasswordStoreTest::readAnswers()
{
    QFETCH(BackendStatus, status);
    QFETCH(QString, answered);
    QFETCH(QString, password);
    QFETCH(Storage, storage);
    Fixture f;
    QSignalSpy changed(&f.store, &PasswordStore::changed);

    f.store.read(proxyKey);
    QCOMPARE(f.backend->callCount(), 1);
    QCOMPARE(f.backend->call(0).kind, FakeBackend::Kind::Read);
    QCOMPARE(f.backend->call(0).key, proxyKey);
    QVERIFY(f.store.password(proxyKey).isEmpty());
    QVERIFY(!f.store.isKnown(proxyKey));

    f.backend->answer(0, status, answered);
    QCOMPARE(f.store.password(proxyKey), password);
    QCOMPARE(f.store.storage(proxyKey), storage);
    // Also a key that holds nothing announces that the read is over.
    QCOMPARE(changed.size(), 1);
    QVERIFY(f.store.isKnown(proxyKey));
}

void PasswordStoreTest::readAsksOnce()
{
    Fixture f;
    f.store.read(proxyKey);
    f.store.read(proxyKey);
    QCOMPARE(f.backend->callCount(), 1);

    f.backend->answer(0, BackendStatus::NotFound);
    f.store.read(proxyKey);
    QCOMPARE(f.backend->callCount(), 1);
}

void PasswordStoreTest::unreadKeyIsEmptyAndStored()
{
    Fixture f;
    QVERIFY(f.store.password(proxyKey).isEmpty());
    QCOMPARE(f.store.storage(proxyKey), Storage::Stored);
}

void PasswordStoreTest::setWrites()
{
    Fixture f;
    QSignalSpy changed(&f.store, &PasswordStore::changed);

    f.store.set(proxyKey, secret);
    QCOMPARE(f.store.password(proxyKey), secret);
    QCOMPARE(f.backend->callCount(), 1);
    QCOMPARE(f.backend->call(0).kind, FakeBackend::Kind::Write);
    QCOMPARE(f.backend->call(0).key, proxyKey);
    QCOMPARE(f.backend->call(0).password, secret);

    f.backend->answer(0, BackendStatus::Done);
    QCOMPARE(f.store.storage(proxyKey), Storage::Stored);
    QCOMPARE(changed.size(), 1);
}

void PasswordStoreTest::emptyPasswordRemoves()
{
    Fixture f;
    f.store.set(proxyKey, secret);
    f.backend->answer(0, BackendStatus::Done);

    f.store.set(proxyKey, QString());
    QCOMPARE(f.backend->callCount(), 2);
    QCOMPARE(f.backend->call(1).kind, FakeBackend::Kind::Remove);
    QCOMPARE(f.backend->call(1).key, proxyKey);
    QVERIFY(f.store.password(proxyKey).isEmpty());

    f.backend->answer(1, BackendStatus::Done);
    QCOMPARE(f.store.storage(proxyKey), Storage::Stored);
}

void PasswordStoreTest::writeOutcome_data()
{
    QTest::addColumn<BackendStatus>("status");
    QTest::addColumn<Storage>("storage");

    QTest::newRow("stored") << BackendStatus::Done << Storage::Stored;
    QTest::newRow("no password store") << BackendStatus::Failed << Storage::SessionOnly;
}

void PasswordStoreTest::writeOutcome()
{
    QFETCH(BackendStatus, status);
    QFETCH(Storage, storage);
    Fixture f;

    f.store.set(proxyKey, secret);
    f.backend->answer(0, status);
    QCOMPARE(f.store.storage(proxyKey), storage);
    QCOMPARE(f.store.password(proxyKey), secret);
}

void PasswordStoreTest::failedWriteIsRetriedBySettingAgain()
{
    Fixture f;
    f.store.set(proxyKey, secret);
    f.backend->answer(0, BackendStatus::Failed);

    f.store.set(proxyKey, secret);
    QCOMPARE(f.backend->callCount(), 2);
    f.backend->answer(1, BackendStatus::Done);
    QCOMPARE(f.store.storage(proxyKey), Storage::Stored);
}

void PasswordStoreTest::quickSetsWriteOnlyTheLatest()
{
    Fixture f;
    QSignalSpy changed(&f.store, &PasswordStore::changed);

    f.store.set(proxyKey, u"one"_s);
    f.store.set(proxyKey, u"two"_s);
    f.store.set(proxyKey, u"three"_s);
    QCOMPARE(f.backend->callCount(), 1);
    QCOMPARE(f.store.password(proxyKey), u"three"_s);

    f.backend->answer(0, BackendStatus::Done);
    QCOMPARE(f.backend->callCount(), 2);
    QCOMPARE(f.backend->call(1).password, u"three"_s);
    QCOMPARE(changed.size(), 3);

    f.backend->answer(1, BackendStatus::Failed);
    QCOMPARE(f.backend->callCount(), 2);
    QCOMPARE(f.store.storage(proxyKey), Storage::SessionOnly);
    QCOMPARE(f.store.password(proxyKey), u"three"_s);
}

void PasswordStoreTest::setWhileWritingKeepsKeysApart()
{
    Fixture f;
    const QString other = u"other"_s;

    f.store.set(proxyKey, u"one"_s);
    f.store.set(other, u"two"_s);
    QCOMPARE(f.backend->callCount(), 2);

    f.backend->answer(0, BackendStatus::Failed);
    f.backend->answer(1, BackendStatus::Done);
    QCOMPARE(f.store.storage(proxyKey), Storage::SessionOnly);
    QCOMPARE(f.store.storage(other), Storage::Stored);
}

void PasswordStoreTest::setWinsOverALateRead()
{
    Fixture f;
    f.store.read(proxyKey);
    f.store.set(proxyKey, u"new"_s);

    f.backend->answer(0, BackendStatus::Done, u"old"_s);
    QCOMPARE(f.store.password(proxyKey), u"new"_s);

    f.backend->answer(1, BackendStatus::Done);
    QCOMPARE(f.store.password(proxyKey), u"new"_s);
    QCOMPARE(f.store.storage(proxyKey), Storage::Stored);
}

void PasswordStoreTest::changedOnlyWhenSomethingChanged()
{
    Fixture f;
    f.store.set(proxyKey, secret);
    f.backend->answer(0, BackendStatus::Done);
    QSignalSpy changed(&f.store, &PasswordStore::changed);

    f.store.set(proxyKey, secret);
    QCOMPARE(f.backend->callCount(), 1);
    QCOMPARE(changed.size(), 0);

    f.store.set(proxyKey, u"other"_s);
    QCOMPARE(changed.size(), 1);
    QCOMPARE(changed.first().first().toString(), proxyKey);
}

void PasswordStoreTest::destroyedWhileJobsRun()
{
    const auto alive = std::make_shared<int>();
    auto store = std::make_unique<PasswordStore>(std::make_unique<FakeBackend>(alive));
    store->read(proxyKey);
    store->set(u"other"_s, secret);

    QCOMPARE(alive.use_count(), 2);

    store.reset();
    QCOMPARE(alive.use_count(), 1);
}

void PasswordStoreTest::passwordIsNeverLogged()
{
    loggedMessages->clear();
    previousHandler = qInstallMessageHandler(collectMessage);
    {
        Fixture f;
        f.store.read(proxyKey);
        f.store.set(proxyKey, secret);
        f.backend->answer(0, BackendStatus::Failed);
        f.backend->answer(1, BackendStatus::Failed);
        f.store.set(proxyKey, QString());
        f.backend->answer(2, BackendStatus::Failed);
    }
    qInstallMessageHandler(previousHandler);

    for (const QString &message : std::as_const(*loggedMessages)) {
        QVERIFY(!message.contains(secret));
    }
}

QTEST_GUILESS_MAIN(PasswordStoreTest)
#include "tst_passwordstore.moc"
