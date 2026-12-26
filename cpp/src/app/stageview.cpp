#include "app/stageview.h"

#include "app/stagevalues.h"

namespace ao::app {

using namespace Qt::StringLiterals;

StageView::StageView(ui::Screen &screen, const stage::Stage &stage, const StageItems &items, QObject *parent,
                     timing::TimeSource &time)
    : QObject(parent), m_screen(screen), m_stage(stage), m_text(nullptr, time), m_comment(nullptr, time)
{
    connect(&m_stage, &stage::Stage::textChanged, this, &StageView::showText);
    m_screen.embed(u"viewport"_s, *items.viewport);
    m_screen.embed(u"effect"_s, *items.overChatbox);
    m_screen.embed(u"sticker"_s, *items.sticker);
    m_screen.embed(u"message"_s, m_text);
    connect(&m_stage.comments(), &stage::Comments::textChanged, this, &StageView::showComment);
    m_screen.embed(u"comment-picture"_s, *items.comment);
    m_screen.embed(u"comment-message"_s, m_comment);
    showText();
    showComment();
}

StageView::~StageView() = default;

void StageView::showText()
{
    const stage::ShownText &shown = m_stage.text();
    m_text.show(shown);
    const QHash<QString, QString> values = textValues(shown);
    for (const auto &[name, value] : values.asKeyValueRange()) {
        m_screen.setValue(name, value);
    }
}

void StageView::showComment()
{
    const stage::Comments &comments = m_stage.comments();
    m_comment.show(comments.text());
    const QHash<QString, QString> values = commentValues(comments);
    for (const auto &[name, value] : values.asKeyValueRange()) {
        m_screen.setValue(name, value);
    }
}

} // namespace ao::app

#include "moc_stageview.cpp"
