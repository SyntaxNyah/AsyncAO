// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "passwords/passwordbackend.h"

#include <QObject>
#include <QString>

namespace ao::passwords {

// The system's password store, through QtKeychain.
class KeychainBackend final : public PasswordBackend
{
public:
    explicit KeychainBackend(QString service);

    void read(const QString &key, Answer answer) override;
    void write(const QString &key, const QString &password, Answer answer) override;
    void remove(const QString &key, Answer answer) override;

private:
    // Starts a job of QtKeychain and passes its outcome to the answer.
    template<typename Job> Job *start(const QString &key, Answer answer);

    QString m_service;
    QObject m_jobs; // the owner of the running jobs, so that they stop with the backend
};

} // namespace ao::passwords
