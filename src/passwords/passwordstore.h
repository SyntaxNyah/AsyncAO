// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "passwords/passwordbackend.h"

#include <QHash>
#include <QObject>
#include <QString>

#include <memory>

namespace ao::passwords {

// Passwords by key, on the GUI thread. The system's password store holds them when it can; when it cannot, they
// are kept until AsyncAO quits. A password is never logged and never written to the settings file.
class PasswordStore : public QObject
{
    Q_OBJECT

public:
    enum class Storage {
        Stored, // in the system's password store
        SessionOnly, // in memory until AsyncAO quits
    };
    Q_ENUM(Storage)

    // The system's password store.
    explicit PasswordStore(QObject *parent = nullptr);
    // Another place for the passwords; the store owns it.
    explicit PasswordStore(std::unique_ptr<PasswordBackend> backend, QObject *parent = nullptr);

    // Fetches the password of the key, once. The answer arrives as changed(), unless the key holds nothing.
    void read(const QString &key);
    // The password as far as it is known; empty before the read has finished.
    [[nodiscard]] QString password(const QString &key) const;
    // Whether the read has finished or the password was set, also when the key holds nothing.
    [[nodiscard]] bool isKnown(const QString &key) const;
    // Replaces the password; an empty one removes it. Wins over a read that has not finished.
    void set(const QString &key, const QString &password);
    // Where the password is kept, as far as it is known; a key never written or read counts as stored.
    [[nodiscard]] Storage storage(const QString &key) const;

Q_SIGNALS:
    // The password or where it is kept has changed, or the first read of the key has finished.
    void changed(const QString &key);

private:
    struct Entry
    {
        QString password;
        Storage storage = Storage::Stored;
        bool known = false; // read or set
        bool reading = false;
        bool writing = false;
        bool writeAgain = false; // set again while writing
    };

    void startWrite(const QString &key);
    void onRead(const QString &key, BackendStatus status, const QString &password);
    void onWritten(const QString &key, BackendStatus status);
    // Whether it announced a change.
    bool update(const QString &key, const QString &password, Storage storage);

    std::unique_ptr<PasswordBackend> m_backend;
    QHash<QString, Entry> m_entries;
};

} // namespace ao::passwords
