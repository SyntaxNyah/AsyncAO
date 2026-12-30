// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "ui/pageassets.h"
#include "ui/pagecontrols.h"
#include "ui/pageelements.h"
#include "ui/pagelazy.h"
#include "ui/pagescrolling.h"
#include "ui/pagestates.h"
#include "ui/pagestyles.h"
#include "ui/pageupdate.h"

#include <QQuickItem>

#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// One screen of a theme, filled with values. This is what the program uses; the parts of the page do the work, and the
// screen says when: before a frame it brings the elements, their styles and their places up to date, and draws them.
class Screen : public QQuickItem
{
    Q_OBJECT

public:
    Screen(std::shared_ptr<const Theme> theme, QString name, Model model, QQuickItem *parent = nullptr,
           timing::TimeSource &time = timing::TimeSource::ofComputer());
    ~Screen() override;
    Q_DISABLE_COPY_MOVE(Screen)

    [[nodiscard]] const Theme &theme() const { return *m_page.theme; }
    // Nothing for one with the attribute "lazy" that is far from the view.
    [[nodiscard]] ElementItem *item(const QString &id) const;
    // Where the element is while nothing is scrolled, whether it has an item or not.
    [[nodiscard]] std::optional<QRectF> areaOf(const QString &id) const;
    // The name of the font that the screen is written in: of those in its style, the first that there is.
    [[nodiscard]] QString fontFamily() const;
    // Shows an item of the program inside the element, in its size, over what the element draws itself. An EmbeddedItem
    // also gets the style of the element. The page does not own it.
    void embed(const QString &id, QQuickItem &item) { m_elements.embed(id, item); }
    // The page follows before the next frame, and only where something is different.
    void setModel(const Model &model);
    [[nodiscard]] const Model &model() const { return m_page.model; }
    // Values that the model has whatever is set, for what is the same on every screen.
    void setCommonModel(const Model &model);
    // Variables of CSS, such as "--side-width", that win over those of the theme. An empty value is the theme's own.
    void setVariables(const QHash<QString, QString> &variables);
    // How large the pixels of the theme are. Its parts of the window, such as vw, stay as they are.
    void setZoom(double zoom);
    // While it is locked, the mouse gives nothing another size or place: resize=, drag= and move= do nothing, and
    // takes() is false.
    void setLayoutLocked(bool isLocked);
    // One value of the model. A checkbox is "true" or empty.
    void setValue(const QString &name, const QString &value) { m_controls.setValue(name, value); }
    void scrollBy(double distance) { scrollBy(QPointF(0, distance)); }
    void scrollBy(QPointF distance) { m_scrolling.scrollBy(distance); }
    // Scrolls until the element is in view, once the page has caught up with its model.
    void reveal(const QString &id) { change(m_revealed, id); }
    // Gives the keyboard to the control, once the page has caught up with its model; without an id, to the page.
    void focus(const QString &id) { change(m_focused, id); }
    // Selects this in the <input> that is bound to the name. Without a length, the cursor goes there.
    void selectText(const QString &name, qsizetype start, qsizetype length)
    {
        m_controls.selectText(name, start, length);
    }
    // A picture that the page asked for with assetWanted(). One without a size takes away what was there.
    void setAsset(const QString &name, const QImage &picture);
    // Whether what has this name in drag= can be dropped there: on an element with the name in its drop=.
    [[nodiscard]] bool takes(const QString &name, QPointF position) const;
    // The control that has the keyboard; empty when none has it.
    [[nodiscard]] QString focusedId() const;

Q_SIGNALS:
    // A key that no control has used, or Tab in a field. The page itself scrolls with it, or goes to the next control,
    // unless the event is accepted here.
    void keyPressed(QKeyEvent *event);
    // The player has clicked an element with on-click="about.open(…)", or used another of its actions. Nothing else
    // makes an action run: the mouse can come to an element only because the page moves.
    void actionRequested(const ao::ui::Request &request);
    // The mouse has come to an element with preview="{e.id}", or left the last one; then it is empty. This is for
    // showing something, and for nothing that others could notice.
    void pointedAt(const ao::ui::Argument &preview);
    // The mouse has taken an element with drag= away and moves. The first position on the desktop is where the button
    // went down. The element itself can go meanwhile.
    void dragged(const QString &name, QPointF pointer);
    void dropped(const QString &name, QPointF pointer);
    // The mouse has put an element with move="{b.id}" somewhere else in the element around it. 0 is the left or the top
    // of the room that it has there, 100 the right or the bottom.
    void moved(const ao::ui::Argument &name, QPointF percent);
    // The player changed what a control is bound to.
    void valueEdited(const QString &name, const ao::ui::Argument &value);
    // The player has selected another part of the text in the <input> that is bound to this, or moved its cursor, and
    // then the length is 0. The selection stays while something else has the keyboard.
    void textSelected(const QString &name, qsizetype start, qsizetype length);
    // An <img asset="…"> is in view or close to it. Asked once for each name, for as long as the page has it.
    void assetWanted(const QString &name);
    // An element with sound="…" came while the page was open.
    void soundWanted(const QString &name);
    // The mouse gives something another size, by an element with resize="--side-width". It is up to setVariables() to
    // show it. Empty for the size of the theme.
    void variableEdited(const QString &name, const QString &value);

protected:
    void itemChange(ItemChange change, const ItemChangeData &value) override;
    void geometryChange(const QRectF &newGeometry, const QRectF &oldGeometry) override;
    void updatePolish() override;
    void wheelEvent(QWheelEvent *event) override;
    void keyPressEvent(QKeyEvent *event) override;
    bool eventFilter(QObject *watched, QEvent *event) override;

private:
    void addCommonModel();
    void build();
    // Makes the page look like the model again.
    void refresh();
    // Lists the elements that are lazy, show assets or have a sound, after some came or went. Returns the new sounds.
    QStringList collect();
    void collectAndSound();
    void deleteRemoved();
    void askForAssets();
    void fillLazyElements();
    void changeLazyElements(const std::vector<Box *> &filled, const std::vector<Box *> &emptied);

    void showNodes();
    void showNode(Node &node);
    // After these changed how they look, and nothing its place.
    void showNewLooks(const std::vector<Node *> &changed);

    void connectFrames(QQuickWindow *window);
    void advance();

    void beginDrag(const QString &name, QPointF start, QPointF pointer);
    [[nodiscard]] bool holdsFocus() const;
    [[nodiscard]] Box *boxOfId(const QString &id) const;
    void change(std::optional<QString> &wish, const QString &id);
    void fulfilWishes();

    QString m_name;
    // The parts below know those above them.
    Page m_page;
    PageStyles m_styles{m_page};
    PageScrolling m_scrolling{m_page};
    PageStates m_states{m_page, m_styles, m_scrolling};
    PageControls m_controls{m_page};
    PageSelection m_selection{m_page};
    PageAssets m_assets;
    PageElements m_elements{m_page, m_styles, m_scrolling, m_states, m_controls, m_selection, m_assets};
    PageLazy m_lazy{m_page, m_styles, m_elements};
    PageUpdate m_update{m_page, m_styles, m_elements};

    Model m_commonModel;
    std::vector<Node *> m_withEffects;
    // Elements whose sound="…" has played, so that it plays only once.
    NodeSet m_soundPlayed;
    QMetaObject::Connection m_frames;
    // Waiting for the page to be laid out.
    std::optional<QString> m_revealed;
    std::optional<QString> m_focused;
    // What the mouse has taken away.
    QString m_dragged;
    bool m_fillsMore = false;
    int m_lastRevision = 0;
};

} // namespace ao::ui
