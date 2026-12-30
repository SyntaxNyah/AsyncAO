// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/evidencepart.h"

#include "ui/flag.h"
#include "values/convert.h"

#include <QDesktopServices>
#include <QDir>
#include <QUrl>

#include <chrono>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

EvidencePart::EvidencePart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page)
{
    handleInput();
    handleWriting();
    handlePictures();
    handleFiles();
    constexpr std::chrono::milliseconds pause{400};
    m_typed.setSingleShot(true);
    m_typed.setInterval(pause);
    connect(&m_typed, &QTimer::timeout, this, [this] {
        if (const auto &draft = m_courtroom.evidence().draft()) {
            m_draftPicture = draft->image;
            Q_EMIT changed();
        }
    });
    updateDraftPicture();
    connect(&m_courtroom.evidence(), &Evidence::changed, this, [this] {
        updateDraftPicture();
        Q_EMIT changed();
    });
    connect(&m_courtroom.evidencePictures(), &EvidencePictures::changed, this, &EvidencePart::changed);
}

void EvidencePart::updateDraftPicture()
{
    const auto &draft = m_courtroom.evidence().draft();
    if (!draft) {
        m_draftPicture.clear();
        m_picksPicture = false;
    } else if (m_draftPicture.isEmpty()) {
        m_draftPicture = draft->image;
    } else if (m_draftPicture != draft->image) {
        m_typed.start();
    }
}

void EvidencePart::show(const std::optional<qsizetype> &looked)
{
    if (m_looked != looked) {
        m_looked = looked;
        Q_EMIT changed();
    }
}

void EvidencePart::handleInput()
{
    Evidence &evidence = m_courtroom.evidence();
    m_handlers.onNumber(u"evidence.choose"_s, {{u"evidence"_s}}, [&evidence](int id) { evidence.choose(id); });
    // What is on the stage.
    m_handlers.onAction(u"evidence.open"_s, [this, &evidence](const QString &) {
        if (const auto &shown = m_courtroom.shownEvidence()) {
            evidence.setShowsInventory(false);
            evidence.choose(shown->index);
            evidence.open();
        }
    });
    m_handlers.onPreview({u"evidence"_s},
                         [this](const std::optional<QString> &id) { show(id ? values::numberIn(*id) : std::nullopt); });
    m_handlers.onAction(u"evidence.examine"_s, {{u"evidence"_s}}, [this, &evidence](const QString &id) {
        show(std::nullopt);
        if (const std::optional<int> piece = values::numberIn(id)) {
            evidence.choose(*piece);
        }
        evidence.open();
    });
    m_handlers.onAction(u"evidence.present"_s, [this, &evidence](const QString &) {
        const bool canPresent = m_courtroom.room().character().has_value();
        evidence.setPresented(canPresent && !evidence.presented());
        goOnWriting();
    });
    m_handlers.onAction(u"evidence.copy"_s, [&evidence](const QString &) { evidence.copy(); });
    m_handlers.onAction(u"evidence.show"_s, [this, &evidence](const QString &which) {
        show(std::nullopt);
        evidence.setShowsInventory(which == u"own");
    });
}

void EvidencePart::handleWriting()
{
    Evidence &evidence = m_courtroom.evidence();
    m_handlers.onAction(u"evidence.add"_s, [this, &evidence](const QString &) {
        show(std::nullopt);
        evidence.begin();
        m_screen.focus(u"evidence-name"_s);
    });
    m_handlers.onAction(u"evidence.close"_s, [&evidence](const QString &) { evidence.close(); });
    m_handlers.onAction(u"evidence.discard"_s, [&evidence](const QString &) { evidence.discard(); });
    m_handlers.onAction(u"evidence.keep-writing"_s, [&evidence](const QString &) { evidence.keepWriting(); });
    m_handlers.onAction(u"evidence.newer"_s, [&evidence](const QString &) { evidence.useNewerVersion(); });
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

void EvidencePart::handlePictures()
{
    m_handlers.onAction(u"evidence.pictures"_s, [this](const QString &) {
        m_picksPicture = !m_picksPicture && m_courtroom.evidence().draft();
        if (m_picksPicture) {
            m_courtroom.evidencePictures().find();
            m_search.focus();
        }
        Q_EMIT changed();
    });
    m_handlers.onAction(u"evidence.pictures.pick"_s, {{u"evidence.pictures"_s, u"name"_s}},
                        [this](const QString &name) {
                            m_draftPicture = name;
                            m_courtroom.evidence().write(&Evidence::Item::image, name);
                        });
    connect(&m_search, &SearchText::changed, this, &EvidencePart::changed);
}

void EvidencePart::handleFiles()
{
    Inventory &inventory = m_courtroom.inventory();
    connect(&inventory, &Inventory::savedChanged, this, &EvidencePart::changed);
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
    m_handlers.onAction(u"evidence.files.load"_s, {{u"evidence.files"_s, u"name"_s}},
                        [this, &inventory](const QString &name) {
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

QString EvidencePart::pictureOf(const QString &image) const
{
    return m_courtroom.room().assets().evidence(image).toString();
}

QString EvidencePart::draftPicture() const
{
    // Another one for every text, and nothing that says which.
    return u"evidence.draft:%1"_s.arg(qHash(m_draftPicture, QHashSeed::globalSeed()));
}

QString EvidencePart::addressOf(const QString &picture) const
{
    return picture == draftPicture() ? pictureOf(m_draftPicture) : picture;
}

void EvidencePart::addTo(ui::Model &model) const
{
    const Evidence &evidence = m_courtroom.evidence();
    const auto chosen = evidence.chosen();
    const auto &draft = evidence.draft();
    const bool isLookedAt = !draft && m_looked && *m_looked >= 0 && *m_looked < evidence.list().size();
    const auto shown = isLookedAt ? m_looked : chosen;
    const Evidence::Item item = shown ? evidence.list().value(*shown) : Evidence::Item();
    model.texts.insert({{u"evidence.none"_s, flag(evidence.list().isEmpty())},
                        {u"evidence.chosen"_s, flag(chosen.has_value())},
                        {u"evidence.unpicked"_s, flag(!chosen)},
                        {u"evidence.shown"_s, flag(shown.has_value())},
                        {u"evidence.name"_s, item.name},
                        {u"evidence.description"_s, item.description},
                        {u"evidence.picture"_s, draft ? draftPicture() : pictureOf(item.image)},
                        {u"evidence.presented"_s, flag(evidence.presented().has_value())},
                        {u"evidence.playing"_s, flag(m_courtroom.room().character().has_value())},
                        {u"evidence.open"_s, flag(draft.has_value())},
                        {u"evidence.new"_s, flag(evidence.isNew())},
                        {u"evidence.modified"_s, flag(evidence.isModified())},
                        {u"evidence.asks"_s, flag(evidence.isAsking())},
                        {u"evidence.changed"_s, flag(evidence.hasNewer())}});
    const QStringList &files = m_courtroom.inventory().saved();
    model.fields.insert(u"evidence.file"_s, m_fileName);
    model.texts.insert({{u"evidence.own"_s, flag(evidence.showsInventory())},
                        {u"evidence.area"_s, flag(!evidence.showsInventory())},
                        {u"evidence.copied"_s, flag(evidence.isCopied())},
                        {u"evidence.files"_s, flag(m_showsFiles && evidence.showsInventory())},
                        {u"evidence.files.any"_s, flag(!files.isEmpty())},
                        {u"evidence.file.known"_s, flag(files.contains(m_fileName.trimmed(), Qt::CaseInsensitive))},
                        {u"evidence.file.failed"_s, flag(!m_failedFile.isEmpty())}});
    QList<ui::Model::Entry> fileList;
    for (const QString &file : files) {
        fileList.append({{u"name"_s, file}, {u"on"_s, flag(file == m_fileName)}});
    }
    model.lists.insert(u"evidence.files"_s, fileList);
    if (draft) {
        model.fields.insert({{u"evidence.draft.name"_s, draft->name},
                             {u"evidence.draft.description"_s, draft->description},
                             {u"evidence.draft.image"_s, draft->image}});
        m_search.addTo(model);
        addPictures(model);
    }
    QList<ui::Model::Entry> entries;
    qsizetype index = 0;
    for (const Evidence::Item &each : evidence.list()) {
        entries.append({{u"id"_s, QString::number(index)},
                        {u"name"_s, each.name},
                        {u"picture"_s, pictureOf(each.image)},
                        {u"on"_s, flag(chosen == index)}});
        ++index;
    }
    model.lists.insert(u"evidence"_s, entries);
}

void EvidencePart::addPictures(ui::Model &model) const
{
    if (!m_picksPicture) {
        return;
    }
    const EvidencePictures &pictures = m_courtroom.evidencePictures();
    QList<ui::Model::Entry> entries;
    for (const EvidencePictures::Picture &picture : pictures.list()) {
        if (m_search.finds(picture.name)) {
            entries.append({{u"name"_s, picture.name},
                            {u"picture"_s, pictureOf(picture.name)},
                            {u"own"_s, flag(picture.isOnlyOwn)},
                            {u"on"_s, flag(picture.name == m_draftPicture)}});
        }
    }
    model.lists.insert(u"evidence.pictures"_s, entries);
    model.texts.insert({{u"evidence.picking"_s, flag(true)},
                        {u"evidence.searching"_s, flag(pictures.isSearching() && pictures.list().isEmpty())},
                        {u"evidence.pictures.any"_s, flag(!entries.isEmpty())},
                        {u"evidence.pictures.count"_s, QString::number(entries.size())}});
}

} // namespace ao::app

#include "moc_evidencepart.cpp"
