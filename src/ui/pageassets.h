// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/page.h"

#include <QHash>
#include <QImage>
#include <QStringList>

#include <vector>

namespace ao::ui {

// The pictures that <img asset="…"> elements asked the program for.
class PageAssets
{
public:
    // Lists the elements again: clear(), add() for each one in the order of the page, and then dropUnused().
    void clear();
    void add(Node &node);
    // Drops the pictures that no element shows any more.
    void dropUnused();

    // A null image until the picture has come.
    [[nodiscard]] QImage picture(const QString &name) const { return m_pictures.value(name); }
    // Gives it to the elements that wait for it; false when none does.
    bool setPicture(const QString &name, const QImage &picture);
    // The nodes whose picture has come since the last call.
    [[nodiscard]] std::vector<Node *> takeChanged() { return std::exchange(m_changed, {}); }

    // What to ask the program for, and only once for each name. Not to be called before the page knows where everything
    // is, so that a long list only asks for what is seen: those in view first, and then as many again before and after
    // each part that is in view, twice over.
    [[nodiscard]] QStringList takeWanted();

    // To be called before these are deleted.
    void forget(const NodeSet &gone);

private:
    QHash<QString, QImage> m_pictures;
    std::vector<Node *> m_nodes;
    QMultiHash<QString, Node *> m_ofName;
    std::vector<Node *> m_changed;
};

} // namespace ao::ui
