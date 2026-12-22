#pragma once

#include "ui/elementitem.h"
#include "ui/layout.h"
#include "ui/motion.h"
#include "ui/theme.h"

#include <QElapsedTimer>
#include <QQuickItem>

#include <memory>
#include <vector>

namespace ao::ui {

// One screen of a theme, filled with values: it styles, lays out, animates and scrolls its elements.
class Screen : public QQuickItem
{
    Q_OBJECT

public:
    Screen(std::shared_ptr<const Theme> theme, const QString &name, const Model &model, QQuickItem *parent = nullptr);
    ~Screen() override;
    Q_DISABLE_COPY_MOVE(Screen)

    [[nodiscard]] ElementItem *item(const QString &id) const;
    void scrollBy(double distance);

Q_SIGNALS:
    // The text of an element's on-click, such as "about.open(https://…)".
    void actionRequested(const QString &action);

protected:
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void updatePolish() override;
    void wheelEvent(QWheelEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    struct Node;
    struct Scroller;

    void addNodes(const Element &element, Box &box);
    void addGeneratedBox(Node &node, const QString &name);
    Node &addNode(const Element &element, Box &box, QQuickItem *parentItem);
    void styleNode(Node &node);
    void styleBelow(const Box &box);
    void onStatesChanged(Node &node, States states);
    [[nodiscard]] Declarations declarationsOf(const Node &node) const;
    [[nodiscard]] Units units() const;
    void startAnimations(Node &node, const Declarations &declarations);
    void followFrames(QQuickWindow *window);
    void advance();
    void showNodes();
    void placeScrolled();
    [[nodiscard]] ScreenTime now() const;

    std::shared_ptr<const Theme> m_theme;
    std::unique_ptr<Element> m_content;
    ComputedStyle m_initialStyle;
    std::unique_ptr<Box> m_rootBox;
    std::vector<std::unique_ptr<Node>> m_nodes;
    std::unique_ptr<Scroller> m_scroller;
    QElapsedTimer m_clock;
    QStringList m_problems;
    bool m_needsStyle = true;
    bool m_needsLayout = true;
};

} // namespace ao::ui
