// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/windowplace.h"

#include <QEvent>
#include <QGuiApplication>
#include <QRect>
#include <QScreen>

#include <algorithm>
#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

QVariantMap toMap(const QRect &place)
{
    return {{u"x"_s, place.x()}, {u"y"_s, place.y()}, {u"width"_s, place.width()}, {u"height"_s, place.height()}};
}

QRect fromMap(const QVariantMap &map)
{
    return {map.value(u"x"_s).toInt(), map.value(u"y"_s).toInt(), map.value(u"width"_s).toInt(),
            map.value(u"height"_s).toInt()};
}

// Enough of its top is on a screen to take hold of it.
bool canBeReached(const QRect &place)
{
    constexpr int width = 100;
    constexpr int height = 20;
    const QRect top(place.topLeft(), QSize(place.width(), height));
    return std::ranges::any_of(QGuiApplication::screens(), [&top](const QScreen *screen) {
        const QRect seen = screen->availableGeometry().intersected(top);
        return seen.width() >= width && seen.height() >= height;
    });
}

} // namespace

WindowPlace::WindowPlace(QWindow &window, config::Settings &settings) : m_window(window), m_settings(settings)
{
    restore();
    window.installEventFilter(this);
    constexpr std::chrono::milliseconds rest{500};
    m_later.setSingleShot(true);
    m_later.setInterval(rest);
    connect(&m_later, &QTimer::timeout, this, &WindowPlace::save);
    const auto saveLater = [this] { m_later.start(); };
    connect(&window, &QWindow::xChanged, this, saveLater);
    connect(&window, &QWindow::yChanged, this, saveLater);
    connect(&window, &QWindow::widthChanged, this, saveLater);
    connect(&window, &QWindow::heightChanged, this, saveLater);
    connect(&window, &QWindow::windowStateChanged, this, saveLater);
}

WindowPlace::~WindowPlace() = default;

bool WindowPlace::eventFilter(QObject *watched, QEvent *event)
{
    if (event->type() == QEvent::Close) {
        save();
    }
    return QObject::eventFilter(watched, event);
}

void WindowPlace::restore()
{
    const QRect place = fromMap(m_settings.windowPlace());
    if (place.isValid() && canBeReached(place)) {
        m_window.setGeometry(place);
    }
    if (m_settings.windowIsMaximized()) {
        m_window.setWindowStates(Qt::WindowMaximized);
    }
}

void WindowPlace::save()
{
    m_later.stop();
    const Qt::WindowStates states = m_window.windowStates();
    // Where it goes back to from there is what counts.
    if (!m_window.isVisible() || states.testFlag(Qt::WindowMinimized) || states.testFlag(Qt::WindowFullScreen)) {
        return;
    }
    const bool isMaximized = states.testFlag(Qt::WindowMaximized);
    m_settings.windowIsMaximized.set(isMaximized);
    if (!isMaximized) {
        m_settings.windowPlace.set(toMap(m_window.geometry()));
    }
}

} // namespace ao::app

#include "moc_windowplace.cpp"
