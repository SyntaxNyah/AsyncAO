// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <QString>

#include <functional>

namespace ao::passwords {

enum class BackendStatus {
    Done,
    NotFound, // reading or removing a key that holds nothing
    Failed, // there is no password store, or it refused
};

// Where passwords are kept, so that tests do not touch the real password store. Each call answers later, once, on
// the GUI thread, and never after the backend is destroyed.
class PasswordBackend
{
public:
    // The password is that of a finished read, and empty otherwise.
    using Answer = std::function<void(BackendStatus, const QString &password)>;

    PasswordBackend() = default;
    PasswordBackend(const PasswordBackend &) = delete;
    PasswordBackend &operator=(const PasswordBackend &) = delete;
    PasswordBackend(PasswordBackend &&) = delete;
    PasswordBackend &operator=(PasswordBackend &&) = delete;
    virtual ~PasswordBackend() = default;

    virtual void read(const QString &key, Answer answer) = 0;
    virtual void write(const QString &key, const QString &password, Answer answer) = 0;
    virtual void remove(const QString &key, Answer answer) = 0;
};

} // namespace ao::passwords
