#include "app/commandpanel.h"

#include "app/knownvalues.h"
#include "ui/condition.h"
#include "values/search.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// Of each argument; writing finds the others.
constexpr qsizetype mostValues = 12;
constexpr qsizetype mostAnswers = 60;
constexpr qsizetype favorites = -1;
// Sections after these begin again with the first.
constexpr qsizetype sectionColors = 6;

// It becomes the name of a class.
QString iconName(const QString &given)
{
    const bool isName = std::ranges::all_of(given, [](QChar letter) { return letter.isLetterOrNumber(); });
    return isName ? given.toLower() : QString();
}

bool needsNothing(const courtroom::Command &command)
{
    return command.forms.size() == 1 && command.forms.constFirst().arguments.isEmpty();
}

} // namespace

CommandPanel::CommandPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    connect(&m_courtroom.room(), &Room::commandsChanged, this, &CommandPanel::update);
    // They can be the values of an argument.
    connect(&m_courtroom.room(), &Room::playersChanged, this, [this] {
        if (current() != nullptr) {
            Q_EMIT changed();
        }
    });
    // Its answers.
    connect(&m_courtroom, &Courtroom::oocChanged, this, [this] {
        if (!m_sent.isEmpty()) {
            Q_EMIT changed();
        }
    });
    listGroups();
    listCommands();
}

CommandPanel::~CommandPanel() = default;

void CommandPanel::handleInput()
{
    handleSearch(m_handlers, m_screen,
                 {.value = u"commands.search"_s, .clear = u"commands.clear"_s, .id = u"commands-search"_s},
                 [this](const QString &text) {
                     m_search = text;
                     update();
                 });
    m_handlers.onAction(u"commands.group"_s, [this](const QString &group) {
        m_group = group.toLongLong();
        m_search.clear();
        update();
    });
    m_handlers.onAction(u"command.open"_s, [this](const QString &name) { open(name == m_name ? QString() : name); });
    m_handlers.onAction(u"command.star"_s, [this](const QString &name) { star(name); });
    m_handlers.onAction(u"command.form"_s, [this](const QString &form) {
        // The forms of a command mostly begin the same, so what is filled in stays.
        m_form = form.toLongLong();
        Q_EMIT changed();
    });
    m_handlers.onValues(u"command.value."_s, [this](const QString &argument, const QString &value) {
        fillIn(argument.toLongLong(), value);
    });
    m_handlers.onAction(u"command.pick"_s, [this](const QString &which) {
        pick(which.section(u'.', 0, 0).toLongLong(), which.section(u'.', 1).toLongLong());
    });
    m_handlers.onAction(u"command.run"_s, [this](const QString &name) {
        if (!name.isEmpty()) {
            open(name);
        }
        run();
    });
    m_handlers.onAction(u"command.reset"_s, [this](const QString &) { open(m_name); });
}

void CommandPanel::update()
{
    listGroups();
    listCommands();
    Q_EMIT changed();
}

void CommandPanel::open(const QString &name)
{
    m_name = name;
    m_form = 0;
    m_typed.clear();
    m_sent.clear();
    update();
    if (const courtroom::CommandForm *form = currentForm(); form != nullptr && !form->arguments.isEmpty()) {
        m_screen.focus(u"command-value-0"_s);
    }
}

const courtroom::CommandForm *CommandPanel::currentForm() const
{
    const courtroom::Command *command = current();
    return command != nullptr && m_form >= 0 && m_form < command->forms.size() ? &command->forms.at(m_form) : nullptr;
}

const courtroom::CommandArgument *CommandPanel::argumentAt(qsizetype place) const
{
    const courtroom::CommandForm *form = currentForm();
    return form != nullptr && place >= 0 && place < form->arguments.size() ? &form->arguments.at(place) : nullptr;
}

QList<courtroom::CommandValue> CommandPanel::valuesFor(qsizetype argument) const
{
    const courtroom::CommandForm &form = *currentForm();
    const auto find = [this, &form](const QStringList &typed) {
        const Room &room = m_courtroom.room();
        return room.commands().values(form, typed, [&room](const QString &list) { return knownValues(room, list); });
    };
    QStringList typed;
    for (qsizetype i = 0; i <= argument; ++i) {
        typed.append(m_typed.value(i));
    }
    const courtroom::CommandArgument &wanted = form.arguments.at(argument);
    QList<courtroom::CommandValue> values = find(typed);
    // After one is picked, the others are there to pick instead.
    const QString written = wanted.read(typed.constLast()).current;
    if (wanted.isPicked() || std::ranges::contains(values, written, &courtroom::CommandValue::text)) {
        typed.last().clear();
        values = find(typed);
    }
    if (!wanted.isPicked()) {
        values.resize(std::min(values.size(), mostValues));
    }
    return values;
}

void CommandPanel::fillIn(qsizetype argument, const QString &value)
{
    if (argumentAt(argument) == nullptr) {
        return;
    }
    m_typed.resize(std::max(m_typed.size(), currentForm()->arguments.size()));
    m_typed[argument] = value;
    Q_EMIT changed();
}

void CommandPanel::pick(qsizetype argument, qsizetype value)
{
    const courtroom::CommandArgument *wanted = argumentAt(argument);
    if (wanted == nullptr) {
        return;
    }
    const QList<courtroom::CommandValue> values = valuesFor(argument);
    if (value < 0 || value >= values.size()) {
        return;
    }
    const QString &picked = values.at(value).text;
    const QString before = m_typed.value(argument);
    if (wanted->separator.isEmpty()) {
        fillIn(argument, picked == before ? QString() : picked);
        return;
    }
    auto [given, current] = wanted->read(before);
    // What is only half written makes room for it.
    if (std::ranges::contains(values, current, &courtroom::CommandValue::text)) {
        given.append(current);
    }
    if (given.removeAll(picked) == 0) {
        given.append(picked);
    }
    fillIn(argument, given.join(wanted->separator));
}

void CommandPanel::run()
{
    const courtroom::CommandForm *form = currentForm();
    if (form == nullptr) {
        return;
    }
    const auto line = form->line(current()->name, m_typed);
    if (!line) {
        return;
    }
    const QList<OocLine> &lines = m_courtroom.oocLines();
    m_lineBefore = lines.isEmpty() ? 0 : lines.constLast().number;
    if (m_courtroom.sayOoc(*line)) {
        m_sent = lineToRead(*form);
        Q_EMIT changed();
    }
}

bool CommandPanel::isFavorite(const QString &name) const
{
    return m_courtroom.settings().favoriteCommands().contains(name);
}

void CommandPanel::star(const QString &name)
{
    QStringList names = m_courtroom.settings().favoriteCommands();
    if (names.removeAll(name) == 0) {
        names.append(name);
    }
    m_courtroom.settings().favoriteCommands.set(names);
    update();
}

bool CommandPanel::isShown(const courtroom::Command &command) const
{
    if (const values::Search search(m_search); !search.isEmpty()) {
        return search.finds(u"%1 %2 %3"_s.arg(command.name, command.aliases.join(u' '), command.description));
    }
    return m_group == favorites ? isFavorite(command.name)
                                : command.group == m_courtroom.room().commands().groups().value(m_group);
}

QList<CommandPanel::GroupLook> CommandPanel::groupLooks() const
{
    const courtroom::CommandList &commands = m_courtroom.room().commands();
    QList<GroupLook> looks;
    QStringList sections;
    for (const QString &group : commands.groups()) {
        const auto first = std::ranges::find(commands.all(), group, &courtroom::Command::group);
        if (!sections.contains(first->section)) {
            sections.append(first->section);
        }
        looks.append({.title = group.isEmpty() ? tr("Other") : group,
                      .icon = iconName(first->icon),
                      .color = sections.indexOf(first->section) % sectionColors + 1});
    }
    return looks;
}

void CommandPanel::listGroups()
{
    const courtroom::CommandList &commands = m_courtroom.room().commands();
    if (m_group >= commands.groups().size()) {
        m_group = 0;
    }
    QList<ui::Model::Entry> groups;
    const auto add = [&](qsizetype id, const GroupLook &look, const QString &section, qsizetype count) {
        groups.append({{u"id"_s, QString::number(id)},
                       {u"title"_s, look.title},
                       {u"icon"_s, look.icon},
                       {u"color"_s, QString::number(look.color)},
                       {u"section"_s, section},
                       {u"favorites"_s, flag(id == favorites)},
                       {u"count"_s, QString::number(count)},
                       {u"on"_s, flag(id == m_group && m_search.isEmpty())}});
    };
    add(favorites, {.title = tr("Favorites"), .icon = {}}, {},
        std::ranges::count_if(commands.all(),
                              [this](const courtroom::Command &command) { return isFavorite(command.name); }));
    const QList<GroupLook> looks = groupLooks();
    QString section;
    for (qsizetype i = 0; i < looks.size(); ++i) {
        const QString &group = commands.groups().at(i);
        const auto first = std::ranges::find(commands.all(), group, &courtroom::Command::group);
        const bool isNewSection = first->section != section;
        section = first->section;
        add(i, looks.at(i), isNewSection ? section : QString(),
            std::ranges::count(commands.all(), group, &courtroom::Command::group));
    }
    m_lists.insert(u"commands.groups"_s, groups);
}

void CommandPanel::listCommands()
{
    const courtroom::CommandList &commands = m_courtroom.room().commands();
    const bool isFavorites = m_group == favorites && m_search.isEmpty();
    const auto groupOf = [&](const courtroom::Command *command) {
        return isFavorites ? favorites : commands.groups().indexOf(command->group);
    };
    QList<const courtroom::Command *> shown;
    for (const courtroom::Command &command : commands.all()) {
        if (!command.forms.isEmpty() && isShown(command)) {
            shown.append(&command);
        }
    }
    std::ranges::stable_sort(shown, {}, groupOf);

    const QList<GroupLook> looks = groupLooks();
    QList<ui::Model::Entry> entries;
    for (qsizetype i = 0; i < shown.size(); ++i) {
        const courtroom::Command &command = *shown.at(i);
        const qsizetype group = groupOf(&command);
        const bool isFirst = i == 0 || groupOf(shown.at(i - 1)) != group;
        const bool isLast = i == shown.size() - 1 || groupOf(shown.at(i + 1)) != group;
        ui::Model::Entry entry{{u"id"_s, command.name},
                               {u"description"_s, command.description},
                               {u"star"_s, flag(isFavorite(command.name))},
                               {u"ready"_s, flag(needsNothing(command))},
                               {u"first"_s, flag(isFirst)},
                               {u"last"_s, flag(isLast)},
                               {u"on"_s, flag(command.name == m_name)}};
        if (isFirst) {
            const GroupLook look = isFavorites ? GroupLook{.title = tr("Favorites"), .icon = {}} : looks.at(group);
            entry.insert(u"group"_s, look.title);
            entry.insert(u"icon"_s, look.icon);
            entry.insert(u"color"_s, QString::number(look.color));
            entry.insert(u"favorites"_s, flag(isFavorites));
            entry.insert(u"count"_s, QString::number(std::ranges::count(shown, group, groupOf)));
        }
        entries.append(entry);
    }
    m_lists.insert(u"commands"_s, entries);
}

// Secrets do not show, and what is missing stands in brackets.
QString CommandPanel::lineToRead(const courtroom::CommandForm &form) const
{
    qsizetype last = form.arguments.size() - 1;
    while (last >= 0 && m_typed.value(last).trimmed().isEmpty()) {
        --last;
    }
    QString line = u'/' + current()->name;
    for (qsizetype i = 0; i < form.arguments.size(); ++i) {
        const courtroom::CommandArgument &argument = form.arguments.at(i);
        const QString value = m_typed.value(i).trimmed();
        if (!value.isEmpty()) {
            line += u' ' + (argument.isSecret ? u"••••"_s : value);
        } else if (!argument.isOptional || i < last) {
            line += u" <%1>"_s.arg(argument.name);
        }
    }
    return line;
}

void CommandPanel::addForm(ui::Model &model) const
{
    const courtroom::Command *command = current();
    const courtroom::CommandForm *form = currentForm();
    if (command == nullptr || form == nullptr) {
        return;
    }
    if (command->forms.size() > 1) {
        QList<ui::Model::Entry> forms;
        for (qsizetype i = 0; i < command->forms.size(); ++i) {
            forms.append({{u"id"_s, QString::number(i)},
                          {u"usage"_s, command->forms.at(i).usage},
                          {u"on"_s, flag(i == m_form)}});
        }
        model.lists.insert(u"command.forms"_s, forms);
    }
    QList<ui::Model::Entry> arguments;
    for (qsizetype i = 0; i < form->arguments.size(); ++i) {
        const courtroom::CommandArgument &argument = form->arguments.at(i);
        const QString id = QString::number(i);
        const QString typed = m_typed.value(i);
        arguments.append({{u"id"_s, id},
                          {u"name"_s, argument.name},
                          {u"description"_s, argument.description},
                          {u"usual"_s, argument.usual},
                          {u"optional"_s, flag(argument.isOptional)},
                          {u"secret"_s, flag(argument.isSecret)},
                          {u"picked"_s, flag(argument.isPicked())}});
        model.texts.insert(u"command.value.%1"_s.arg(id), typed);
        const auto [given, written] = argument.read(typed);
        QList<ui::Model::Entry> values;
        const QList<courtroom::CommandValue> possible = valuesFor(i);
        for (const courtroom::CommandValue &value : possible) {
            values.append({{u"id"_s, QString::number(values.size())},
                           {u"text"_s, value.text},
                           {u"detail"_s, value.detail},
                           {u"on"_s, flag(value.text == written || given.contains(value.text))}});
        }
        model.lists.insert(u"command.values.%1"_s.arg(id), values);
    }
    model.lists.insert(u"command.arguments"_s, arguments);
    model.texts.insert(u"command.aliases"_s, command->aliases.join(u", "_s));
    model.texts.insert(u"command.line"_s, lineToRead(*form));
    const auto line = form->line(command->name, m_typed);
    model.texts.insert(u"command.missing"_s, line ? QString() : line.error());
    model.texts.insert(u"command.sent"_s, m_sent);
    if (m_sent.isEmpty()) {
        return;
    }
    QList<ui::Model::Entry> answers;
    for (const OocLine &answer : m_courtroom.oocLines()) {
        if (answer.number > m_lineBefore && answer.isFromServer && answers.size() < mostAnswers) {
            answers.append({{u"text"_s, answer.text}});
        }
    }
    model.lists.insert(u"command.answers"_s, answers);
}

void CommandPanel::addTo(ui::Model &model) const
{
    const bool hasAny = !m_courtroom.room().commands().all().isEmpty();
    model.texts.insert(u"commands.any"_s, flag(hasAny));
    model.texts.insert(u"commands.search"_s, m_search);
    model.texts.insert(u"commands.unfound"_s,
                       flag(hasAny && !m_search.isEmpty() && m_lists.value(u"commands"_s).isEmpty()));
    model.texts.insert(u"commands.unstarred"_s,
                       flag(m_group == favorites && m_search.isEmpty() && m_lists.value(u"commands"_s).isEmpty()));
    model.lists.insert(m_lists);
    addForm(model);
}

} // namespace ao::app

#include "moc_commandpanel.cpp"
