#pragma once

#include "ui/style.h"

#include <QHash>
#include <QList>
#include <QString>

#include <memory>

namespace ao::ui {

// A computed style together with what it was made from.
struct SharedStyle
{
    Declarations declarations;
    ComputedStyle computed;
};

// Elements with the same rules inside parents with the same style look the same, so their style is worked out once.
// The styles are only right for one size of the window.
class SharedStyles
{
public:
    using Pointer = std::shared_ptr<const SharedStyle>;

    struct Key
    {
        QList<qsizetype> rules;
        QString ownStyle;
        const SharedStyle *parent = nullptr;
        bool operator==(const Key &) const = default;
    };

    void clear() { m_styles.clear(); }
    [[nodiscard]] Pointer find(const Key &key) const { return m_styles.value(key); }
    void insert(const Key &key, const Pointer &style) { m_styles.insert(key, style); }

private:
    QHash<Key, Pointer> m_styles;
};

inline size_t qHash(const SharedStyles::Key &key, size_t seed = 0) noexcept
{
    return qHashMulti(seed, key.rules, key.ownStyle, key.parent);
}

} // namespace ao::ui
