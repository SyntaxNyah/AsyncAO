#include "app/panelwindows.h"

#include <utility>

namespace ao::app {

using Place = PanelPlaces::Place;

namespace {

// Where the pointer holds the title bar of a window that was just pulled out.
constexpr QPointF usualHold{70, 14};

} // namespace

PanelWindows::PanelWindows(std::shared_ptr<const ui::Theme> theme, std::shared_ptr<Courtroom> courtroom,
                           Pictures &pictures, QQuickWindow &mainWindow)
    : m_theme(std::move(theme)), m_courtroom(std::move(courtroom)), m_pictures(pictures), m_mainWindow(mainWindow)
{
    connect(&m_courtroom->places(), &PanelPlaces::changed, this, &PanelWindows::follow);
    follow();
}

PanelWindows::~PanelWindows()
{
    for (PanelWindow *window : std::as_const(m_windows)) {
        // It would still tell that it closes.
        window->disconnect(this);
        delete window;
    }
}

void PanelWindows::setHome(ui::Screen &screen)
{
    if (m_home != &screen) {
        m_home = &screen;
        followDrags(screen);
    }
}

void PanelWindows::follow()
{
    const QStringList wanted = m_courtroom->places().inWindows();
    for (const QString &panel : wanted) {
        if (!m_windows.contains(panel)) {
            add(panel);
        }
    }
    m_windows.removeIf([&wanted](const std::pair<const QString &, PanelWindow *&> &entry) {
        if (wanted.contains(entry.first)) {
            return false;
        }
        // It can be the one that tells of the drop.
        entry.second->disconnect();
        entry.second->hide();
        entry.second->deleteLater();
        return true;
    });
}

void PanelWindows::add(const QString &panel)
{
    auto *window = new PanelWindow(m_theme, panel, m_courtroom, m_pictures);
    m_windows.insert(panel, window);
    Q_EMIT opened(window->page());
    // The program ends with the main window, whatever else is open.
    window->setTransientParent(&m_mainWindow);
    followDrags(window->page());
    connect(window, &PanelWindow::titleDragged, this,
            [this, panel](QPointF pointer) { m_courtroom->places().drag(panel, isOverPlace(panel, pointer)); });
    connect(window, &PanelWindow::titleDropped, this, &PanelWindows::drop);
    connect(window, &QWindow::visibleChanged, this, [this, panel](bool isVisible) {
        if (!isVisible) {
            m_courtroom->places().close(panel);
        }
    });
    if (m_dragged == panel) {
        // The keyboard and the mouse stay with the window it is pulled out of.
        window->setProperty("_q_showWithoutActivating", true);
    } else {
        QRect place(QPoint(), window->size());
        place.moveCenter(m_mainWindow.geometry().center());
        window->setPosition(place.topLeft());
    }
    window->show();
}

void PanelWindows::followDrags(ui::Screen &screen)
{
    connect(&screen, &ui::Screen::dragged, this, &PanelWindows::drag);
    connect(&screen, &ui::Screen::dropped, this, &PanelWindows::drop);
}

void PanelWindows::drag(const QString &panel, QPointF pointer)
{
    if (m_dragged != panel) {
        m_dragged = panel;
        const PanelWindow *known = m_windows.value(panel);
        m_hold = known != nullptr ? pointer - QPointF(known->framePosition()) : usualHold;
        m_courtroom->places().put(panel, Place::Window);
    }
    if (PanelWindow *window = m_windows.value(panel)) {
        window->setFramePosition((pointer - m_hold).toPoint());
    }
    m_courtroom->places().drag(panel, isOverPlace(panel, pointer));
}

void PanelWindows::drop(const QString &panel, QPointF pointer)
{
    m_dragged.clear();
    PanelPlaces &places = m_courtroom->places();
    const bool isBack = isOverPlace(panel, pointer);
    places.endDrag();
    if (isBack) {
        places.put(panel, Place::Tab);
        places.choose(panel);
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
