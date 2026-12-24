#include "app/panelwindow.h"

#include "app/handlers.h"
#include "ui/condition.h"

#include <QGuiApplication>
#include <QUrl>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QSize usualSize{360, 560};
constexpr QSize smallestSize{240, 160};

} // namespace

PanelWindow::PanelWindow(const std::shared_ptr<const ui::Theme> &theme, const QString &panel,
                         std::shared_ptr<Courtroom> courtroom, Pictures &pictures)
    : m_panel(panel), m_courtroom(std::move(courtroom)), m_screen(new ui::Screen(theme, screenName, {}, contentItem())),
      m_panels(new Panels(*m_screen, *m_courtroom, m_screen))
{
    setTitle(u"%1 – %2"_s.arg(panel.first(1).toUpper() + panel.sliced(1), QGuiApplication::applicationName()));
    setMinimumSize(smallestSize);
    resize(usualSize);
    connect(m_panels, &Panels::changed, this, &PanelWindow::showPanel);
    connect(m_courtroom.get(), &Courtroom::changed, this, &PanelWindow::showPanel);
    connect(m_screen, &ui::Screen::assetWanted, this, [this, &pictures](const QString &name) {
        pictures.show(*m_screen, name, QUrl(name), media::Group::CharacterIcon);
    });
    // Queued, because the window can go with it.
    auto *actions = new Handlers(*m_screen, m_screen, Qt::QueuedConnection);
    actions->onAction(u"dock-back"_s, [this](const QString &name) {
        m_courtroom->setDocked(name, true);
        close();
    });
    showPanel();
    m_screen->setSize(size());
    m_screen->ensurePolished();
}

PanelWindow::~PanelWindow() = default;

void PanelWindow::showPanel()
{
    ui::Model model;
    model.texts = {{u"panel"_s, m_panel}, {u"panel.%1"_s.arg(m_panel), ui::flag(true)}};
    m_panels->addTo(model);
    m_screen->setModel(model);
}

void PanelWindow::resizeEvent(QResizeEvent *event)
{
    QQuickWindow::resizeEvent(event);
    m_screen->setSize(size());
}

} // namespace ao::app

#include "moc_panelwindow.cpp"
