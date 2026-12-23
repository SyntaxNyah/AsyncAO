#include "passwords/passwordstore.h"

#include "passwords/keychainbackend.h"

namespace ao::passwords {

using namespace Qt::StringLiterals;

namespace {

const QString service = u"AsyncAO"_s;

} // namespace

PasswordStore::PasswordStore(QObject *parent) : PasswordStore(std::make_unique<KeychainBackend>(service), parent) { }

PasswordStore::PasswordStore(std::unique_ptr<PasswordBackend> backend, QObject *parent)
    : QObject(parent), m_backend(std::move(backend))
{
}

void PasswordStore::read(const QString &key)
{
    Entry &entry = m_entries[key];
    if (entry.known || entry.reading) {
        return;
    }
    entry.reading = true;
    m_backend->read(key, [this, key](BackendStatus status, const QString &password) { onRead(key, status, password); });
}

QString PasswordStore::password(const QString &key) const
{
    return m_entries.value(key).password;
}

void PasswordStore::set(const QString &key, const QString &password)
{
    const Entry &entry = m_entries[key];
    if (entry.known && !entry.writing && entry.password == password && entry.storage == Storage::Stored) {
        return;
    }
    update(key, password, entry.storage);
    m_entries[key].known = true;
    startWrite(key);
}

PasswordStore::Storage PasswordStore::storage(const QString &key) const
{
    return m_entries.value(key).storage;
}

void PasswordStore::startWrite(const QString &key)
{
    Entry &entry = m_entries[key];
    if (entry.writing) {
        entry.writeAgain = true;
        return;
    }
    entry.writing = true;
    const auto answer = [this, key](BackendStatus status, const QString &) { onWritten(key, status); };
    if (entry.password.isEmpty()) {
        m_backend->remove(key, answer);
    } else {
        m_backend->write(key, entry.password, answer);
    }
}

void PasswordStore::onRead(const QString &key, BackendStatus status, const QString &password)
{
    Entry &entry = m_entries[key];
    entry.reading = false;
    if (entry.known) {
        return;
    }
    entry.known = true;
    const bool failed = status == BackendStatus::Failed;
    update(key, failed ? QString() : password, failed ? Storage::SessionOnly : Storage::Stored);
}

void PasswordStore::onWritten(const QString &key, BackendStatus status)
{
    Entry &entry = m_entries[key];
    entry.writing = false;
    if (entry.writeAgain) {
        entry.writeAgain = false;
        startWrite(key);
        return;
    }
    const bool failed = status == BackendStatus::Failed;
    update(key, entry.password, failed ? Storage::SessionOnly : Storage::Stored);
}

void PasswordStore::update(const QString &key, const QString &password, Storage storage)
{
    Entry &entry = m_entries[key];
    if (entry.password == password && entry.storage == storage) {
        return;
    }
    entry.password = password;
    entry.storage = storage;
    Q_EMIT changed(key);
}

} // namespace ao::passwords

#include "moc_passwordstore.cpp"
