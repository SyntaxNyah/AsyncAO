// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/linkquestion.h"

#include "app/handlers.h"
#include "app/links.h"
#include "ui/clickcatcher.h"
#include "ui/screen.h"
#include "values/webaddress.h"

#include <QKeyEvent>
#include <QQuickWindow>
#include <QtConcurrentRun>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

// Over everything else in the window.
constexpr int questionLevel = 3;

} // namespace

void LinkQuestion::ask(QQuickWindow &window, const QUrl &page)
{
    // One at a time; the last one counts.
    qDeleteAll(window.findChildren<LinkQuestion *>(Qt::FindDirectChildrenOnly));
    if (values::isWebPage(page)) {
        new LinkQuestion(window, page);
    }
}

LinkQuestion::LinkQuestion(QQuickWindow &window, QUrl page)
    : QObject(&window), m_window(window), m_page(std::move(page))
{
    QtConcurrent::run([] { return ui::readTheme(u":/themes/notice"_s); }).then(this, [this](const ui::ReadTheme &read) {
        if (const ui::LoadedTheme look = ui::finishTheme(read)) {
            show(*look);
        }
    });
}

LinkQuestion::~LinkQuestion()
{
    if (m_screen != nullptr) {
        m_screen->setVisible(false);
        m_screen->deleteLater();
    }
}

void LinkQuestion::show(const std::shared_ptr<const ui::Theme> &look)
{
    const ui::Model model{.texts = {{u"link.address"_s, m_page.toString(QUrl::FullyEncoded)},
                                    {u"link.host"_s, m_page.host(QUrl::FullyEncoded)}},
                          .lists = {}};
    m_screen = new ui::Screen(look, u"link"_s, model, m_window.contentItem());
    m_screen->setZ(questionLevel);
    // Nothing below the question can be clicked or scrolled.
    auto *blocker = new ui::ClickCatcher(m_screen);
    blocker->setZ(-1);
    const auto resizeToWindow = [this, blocker] {
        m_screen->setSize(m_window.size());
        blocker->setSize(m_window.size());
    };
    resizeToWindow();
    // Queued, because the screen goes with the click on it.
    auto *actions = new Handlers(*m_screen, m_screen, Qt::QueuedConnection);
    actions->onAction(u"link.yes"_s, [this](const QString &) {
        openWebPage(m_page);
        close();
    });
    actions->onAction(u"link.no"_s, [this](const QString &) { close(); });
    connect(m_window.contentItem(), &QQuickItem::widthChanged, m_screen, resizeToWindow);
    connect(m_window.contentItem(), &QQuickItem::heightChanged, m_screen, resizeToWindow);
    m_window.installEventFilter(this);
}

void LinkQuestion::close()
{
    deleteLater();
    if (m_screen != nullptr) {
        m_screen->setVisible(false);
    }
}

bool LinkQuestion::eventFilter(QObject * /*watched*/, QEvent *event)
{
    if (event->type() != QEvent::KeyPress || m_screen == nullptr || !m_screen->isVisible()
        || static_cast<QKeyEvent *>(event)->key() != Qt::Key_Escape) {
        return false;
    }
    close();
    return true;
}

} // namespace ao::app

#include "moc_linkquestion.cpp"
