// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "media/mount.h"

#include <memory>

class QThreadPool;

namespace ao::media {

// A .zip file on this computer. It is opened when something in it is first asked for.
class ArchiveMount : public Mount
{
    Q_OBJECT

public:
    ArchiveMount(const QString &fileName, QThreadPool &pool, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(ArchiveMount)
    ~ArchiveMount() override;

    [[nodiscard]] Answer has(const QString &path) const override;
    [[nodiscard]] QFuture<ReadResult> get(const QString &path) override;

private:
    class Pack;

    // The pool's threads can still be reading when the mount is gone.
    std::shared_ptr<Pack> m_pack;
    QThreadPool &m_pool;
};

} // namespace ao::media
