// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pageassets.h"

#include <algorithm>
#include <ranges>

namespace ao::ui {

using namespace Qt::StringLiterals;

void PageAssets::clear()
{
    m_nodes.clear();
    m_ofName.clear();
}

void PageAssets::add(Node &node)
{
    if (!node.box->generatedBox.isEmpty()) {
        return;
    }
    if (const QString name = node.element->attributes.value(u"asset"_s); !name.isEmpty()) {
        m_nodes.push_back(&node);
        m_ofName.insert(name, &node);
    }
}

void PageAssets::dropUnused()
{
    m_pictures.removeIf([this](const auto &picture) { return !m_ofName.contains(picture.key()); });
}

bool PageAssets::setPicture(const QString &name, const QImage &picture)
{
    const auto found = m_pictures.find(name);
    if (found == m_pictures.end() || (found->isNull() && picture.isNull())) {
        return false;
    }
    *found = picture;
    for (Node *node : m_ofName.values(name)) {
        node->item->setImage({}, picture);
        node->isOutdated = true;
        node->item->setState(State::PlaceholderShown, picture.isNull());
        m_changed.push_back(node);
    }
    return true;
}

QStringList PageAssets::takeWanted()
{
    const auto isInView = [](const Node *node) { return !node->isCulled; };
    const auto ahead = 2 * std::ranges::count_if(m_nodes, isInView);
    QStringList wanted;
    QStringList close;
    const auto want = [this](const Node &node, QStringList &list) {
        const QString asset = node.element->attributes.value(u"asset"_s);
        if (!m_pictures.contains(asset)) {
            m_pictures.insert(asset, {});
            list.append(asset);
        }
    };
    const auto lookAhead = [&](auto &&nodes) {
        std::ptrdiff_t left = 0;
        for (const Node *node : nodes) {
            if (isInView(node)) {
                left = ahead;
            } else if (left > 0) {
                --left;
                want(*node, close);
            }
        }
    };
    for (const Node *node : m_nodes | std::views::filter(isInView)) {
        want(*node, wanted);
    }
    lookAhead(m_nodes);
    lookAhead(std::views::reverse(m_nodes));
    return wanted + close;
}

void PageAssets::forget(const NodeSet &gone)
{
    const auto isGone = [&gone](const Node *node) { return gone.contains(node); };
    std::erase_if(m_changed, isGone);
    std::erase_if(m_nodes, isGone);
    m_ofName.removeIf([&gone](const auto &entry) { return gone.contains(entry.value()); });
}

} // namespace ao::ui
