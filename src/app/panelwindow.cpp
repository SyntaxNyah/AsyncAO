// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/panelwindow.h"

#include "ui/flag.h"

#include <QCursor>
#include <QGuiApplication>

#ifdef Q_OS_WIN
#include <qt_windows.h>
#endif

#include <algorithm>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QSize usualSize{360, 560};
constexpr QSize smallestSize{240, 160};

} // namespace

PanelWindow::PanelWindow(const std::shared_ptr<const ui::Theme> &theme, const QString &panel,
                         std::shared_ptr<Courtroom> courtroom, std::shared_ptr<PanelPlaces> places, Pictures &pictures,
                         Hotkeys &hotkeys)
    : m_panel(panel), m_courtroom(std::move(courtroom)), m_places(std::move(places)),
      m_screen(new ui::Screen(theme, screenName, {}, contentItem())),
      m_parts(new CourtroomParts(*m_screen, *m_courtroom, *m_places, nullptr, pictures, hotkeys, m_screen))
{
    const auto &panels = theme->info.panels;
    const auto found = std::ranges::find(panels, panel, &ui::PanelInfo::name);
    const ui::PanelInfo info = found != panels.end() ? *found : ui::PanelInfo{.name = panel};
    setTitle(u"%1 – %2"_s.arg(info.title.isEmpty() ? panel : info.title, QGuiApplication::applicationName()));
    // Without a button to minimise it: it is not in the taskbar, so nobody could bring it back.
    setFlags(Qt::Window | Qt::CustomizeWindowHint | Qt::WindowTitleHint | Qt::WindowSystemMenuHint
             | Qt::WindowMaximizeButtonHint | Qt::WindowCloseButtonHint);
    setMinimumSize(smallestSize);
    resize(info.size.isEmpty() ? usualSize : info.size);
    connect(m_parts, &CourtroomParts::changed, this, &PanelWindow::showPanel);
    showPanel();
    m_screen->setSize(size());
    m_screen->ensurePolished();
}

PanelWindow::~PanelWindow() = default;

void PanelWindow::showPanel()
{
    ui::Model model;
    model.texts = {{u"panel"_s, m_panel}, {u"panel.%1"_s.arg(m_panel), ui::flag(true)}};
    m_parts->addTo(model);
    m_screen->setModel(model);
}

// Windows moves the window itself, and only these messages tell of it.
bool PanelWindow::nativeEvent(const QByteArray &type, void *message, qintptr *result)
{
#ifdef Q_OS_WIN
    switch (static_cast<const MSG *>(message)->message) {
    case WM_MOVING:
        m_isMoved = true;
        Q_EMIT titleDragged(QCursor::pos());
        break;
    case WM_EXITSIZEMOVE:
        if (std::exchange(m_isMoved, false)) {
            Q_EMIT titleDropped(m_panel, QCursor::pos());
        }
        break;
    default:
        break;
    }
#endif
    return QQuickWindow::nativeEvent(type, message, result);
}

void PanelWindow::resizeEvent(QResizeEvent *event)
{
    QQuickWindow::resizeEvent(event);
    m_screen->setSize(size());
}

} // namespace ao::app

#include "moc_panelwindow.cpp"
