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
class ClickCatcher;

class Screen : public QQuickItem
{
    Q_OBJECT

public:
    Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent = nullptr);
    ~Screen() override;
    Q_DISABLE_COPY_MOVE(Screen)

    [[nodiscard]] ElementItem *item(const QString &id) const;
    // The page follows before the next frame, and only where something is different.
    void setModel(const Model &model);
    // One value of the model. A checkbox is "true" or empty.
    void setValue(const QString &name, const QString &value);
    void scrollBy(double distance);

Q_SIGNALS:
    // The text of an element's on-click, such as "about.open(https://…)".
    void actionRequested(const QString &action);
    // The player changed what a control is bound to.
    void valueEdited(const QString &name, const QString &value);

protected:
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void updatePolish() override;
    void wheelEvent(QWheelEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    // The element itself already has its node; this adds what is inside it.
    void addNodes(Node &node);
    void applyAttributes(Node &node);
    // Makes the page look like the model again.
    void refresh();
    void updateElement(Node &node, Element &fresh);
    void updateText(Box &paragraph, const QString &text);
    void insertChild(Node &node, std::size_t index);
    void removeChild(Node &node, std::size_t index);
    void letGo(const Node &node);
    void addControl(Node &node);
    void addTextField(Node &node, bool isPassword);
    void showValue(Node &node);
    void edit(const Node &node, const QString &value);
    void updateControlSize(Node &node);
    void showLabel(Node &select);
    void toggleList(Node &select);
    void closeList();
    void pickNext(const Node &select, int step);
    void placeOverlays();
    void scrollTo(const ElementItem &item);
    void addGeneratedBox(Node &node, const QString &name);
    Node &addNode(Element &element, Box &box, QQuickItem *parentItem);
    void build();
    // Everything, or only what depends on the size of the window.
    void restyle(bool changesElements);
    void styleNode(Node &node);
    void updateText(Node &node);
    // Everything inside the box, but not the box itself.
    void styleInside(const Box &box);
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
    // The one whose list is open.
    Node *m_openSelect = nullptr;
    ClickCatcher *m_catcher = nullptr;
    QElapsedTimer m_clock;
    QMetaObject::Connection m_frames;
    QStringList m_problems;
    QString m_name;
    Model m_model;
    // The size the current styles were made for; empty before the first time.
    QSizeF m_styledSize;
    bool m_needsLayout = true;
    bool m_needsRefresh = false;
    // Something changed that selectors can see.
    bool m_needsRestyle = false;
    int m_lastRevision = 0;
};

} // namespace ao::ui
