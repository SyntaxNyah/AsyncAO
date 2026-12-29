// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/panelwindows.h"

#include <utility>

namespace ao::app {

using Place = PanelPlaces::Place;

namespace {

// Where the pointer holds the title bar of a window that was just pulled out.
constexpr QPointF usualHold{70, 14};

} // namespace

PanelWindows::PanelWindows(std::shared_ptr<const ui::Theme> theme, std::shared_ptr<Courtroom> courtroom,
                           std::shared_ptr<PanelPlaces> places, Pictures &pictures, Hotkeys &hotkeys,
                           QQuickWindow &mainWindow)
    : m_theme(std::move(theme)), m_courtroom(std::move(courtroom)), m_places(std::move(places)), m_pictures(pictures),
      m_hotkeys(hotkeys), m_mainWindow(mainWindow)
{
    connect(m_places.get(), &PanelPlaces::changed, this, &PanelWindows::updateWindows);
    updateWindows();
}

PanelWindows::~PanelWindows()
{
    for (const auto &[panel, window] : m_windows.asKeyValueRange()) {
        m_places->keepWindow(panel, window->geometry());
        // It would still tell that it closes.
        window->disconnect(this);
        delete window;
    }
}

void PanelWindows::setHome(ui::Screen &screen)
{
    if (m_home != &screen) {
        m_home = &screen;
        connectDrags(screen);
    }
}

void PanelWindows::updateWindows()
{
    const QStringList wanted = m_places->inWindows();
    for (const QString &panel : wanted) {
        if (!m_windows.contains(panel)) {
            add(panel);
        }
    }
    m_windows.removeIf([this, &wanted](const std::pair<const QString &, PanelWindow *&> &entry) {
        if (wanted.contains(entry.first)) {
            return false;
        }
        // It can be the one that tells of the drop.
        entry.second->disconnect();
        m_places->keepWindow(entry.first, entry.second->geometry());
        entry.second->hide();
        entry.second->deleteLater();
        return true;
    });
}

void PanelWindows::add(const QString &panel)
{
    auto *window = new PanelWindow(m_theme, panel, m_courtroom, m_places, m_pictures, m_hotkeys);
    m_windows.insert(panel, window);
    Q_EMIT opened(window->page());
    // The program ends with the main window, whatever else is open.
    window->setTransientParent(&m_mainWindow);
    connectDrags(window->page());
    connect(window, &PanelWindow::titleDragged, this,
            [this, panel](QPointF pointer) { m_places->drag(panel, isOverPlace(panel, pointer)); });
    connect(window, &PanelWindow::titleDropped, this, &PanelWindows::drop);
    connect(window, &QWindow::visibleChanged, this, [this, panel](bool isVisible) {
        if (!isVisible) {
            m_places->close(panel);
        }
    });
    if (m_dragged == panel) {
        // The keyboard and the mouse stay with the window it is pulled out of.
        window->setProperty("_q_showWithoutActivating", true);
    } else if (const QRect before = m_places->windowOf(panel); before.isValid()) {
        window->setGeometry(before);
    } else {
        QRect place(QPoint(), window->size());
        place.moveCenter(m_mainWindow.geometry().center());
        window->setPosition(place.topLeft());
    }
    window->show();
}

void PanelWindows::connectDrags(ui::Screen &screen)
{
    connect(&screen, &ui::Screen::dragged, this, &PanelWindows::drag);
    connect(&screen, &ui::Screen::dropped, this, &PanelWindows::drop);
}

void PanelWindows::drag(const QString &panel, QPointF pointer)
{
    if (m_dragged != panel) {
        m_dragged = panel;
        const PanelWindow *window = m_windows.value(panel);
        m_hold = window != nullptr ? pointer - QPointF(window->framePosition()) : usualHold;
        m_places->put(panel, Place::Window);
    }
    if (PanelWindow *window = m_windows.value(panel)) {
        window->setFramePosition((pointer - m_hold).toPoint());
    }
    m_places->drag(panel, isOverPlace(panel, pointer));
}

void PanelWindows::drop(const QString &panel, QPointF pointer)
{
    m_dragged.clear();
    const bool isBack = isOverPlace(panel, pointer);
    m_places->endDrag();
    if (isBack) {
        m_places->put(panel, Place::Tab);
        m_places->choose(panel);
    } else if (PanelWindow *window = m_windows.value(panel)) {
        window->requestActivate();
    }
}

bool PanelWindows::isOverPlace(const QString &panel, QPointF pointer) const
{
    return m_home != nullptr && m_home->takes(panel, m_home->mapFromGlobal(pointer));
}

} // namespace ao::app

#include "moc_panelwindows.cpp"
