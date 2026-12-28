// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/style.h"

#include <QHash>
#include <QList>
#include <QSet>
#include <QString>

#include <memory>

namespace ao::ui {

// A computed style together with what it was made from.
struct SharedStyle
{
    // Two styles with the same number pass the same on to the elements inside. Never used again for anything else.
    quint64 inheritedId = 0;
    Declarations declarations;
    ComputedStyle computed;
};

// Elements with the same rules that inherit the same look the same, so their style is worked out once.
class SharedStyles
{
public:
    using Pointer = std::shared_ptr<const SharedStyle>;

    struct Key
    {
        QList<qsizetype> rules;
        QString ownStyle;
        quint64 inheritedId = 0;
        // Without a rule, such a box does not show, unlike an element.
        bool isGenerated = false;
        bool operator==(const Key &) const = default;
    };

    [[nodiscard]] quint64 nextId() { return ++m_lastId; }
    // Drops what was worked out from the size of the window.
    void forgetViewport()
    {
        m_styles.removeIf([](const auto &entry) { return entry.value()->computed.dependsOnViewport; });
    }
    // Drops styles for elements inside parents that no longer pass on what these were made from.
    void keepOnly(const QSet<quint64> &inheritedIds)
    {
        m_styles.removeIf(
            [&inheritedIds](const auto &entry) { return !inheritedIds.contains(entry.key().inheritedId); });
    }
    [[nodiscard]] Pointer find(const Key &key) const { return m_styles.value(key); }
    void insert(const Key &key, const Pointer &style) { m_styles.insert(key, style); }

private:
    QHash<Key, Pointer> m_styles;
    quint64 m_lastId = 0;
};

inline size_t qHash(const SharedStyles::Key &key, size_t seed = 0) noexcept
{
    return qHashMulti(seed, key.rules, key.ownStyle, key.inheritedId, key.isGenerated);
}

} // namespace ao::ui
