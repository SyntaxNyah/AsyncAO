#include "app/evidencepanel.h"

#include "ui/condition.h"

#include <QDesktopServices>
#include <QDir>
#include <QUrl>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

EvidencePanel::EvidencePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    handleFiles();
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
    m_handlers.onAction(u"evidence.copy"_s, [&evidence](const QString &) { evidence.copy(); });
    m_handlers.onAction(u"evidence.show"_s, [&evidence](const QString &which) { evidence.setOwn(which == u"own"); });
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

void EvidencePanel::handleFiles()
{
    Inventory &inventory = m_courtroom.inventory();
    connect(&inventory, &Inventory::savedChanged, this, &EvidencePanel::changed);
    connect(&inventory, &Inventory::failed, this, [this](const QString &name) {
        m_failedFile = name;
        Q_EMIT changed();
    });
    m_handlers.onAction(u"evidence.files"_s, [this, &inventory](const QString &) {
        m_showsFiles = !m_showsFiles;
        m_failedFile.clear();
        if (m_showsFiles) {
            inventory.lookForSaved();
        }
        Q_EMIT changed();
    });
    m_handlers.onValue(u"evidence.file"_s, [this](const QString &name) {
        m_fileName = name;
        m_failedFile.clear();
        Q_EMIT changed();
    });
    m_handlers.onAction(u"evidence.files.save"_s, [this, &inventory](const QString &) {
        if (inventory.saveAs(m_fileName)) {
            m_failedFile.clear();
        } else {
            m_failedFile = m_fileName;
            m_screen.focus(u"evidence-file"_s);
        }
        Q_EMIT changed();
    });
    m_handlers.onAction(u"evidence.files.load"_s, [this, &inventory](const QString &name) {
        m_fileName = name;
        m_failedFile.clear();
        inventory.load(name);
        Q_EMIT changed();
    });
    m_handlers.onAction(u"evidence.files.folder"_s, [&inventory](const QString &) {
        // Nothing has been saved in it before the first time.
        QDir().mkpath(inventory.folder());
        QDesktopServices::openUrl(QUrl::fromLocalFile(inventory.folder()));
    });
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
    const QStringList &files = m_courtroom.inventory().saved();
    model.texts.insert({{u"evidence.own"_s, flag(evidence.isOwn())},
                        {u"evidence.area"_s, flag(!evidence.isOwn())},
                        {u"evidence.copied"_s, flag(evidence.isCopied())},
                        {u"evidence.files"_s, flag(m_showsFiles && evidence.isOwn())},
                        {u"evidence.files.any"_s, flag(!files.isEmpty())},
                        {u"evidence.file"_s, m_fileName},
                        {u"evidence.file.known"_s, flag(files.contains(m_fileName.trimmed(), Qt::CaseInsensitive))},
                        {u"evidence.file.failed"_s, m_failedFile}});
    QList<ui::Model::Entry> &fileList = model.lists[u"evidence.files"_s];
    for (const QString &file : files) {
        fileList.append({{u"name"_s, file}, {u"on"_s, flag(file == m_fileName)}});
    }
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
