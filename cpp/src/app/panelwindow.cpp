#include "app/panelwindow.h"

#include "app/handlers.h"
#include "ui/condition.h"

#include <QCursor>
#include <QGuiApplication>

#ifdef Q_OS_WIN
#include <qt_windows.h>
#endif

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QSize usualSize{360, 560};
// Its picture is as high as three quarters of its width.
constexpr QSize previewSize{360, 308};
constexpr QSize smallestSize{240, 160};

} // namespace

PanelWindow::PanelWindow(const std::shared_ptr<const ui::Theme> &theme, const QString &panel,
                         std::shared_ptr<Courtroom> courtroom, std::shared_ptr<PanelPlaces> places, Pictures &pictures)
    : m_panel(panel), m_courtroom(std::move(courtroom)), m_places(std::move(places)),
      m_screen(new ui::Screen(theme, screenName, {}, contentItem())),
      m_panels(new Panels(*m_screen, *m_courtroom, m_screen)),
      m_emotePreview(new EmotePreview(*m_screen, *m_courtroom, *m_places, EmotePreview::Place::Window, m_screen))
{
    setTitle(u"%1 – %2"_s.arg(panel.first(1).toUpper() + panel.sliced(1), QGuiApplication::applicationName()));
    // Without a button to minimise it: it is not in the taskbar, so nobody could bring it back.
    setFlags(Qt::Window | Qt::CustomizeWindowHint | Qt::WindowTitleHint | Qt::WindowSystemMenuHint
             | Qt::WindowMaximizeButtonHint | Qt::WindowCloseButtonHint);
    setMinimumSize(smallestSize);
    resize(panel == EmotePreview::panel ? previewSize : usualSize);
    connect(m_emotePreview, &EmotePreview::changed, this, &PanelWindow::showPanel);
    connect(m_panels, &Panels::changed, this, &PanelWindow::showPanel);
    connect(m_courtroom.get(), &Courtroom::changed, this, &PanelWindow::showPanel);
    connect(m_screen, &ui::Screen::assetWanted, this,
            [this, &pictures](const QString &name) { pictures.showOfCourtroom(*m_screen, name); });
    connect(m_screen, &ui::Screen::soundWanted, m_courtroom.get(), &Courtroom::playSound);
    connect(m_places.get(), &PanelPlaces::changed, this, &PanelWindow::showPanel);
    m_places->handleActions(*new Handlers(*m_screen, m_screen));
    showPanel();
    m_screen->setSize(size());
    m_screen->ensurePolished();
}

PanelWindow::~PanelWindow() = default;

void PanelWindow::showPanel()
{
    ui::Model model;
    model.texts = {{u"panel"_s, m_panel}, {u"panel.%1"_s.arg(m_panel), ui::flag(true)}};
    m_places->addTo(model);
    m_panels->addTo(model);
    m_emotePreview->addTo(model);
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
