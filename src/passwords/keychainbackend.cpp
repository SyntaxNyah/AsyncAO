// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "passwords/keychainbackend.h"

#include <QLoggingCategory>
#include <qtkeychain/keychain.h>

#include <utility>

namespace ao::passwords {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcPasswords, "ao.passwords", QtInfoMsg)

BackendStatus statusOf(const QKeychain::Job &job)
{
    switch (job.error()) {
    case QKeychain::NoError:
        return BackendStatus::Done;
    case QKeychain::EntryNotFound:
        return BackendStatus::NotFound;
    default:
        qCWarning(lcPasswords) << "the password store failed:" << job.errorString();
        return BackendStatus::Failed;
    }
}

} // namespace

KeychainBackend::KeychainBackend(QString service) : m_service(std::move(service)) { }

template<typename Job> Job *KeychainBackend::start(const QString &key, Answer answer)
{
    auto *job = new Job(m_service, &m_jobs);
    job->setAutoDelete(true);
    job->setKey(key);
    QObject::connect(job, &QKeychain::Job::finished, &m_jobs, [job, answer = std::move(answer)] {
        const BackendStatus status = statusOf(*job);
        if constexpr (std::is_same_v<Job, QKeychain::ReadPasswordJob>) {
            answer(status, status == BackendStatus::Done ? job->textData() : QString());
        } else {
            answer(status, {});
        }
    });
    return job;
}

void KeychainBackend::read(const QString &key, Answer answer)
{
    start<QKeychain::ReadPasswordJob>(key, std::move(answer))->start();
}

void KeychainBackend::write(const QString &key, const QString &password, Answer answer)
{
    auto *job = start<QKeychain::WritePasswordJob>(key, std::move(answer));
    job->setTextData(password);
    job->start();
}

void KeychainBackend::remove(const QString &key, Answer answer)
{
    start<QKeychain::DeletePasswordJob>(key, std::move(answer))->start();
}

} // namespace ao::passwords
