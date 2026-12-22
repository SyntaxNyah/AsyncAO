#pragma once

#include "ui/nodelist.h"
#include "ui/scroller.h"
#include "ui/theme.h"

#include <QElapsedTimer>
#include <QQuickItem>

#include <memory>
#include <optional>

namespace ao::ui {

// One screen of a theme, filled with values: it styles, lays out, animates and scrolls its elements.
class Screen : public QQuickItem
{
    Q_OBJECT

public:
    Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent = nullptr);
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
    // The element itself already has its node; this adds what is inside it.
    void addNodes(Node &node);
    void addGeneratedBox(Node &node, const QString &name);
    Node &addNode(const Element &element, Box &box, QQuickItem *parentItem);
    void build();
    void restyle();
    void styleNode(Node &node);
    void updateText(Node &node);
    void styleBelow(const Box &box);
    void onStatesChanged(Node &node, States states);
    [[nodiscard]] SharedStyles::Pointer sharedStyleOf(const Node &node);
    [[nodiscard]] Units units() const;
    void startAnimations(Node &node);
    void updateKeyframes(Node &node);
    [[nodiscard]] QList<StyledKeyframe> keyframesOf(const Node &node, const QString &animation);
    void followFrames(QQuickWindow *window);
    void advance();
    void advanceNode(Node &node, ScreenTime time);
    void requestFrame();
    void showNodes();
    void showNode(Node &node);
    [[nodiscard]] ScreenTime now() const;

    std::shared_ptr<const Theme> m_theme;
    std::unique_ptr<Element> m_content;
    ComputedStyle m_initialStyle;
    SharedStyles m_sharedStyles;
    std::unique_ptr<Box> m_rootBox;
    NodeList m_nodes;
    // The first element that scrolls; more than one is not supported yet.
    std::optional<Scroller> m_scroller;
    QElapsedTimer m_clock;
    QMetaObject::Connection m_frames;
    QStringList m_problems;
    QString m_name;
    Model m_model;
    // The size the current styles were made for; empty before the first time.
    QSizeF m_styledSize;
    bool m_needsLayout = true;
};

} // namespace ao::ui
