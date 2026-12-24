#include "app/evidencepanel.h"

#include "ui/condition.h"

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

EvidencePanel::EvidencePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    connect(&m_courtroom.evidence(), &Evidence::changed, this, &EvidencePanel::changed);
}

EvidencePanel::~EvidencePanel() = default;

void EvidencePanel::handleInput()
{
    Evidence &evidence = m_courtroom.evidence();
    m_handlers.onAction(u"evidence.choose"_s, [&evidence](const QString &id) { evidence.choose(id.toLongLong()); });
    m_handlers.onAction(u"evidence.close"_s, [&evidence](const QString &) { evidence.close(); });
    m_handlers.onAction(u"evidence.present"_s, [this, &evidence](const QString &) {
        const bool canPresent = m_courtroom.room().character().has_value();
        evidence.setPresented(canPresent && !evidence.presented());
        m_screen.focus(u"say"_s);
    });
    m_handlers.onAction(u"evidence.add"_s, [this, &evidence](const QString &) {
        evidence.begin();
        m_screen.focus(u"evidence-name"_s);
    });
    m_handlers.onAction(u"evidence.edit"_s, [this, &evidence](const QString &) {
        evidence.edit();
        m_screen.focus(u"evidence-name"_s);
    });
    m_handlers.onAction(u"evidence.cancel"_s, [&evidence](const QString &) { evidence.cancel(); });
    m_handlers.onAction(u"evidence.newer"_s, [&evidence](const QString &) { evidence.takeNewer(); });
    m_handlers.onAction(u"evidence.delete"_s, [&evidence](const QString &) { evidence.remove(); });
    m_handlers.onAction(u"evidence.save"_s, [this, &evidence](const QString &) {
        if (!evidence.save()) {
            m_screen.focus(u"evidence-name"_s);
        }
    });
    const auto part = [this, &evidence](const QString &name, QString Evidence::Item::*partOfIt) {
        m_handlers.onValue(name, [&evidence, partOfIt](const QString &text) { evidence.write(partOfIt, text); });
    };
    part(u"evidence.draft.name"_s, &Evidence::Item::name);
    part(u"evidence.draft.description"_s, &Evidence::Item::description);
    part(u"evidence.draft.image"_s, &Evidence::Item::image);
}

QString EvidencePanel::pictureOf(const Evidence::Item &item) const
{
    return m_courtroom.room().assets().evidence(item.image).toString();
}

void EvidencePanel::addTo(ui::Model &model) const
{
    const Evidence &evidence = m_courtroom.evidence();
    const auto chosen = evidence.chosen();
    const auto &draft = evidence.draft();
    const Evidence::Item item = chosen ? evidence.list().value(*chosen) : Evidence::Item();
    model.texts.insert({{u"evidence.none"_s, flag(evidence.list().isEmpty())},
                        {u"evidence.chosen"_s, flag(chosen.has_value())},
                        {u"evidence.name"_s, item.name},
                        {u"evidence.description"_s, item.description},
                        {u"evidence.picture"_s, chosen ? pictureOf(item) : QString()},
                        {u"evidence.presented"_s, flag(evidence.presented().has_value())},
                        {u"evidence.playing"_s, flag(m_courtroom.room().character().has_value())},
                        {u"evidence.writing"_s, flag(draft.has_value())},
                        {u"evidence.new"_s, flag(evidence.isNew())},
                        {u"evidence.changed"_s, flag(evidence.hasNewer())}});
    if (draft) {
        model.texts.insert({{u"evidence.draft.name"_s, draft->name},
                            {u"evidence.draft.description"_s, draft->description},
                            {u"evidence.draft.image"_s, draft->image}});
    }
    QList<ui::Model::Entry> &entries = model.lists[u"evidence"_s];
    qsizetype index = 0;
    for (const Evidence::Item &each : evidence.list()) {
        entries.append({{u"id"_s, QString::number(index)}, {u"name"_s, each.name}, {u"picture"_s, pictureOf(each)}});
        ++index;
    }
}

} // namespace ao::app

#include "moc_evidencepanel.cpp"
