#pragma once

#include "ui/movingpictures.h"
#include "ui/nodelist.h"
#include "ui/scroller.h"
#include "ui/theme.h"

#include <QElapsedTimer>
#include <QQuickItem>

#include <memory>
#include <optional>
#include <unordered_set>
#include <vector>

namespace ao::ui {

// One screen of a theme, filled with values: it styles, lays out, animates and scrolls its elements.
class ClickCatcher;
class TextEditor;

class Screen : public QQuickItem
{
    Q_OBJECT

public:
    Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent = nullptr);
    ~Screen() override;
    Q_DISABLE_COPY_MOVE(Screen)

    // Nothing for one with the attribute "lazy" that is far from the view.
    [[nodiscard]] ElementItem *item(const QString &id) const;
    // Where the element is while nothing is scrolled, whether it has an item or not.
    [[nodiscard]] std::optional<QRectF> placeOf(const QString &id) const;
    // Shows an item of the program inside the element, in its size, over what the element draws itself. An EmbeddedItem
    // also gets the style of the element. The page does not own it.
    void embed(const QString &id, QQuickItem &item);
    // The page follows before the next frame, and only where something is different.
    void setModel(const Model &model);
    [[nodiscard]] const Model &model() const { return m_model; }
    // One value of the model. A checkbox is "true" or empty.
    void setValue(const QString &name, const QString &value);
    void scrollBy(double distance) { scrollBy(QPointF(0, distance)); }
    void scrollBy(QPointF distance);
    // Scrolls until the element is in view, once the page has caught up with its model.
    void reveal(const QString &id) { change(m_revealed, id); }
    // Gives the keyboard to the control, once the page has caught up with its model; without an id, to the page.
    void focus(const QString &id) { change(m_focused, id); }
    // A picture that the page asked for with assetWanted(). One without a size takes away what was there.
    void setAsset(const QString &name, const QImage &picture);
    // The control that has the keyboard; empty when none has it.
    [[nodiscard]] QString focusedId() const;

Q_SIGNALS:
    // A key that no control has used. The page itself scrolls with it unless the event is accepted here.
    void keyPressed(QKeyEvent *event);
    // The text of an element's on-click, such as "about.open(https://…)".
    void actionRequested(const QString &action);
    // The player changed what a control is bound to.
    void valueEdited(const QString &name, const QString &value);
    // An <img asset="…"> is in view or close to it. Asked once for each name, for as long as the page has it.
    void assetWanted(const QString &name);

protected:
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void updatePolish() override;
    void wheelEvent(QWheelEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;

private:
    // The element itself already has its node; this adds what is inside it.
    void addNodes(Node &node);
    void applyAttributes(Node &node);
    void askForAssets();
    // Lists the elements that show assets, and drops the pictures that none of them shows any more.
    void collectAssets();
    // Fills the lazy elements in view, a few of those around it, and empties those far away.
    void fillLazyElements();
    struct ScrolledPlace
    {
        const Scroller *scroller = nullptr;
        // From what is scrolled there.
        QPointF offset;
    };
    // Where the inside of the box is in everything around it that scrolls.
    [[nodiscard]] std::vector<ScrolledPlace> scrolledPlacesOf(const Box &box) const;
    void changeLazyElements(const std::vector<Box *> &filled, const std::vector<Box *> &emptied);
    [[nodiscard]] bool canBeEmptied(const Box &box) const;
    void fillLazyElement(Box &box);
    void emptyLazyElement(Box &box);
    [[nodiscard]] Element *lazyElementOf(const Box &box) const;
    void styleUnfilled(Box &box);
    void updateUnfilled(Node &parent, Element &element, Box &box, Element &fresh);
    [[nodiscard]] Box *boxOfId(const QString &id) const;
    [[nodiscard]] static QQuickItem *itemFor(const Node &parent);
    void putInOrder(const Node &parent, const Node &added, std::size_t position);
    void startMoving(Node &node);
    // After these changed how they look, and nothing its place.
    void showNewLooks(const std::vector<Node *> &changed);
    // Makes the page look like the model again.
    void refresh();
    void updateElement(Node &node, Element &fresh, ModelChanges &changes);
    [[nodiscard]] std::size_t updateRepeat(Node &node, std::size_t index, const Element &repeat, ModelChanges &changes);
    [[nodiscard]] std::unique_ptr<Element> complete(std::unique_ptr<Element> wanted) const;
    std::size_t updateChild(Node &node, std::size_t index, std::unique_ptr<Element> wanted, ModelChanges &changes,
                            std::size_t end);
    void addChildren(Node &node, std::size_t index, std::vector<std::unique_ptr<Element>> added);
    void addBoxes(Node &node, std::size_t index, std::size_t end);
    std::size_t addUnfilled(Node &node, std::size_t index, std::size_t end);
    void removeChildren(Node &node, std::size_t index, std::size_t count);
    // The element is another one, and with it what is inside; or everything beside it as well.
    void needRestyle(Node &node, bool reachesSiblings);
    void restyleAfterChangeInside(Node &node);
    void restyleOtherChildren();
    // Something about the element or inside it is different, and a :has() around it may see that.
    void changedInside(Node &node);
    void markChangedInside(Node &node);
    void restyleByAnswersInside();
    void styleWithParts(Node &node);
    // Chooses @container rules by the new sizes, until these stay the same.
    void restyleInContainers();
    [[nodiscard]] std::optional<QSizeF> containerSizeFor(const Box &box, const ContainerQuery &query) const;
    void restyleChanged();
    void addGeneratedBoxesInside(Node &node);
    void updateText(Box &paragraph, const QString &text);
    void insertChild(Node &node, std::size_t index);
    void removeChildren(Node &node, const std::vector<std::size_t> &indexes);
    void dropRemoved();
    [[nodiscard]] bool holdsFocus() const;
    void updateHover();
    void letGo(const Node &node);
    void addControl(Node &node);
    // Clicks the control inside, as in browsers.
    void clickLabel(const Node &label);
    void addEditor(Node &node, TextEditor &editor);
    void addTextField(Node &node, bool isPassword);
    void addTextArea(Node &node);
    void addSlider(Node &node);
    void addScroller(Node &node);
    void takePointer(Node &part);
    void addScrollbar(Node &node, Node &part);
    void showValue(Node &node);
    void edit(const Node &node, const QString &value);
    void updateControlSize(Node &node);
    void showLabel(Node &select);
    void toggleList(Node &select);
    void closeList();
    void pickOption(const Node &select, qsizetype index);
    // For a key that a <select> uses; false for any other.
    [[nodiscard]] bool pickByKey(const Node &select, int key);
    [[nodiscard]] bool slideByKey(const Node &slider, int key);
    void slideTo(Node &slider, QPointF position);
    // Brings the picked option into view, at once for a list that was just opened.
    void revealPicked(const Node &select, bool atOnce);
    [[nodiscard]] Node *listOf(const Node &select) const;
    [[nodiscard]] Node *partOf(const Node &node, QStringView generatedBox) const;
    [[nodiscard]] Scroller *scrollerAround(const ElementItem &item) const;
    void change(std::optional<QString> &wish, const QString &id);
    void fulfilWishes();
    void placeOverlays();
    // Puts the parts of controls where the values ask for: the thumb of a slider and the placeholder of a field.
    void placeParts();
    void scrollTo(const ElementItem &item);
    void updatePlaceholder(Node &field);
    void addGeneratedBoxes(Node &node);
    void addGeneratedBox(Node &node, QStringView name);
    Node &addNode(Element &element, Box &box, QQuickItem *parentItem);
    void build();
    // Everything, or only what depends on the size of the window.
    void restyle();
    void styleNode(Node &node);
    void updateText(Node &node);
    // Everything inside the box, but not the box itself.
    void styleInside(const Box &box);
    void onStatesChanged(Node &node, States states);
    void showFocusWithin(const Node &node, bool hasFocus);
    [[nodiscard]] SharedStyles::Pointer sharedStyleOf(const Box &box, States generatedStates,
                                                      const SharedStyle *before);
    [[nodiscard]] Units units() const;
    // What @media rules ask about, as it is now.
    [[nodiscard]] MediaEnvironment environment() const;
    void startAnimations(Node &node);
    void updateKeyframes(Node &node);
    [[nodiscard]] QList<StyledKeyframe> keyframesOf(const Node &node, const QString &animation);
    void followFrames(QQuickWindow *window);
    void advance();
    void advanceNode(Node &node, ScreenTime time);
    [[nodiscard]] bool cullScrolled();
    [[nodiscard]] bool movesInView() const;
    void requestFrame();
    void showNodes();
    void showNode(Node &node);
    void attachEmbedded(Node &node);
    [[nodiscard]] ScreenTime now() const;

    std::shared_ptr<const Theme> m_theme;
    SiblingMatches m_siblingMatches;
    MovingPictures m_pictures;
    // By what asset= says; without a size until it comes.
    QHash<QString, QImage> m_assets;
    // In the order of the page, and by asset. Collected again after every refresh.
    std::vector<Node *> m_withAssets;
    QMultiHash<QString, Node *> m_ofAsset;
    // The boxes of elements with the attribute "lazy". Those far from the view have no node.
    std::vector<Box *> m_lazy;
    bool m_fillsMore = false;
    // Those whose picture came since the last frame.
    std::vector<Node *> m_newPictures;
    // Those that isMoving is set for.
    std::vector<Node *> m_moving;
    std::vector<Node *> m_scrolling;
    std::unordered_set<const Node *> m_underMouse;
    std::vector<const Node *> m_hovered;
    std::vector<Node *> m_withEffects;
    std::unique_ptr<Element> m_content;
    ComputedStyle m_initialStyle;
    SharedStyles m_sharedStyles;
    std::unique_ptr<Box> m_rootBox;
    NodeList m_nodes;
    // The scroller of the first element that scrolls and is no list, which the keyboard and the wheel move.
    Scroller *m_page = nullptr;
    // The one whose list is open.
    Node *m_openSelect = nullptr;
    ClickCatcher *m_catcher = nullptr;
    QElapsedTimer m_clock;
    QMetaObject::Connection m_frames;
    QStringList m_problems;
    QString m_name;
    Model m_model;
    // What the elements were filled in from.
    Model m_filledIn;
    // The size the current styles were made for; empty before the first time.
    // What the styles were last worked out for.
    // What a refresh took off the page and has not deleted yet.
    struct Removed
    {
        // Nothing when only what was inside goes.
        std::unique_ptr<Element> element;
        std::vector<std::unique_ptr<Element>> contents = {}; // NOLINT(readability-redundant-member-init)
        std::unique_ptr<Box> box;
    };
    std::vector<Removed> m_removed;
    MediaEnvironment m_styled;
    bool m_needsLayout = true;
    bool m_needsRefresh = false;
    // Something else than the layout changed what is drawn.
    bool m_showsAgain = false;
    // A list was just opened and shows the picked option once it has its size.
    bool m_showsPicked = false;
    // Asked for since the page was last laid out.
    // By the id of the element; attached whenever there is one.
    QHash<QString, QPointer<QQuickItem>> m_embedded;
    std::optional<QString> m_revealed;
    std::optional<QString> m_focused;
    // Something changed that selectors can see.
    // Once an element takes what is not inherited from its parent, every change of a parent is passed down.
    bool m_hasTakenFromParent = false;
    // The outermost elements that changed.
    std::vector<Node *> m_restyled;
    // Those that hasChangedInside is set for.
    std::vector<Node *> m_changedInside;
    // Those that hasOtherChildren is set for.
    std::vector<Node *> m_withOtherChildren;
    // While elements get the first look that is meant for them, nothing moves there from the look before.
    bool m_isFirstLook = false;
    // The mouse came to an element or left one.
    bool m_needsHover = false;
    int m_lastRevision = 0;
};

} // namespace ao::ui
