// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/inventory.h"

#include <QDir>
#include <QFileInfo>
#include <QLoggingCategory>
#include <QSettings>
#include <QtConcurrentRun>

#include <algorithm>
#include <expected>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcInventory, "ao.app.inventory", QtInfoMsg)

// Saved after every change.
constexpr QLatin1StringView current{"autosave"};
constexpr QLatin1StringView ending{".ini"};
constexpr qsizetype longestName = 100;

// A text with commas that somebody wrote by hand is read as a list.
QString textOf(const QSettings &file, const QString &key, const QString &otherwise)
{
    return file.contains(key) ? file.value(key).toStringList().join(u", "_s) : otherwise;
}

using Loaded = std::expected<QList<Inventory::Item>, QSettings::Status>;

Loaded read(const QString &path)
{
    const QSettings file(path, QSettings::IniFormat);
    QStringList groups = file.childGroups();
    if (file.status() != QSettings::NoError) {
        return std::unexpected(file.status());
    }
    groups.removeAll(u"General"_s);
    std::ranges::stable_sort(groups, {}, [](const QString &group) { return group.toInt(); });
    QList<Inventory::Item> items;
    for (const QString &group : std::as_const(groups)) {
        items.append({.name = textOf(file, group + u"/name"_s, u"<name>"_s),
                      .description = textOf(file, group + u"/description"_s, u"<description>"_s),
                      .image = textOf(file, group + u"/image"_s, u"empty.png"_s)});
    }
    return items;
}

bool writeTo(const QString &path, const QList<Inventory::Item> &items)
{
    if (!QDir().mkpath(QFileInfo(path).path())) {
        return false;
    }
    QSettings file(path, QSettings::IniFormat);
    file.clear();
    int number = 0;
    for (const Inventory::Item &item : items) {
        file.beginGroup(QString::number(number));
        file.setValue(u"name"_s, item.name);
        file.setValue(u"description"_s, item.description);
        file.setValue(u"image"_s, item.image);
        file.endGroup();
        ++number;
    }
    file.sync();
    return file.status() == QSettings::NoError;
}

bool canNameFile(const QString &name)
{
    const auto isBad = [](QChar letter) { return letter < u' ' || uR"(/\:*?"<>|)"_s.contains(letter); };
    return !name.isEmpty() && name.size() <= longestName && !name.startsWith(u'.') && !name.endsWith(u'.')
        && std::ranges::none_of(name, isBad) && name.compare(current, Qt::CaseInsensitive) != 0;
}

} // namespace

Inventory::Inventory(QString folder) : m_folder(std::move(folder))
{
    m_files.setMaxThreadCount(1);
    m_files.setObjectName(u"inventory"_s);
    QtConcurrent::run(&m_files, read, pathOf(current)).then(this, [this](const Loaded &items) {
        // The player can have been faster.
        if (items && !items->isEmpty()) {
            const bool hasMore = !m_items.isEmpty();
            m_items = *items + m_items;
            if (hasMore) {
                write(current);
            }
            Q_EMIT changed();
        }
    });
}

Inventory::~Inventory()
{
    m_files.waitForDone();
}

QString Inventory::pathOf(const QString &name) const
{
    return QDir(m_folder).filePath(name + ending);
}

void Inventory::change(const QList<Item> &items)
{
    m_items = items;
    write(current);
    Q_EMIT changed();
}

void Inventory::add(const Item &item)
{
    change(m_items + QList{item});
}

void Inventory::edit(qsizetype index, const Item &item)
{
    if (index >= 0 && index < m_items.size()) {
        QList<Item> items = m_items;
        items[index] = item;
        change(items);
    }
}

void Inventory::remove(qsizetype index)
{
    if (index >= 0 && index < m_items.size()) {
        QList<Item> items = m_items;
        items.removeAt(index);
        change(items);
    }
}

void Inventory::write(const QString &name)
{
    QtConcurrent::run(&m_files, writeTo, pathOf(name), m_items).then(this, [this, name](bool isWritten) {
        if (!isWritten) {
            qCWarning(lcInventory).noquote() << pathOf(name) << "could not be saved";
            Q_EMIT failed(name);
        }
    });
}

void Inventory::lookForSaved()
{
    const auto namesIn = [](const QString &folder) {
        QStringList names;
        const QFileInfoList files
            = QDir(folder).entryInfoList({u"*"_s + ending}, QDir::Files, QDir::Name | QDir::IgnoreCase);
        for (const QFileInfo &file : files) {
            if (const QString name = file.completeBaseName(); canNameFile(name)) {
                names.append(name);
            }
        }
        return names;
    };
    QtConcurrent::run(&m_files, namesIn, m_folder).then(this, [this](const QStringList &names) {
        if (m_saved != names) {
            m_saved = names;
            Q_EMIT savedChanged();
        }
    });
}

bool Inventory::saveAs(const QString &name)
{
    const QString file = name.trimmed();
    if (!canNameFile(file)) {
        return false;
    }
    write(file);
    lookForSaved();
    return true;
}

void Inventory::load(const QString &name)
{
    if (!canNameFile(name)) {
        return;
    }
    const auto readExisting = [](const QString &path) -> Loaded {
        // Otherwise it would count as an empty one.
        return QFileInfo::exists(path) ? read(path) : std::unexpected(QSettings::AccessError);
    };
    QtConcurrent::run(&m_files, readExisting, pathOf(name)).then(this, [this, name](const Loaded &items) {
        if (items) {
            change(*items);
        } else {
            qCWarning(lcInventory).noquote() << pathOf(name) << "could not be read";
            Q_EMIT failed(name);
        }
    });
}

} // namespace ao::app

#include "moc_inventory.cpp"
