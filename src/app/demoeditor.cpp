// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/demoeditor.h"

#include "values/savefile.h"

#include <QDir>
#include <QFileInfo>
#include <QLocale>
#include <QTimer>
#include <QUndoCommand>
#include <QtConcurrentRun>

#include <algorithm>
#include <cmath>
#include <functional>
#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;
using std::chrono::milliseconds;

namespace {

constexpr double inSecond = 1000;

QString secondsOf(milliseconds time)
{
    return QLocale::c().toString(static_cast<double>(time.count()) / inSecond, 'f', QLocale::FloatingPointShortest);
}

std::optional<milliseconds> timeOf(const QString &seconds)
{
    // More than anybody waits, and still a number that a file can have.
    constexpr double longest = std::chrono::seconds(std::chrono::days(1)).count();
    bool isNumber = false;
    // Many write it with a comma.
    const double number = QString(seconds).replace(u',', u'.').toDouble(&isNumber);
    if (!isNumber || !(number >= 0 && number <= longest)) {
        return std::nullopt;
    }
    return milliseconds(std::llround(number * inSecond));
}

// Between a line and the one before it. demo::Records without a line can be between them.
milliseconds pauseBefore(const demo::Script &script, qsizetype afterLast, qsizetype record)
{
    milliseconds pause{0};
    for (qsizetype i = afterLast; i <= record; ++i) {
        pause += script.at(i).pause;
    }
    return pause;
}

// What is between them only comes closer to the line before when there is no more room for it.
void setPauseBefore(demo::Records &changed, const demo::Script &script, qsizetype afterLast, qsizetype record,
                    milliseconds pause)
{
    for (qsizetype i = afterLast; i <= record; ++i) {
        demo::Record each = changed.value(i, script.at(i));
        each.pause = i < record ? std::min(each.pause, pause) : pause;
        pause -= each.pause;
        if (each != script.at(i)) {
            changed.insert(i, each);
        }
    }
}

} // namespace

class DemoEditor::Change : public QUndoCommand
{
public:
    // The records are where the line is before and after it.
    Change(DemoPlayer &player, demo::Records after, qsizetype recordBefore, qsizetype recordAfter)
        : m_player(player), m_after(std::move(after)), m_recordBefore(recordBefore), m_recordAfter(recordAfter)
    {
        for (const auto &[place, record] : std::as_const(m_after).asKeyValueRange()) {
            m_before.insert(place, player.script().at(place));
        }
    }

    void undo() override
    {
        m_player.change(m_before);
        m_player.goToRecord(m_recordBefore);
    }
    void redo() override
    {
        m_player.change(m_after);
        m_player.goToRecord(m_recordAfter);
    }

private:
    DemoPlayer &m_player;
    demo::Records m_before;
    demo::Records m_after;
    qsizetype m_recordBefore;
    qsizetype m_recordAfter;
};

DemoEditor::DemoEditor(QString path, std::shared_ptr<DemoPlayer> player)
    : m_path(std::move(path)), m_player(std::move(player))
{
    connect(m_player.get(), &DemoPlayer::lineChanged, this, &DemoEditor::onRecordChanged);
}

DemoEditor::~DemoEditor() = default;

void DemoEditor::setOpen(bool isOpen)
{
    if (m_isOpen == isOpen || m_player->state() != DemoPlayer::State::Ready) {
        return;
    }
    apply();
    m_isOpen = isOpen;
    if (isOpen) {
        m_player->pause();
    }
    load();
    Q_EMIT changed();
}

void DemoEditor::onRecordChanged()
{
    const std::optional<qsizetype> record = m_player->record();
    if (!m_isOpen || record == m_record) {
        return;
    }
    if (isFormChanged()) {
        apply();
        if (record) {
            m_player->goToRecord(*record);
        }
    }
    load();
    Q_EMIT changed();
}

void DemoEditor::load()
{
    m_form.reset();
    m_record = m_isOpen ? m_player->record() : std::nullopt;
    if (m_record) {
        const demo::Script &script = m_player->script();
        if (const auto words = demo::wordsOf(script.at(*m_record))) {
            const qsizetype afterLast = m_player->recordBeside(*m_record, -1).value_or(-1) + 1;
            m_form = {.words = *words, .pause = secondsOf(pauseBefore(script, afterLast, *m_record))};
        }
    }
    m_formBefore = m_form;
}

bool DemoEditor::isPausePossible() const
{
    return !m_form || timeOf(m_form->pause).has_value();
}

void DemoEditor::write(const Form &form)
{
    // It would run away from under the player's hands.
    m_player->pause();
    m_form = form;
    m_go = nullptr;
    m_problem.clear();
    Q_EMIT changed();
}

void DemoEditor::setName(const QString &name)
{
    if (m_form) {
        Form form = *m_form;
        form.words.name = name;
        write(form);
    }
}

void DemoEditor::setText(const QString &text)
{
    if (m_form && m_form->words.text) {
        Form form = *m_form;
        form.words.text = text;
        write(form);
    }
}

void DemoEditor::setPause(const QString &seconds)
{
    if (m_form) {
        Form form = *m_form;
        form.pause = seconds;
        write(form);
    }
}

void DemoEditor::apply()
{
    if (!isFormChanged() || !m_record || !m_form || !m_formBefore) {
        return;
    }
    const qsizetype record = *m_record;
    const Form wanted = *m_form;
    const Form before = *m_formBefore;
    const demo::Script &script = m_player->script();
    demo::Records changed;
    if (wanted.words != before.words) {
        if (const auto rewritten = demo::withWords(script.at(record), wanted.words)) {
            changed.insert(record, *rewritten);
        } else {
            m_problem = tr("A demo cannot have this text.");
        }
    }
    if (const auto pause = timeOf(wanted.pause); pause && wanted.pause != before.pause) {
        const qsizetype afterLast = m_player->recordBeside(record, -1).value_or(-1) + 1;
        setPauseBefore(changed, script, afterLast, record, *pause);
    }
    m_formBefore = m_form;
    push(changed, record);
}

void DemoEditor::push(const demo::Records &changed, qsizetype next)
{
    if (!changed.isEmpty()) {
        m_go = nullptr;
        m_changes.push(new Change(*m_player, changed, m_record.value_or(next), next));
    }
    load();
    Q_EMIT this->changed();
}

void DemoEditor::push(const demo::Records &changed)
{
    const auto isLeft = [this, &changed](qsizetype record) {
        return !changed.value(record, m_player->script().at(record)).packets.isEmpty();
    };
    for (const int direction : {1, -1}) {
        auto record = m_record ? m_record : m_player->recordBeside(-1, direction);
        while (record && !isLeft(*record)) {
            record = m_player->recordBeside(*record, direction);
        }
        if (record) {
            push(changed, *record);
            return;
        }
    }
}

void DemoEditor::changeMany(const std::function<demo::Records(const demo::Script &)> &find)
{
    if (!m_isOpen) {
        return;
    }
    apply();
    QtConcurrent::run([script = m_player->script(), find] {
        return std::pair(script, find(script));
    }).then(this, [this](const std::pair<demo::Script, demo::Records> &found) {
        apply();
        // Otherwise the player has changed something meanwhile, and the records may be others.
        if (m_player->script().constData() == found.first.constData()) {
            push(found.second);
        }
    });
}

void DemoEditor::removeEarlier()
{
    if (m_record) {
        changeMany([record = *m_record](const demo::Script &script) { return demo::startingWith(script, record); });
    }
}

void DemoEditor::removeLater()
{
    if (m_record) {
        changeMany([record = *m_record](const demo::Script &script) { return demo::endingWith(script, record); });
    }
}

bool DemoEditor::canRemoveOoc() const
{
    const auto isOoc = [](const DemoLine &line) { return line.kind == DemoLine::Kind::Ooc; };
    return std::ranges::any_of(m_player->lines(), isOoc) && !std::ranges::all_of(m_player->lines(), isOoc);
}

void DemoEditor::removeOoc()
{
    changeMany(demo::withoutOoc);
}

bool DemoEditor::isNameChanged() const
{
    return m_form && m_formBefore && m_form->words.name != m_formBefore->words.name;
}

void DemoEditor::renameEverywhere()
{
    if (!m_record || !m_form || !m_formBefore || !isNameChanged()) {
        return;
    }
    // The other lines are found by the name that this one still has.
    const QString name = std::exchange(m_form->words.name, m_formBefore->words.name);
    changeMany([record = *m_record, name](const demo::Script &script) { return demo::renamed(script, record, name); });
}

bool DemoEditor::canMove(int steps) const
{
    return m_record && m_player->recordBeside(*m_record, steps).has_value();
}

void DemoEditor::move(int steps)
{
    apply();
    const qsizetype from = m_record.value_or(-1);
    const std::optional<qsizetype> beside = canMove(steps) ? m_player->recordBeside(from, steps) : std::nullopt;
    if (!beside) {
        return;
    }
    const qsizetype target = *beside;
    const demo::Script &script = m_player->script();
    const demo::Record &moved = script.at(from);
    const demo::Record &other = script.at(target);
    const demo::Records changed{{from, {.pause = moved.pause, .packets = other.packets}},
                                {target, {.pause = other.pause, .packets = moved.packets}}};
    push(changed, target);
}

void DemoEditor::remove()
{
    if (!m_record || !canRemove()) {
        return;
    }
    m_form = m_formBefore;
    // The record stays without packets, so that all others keep their places.
    push({{*m_record, {}}});
}

void DemoEditor::undo()
{
    m_go = nullptr;
    // What is only in the form goes first.
    if (isFormChanged()) {
        m_form = m_formBefore;
    } else {
        m_changes.undo();
        load();
    }
    Q_EMIT changed();
}

void DemoEditor::redo()
{
    if (canRedo()) {
        m_go = nullptr;
        m_changes.redo();
        load();
        Q_EMIT changed();
    }
}

QString DemoEditor::usualFile() const
{
    const QFileInfo demo(m_path);
    const QString mark = tr(" (edited)");
    const QString name = demo.completeBaseName();
    return values::unusedFile(demo.dir().filePath(name.endsWith(mark) ? name : name + mark), demo::fileEnding);
}

void DemoEditor::save(const QString &file)
{
    const std::function<void()> go = std::exchange(m_go, nullptr);
    apply();
    QtConcurrent::run([file, script = m_player->script()] {
        return values::saveFile(file, demo::textOf(script).toUtf8());
    }).then(this, [this, file, go, saved = m_changes.index()](const std::expected<void, QString> &result) {
        if (result) {
            m_savedFile = file;
            m_problem.clear();
            // The player can have gone on meanwhile.
            if (m_changes.index() == saved) {
                m_changes.setClean();
            }
            if (go && !isUnsaved()) {
                QTimer::singleShot(0, this, go);
            }
        } else {
            m_problem = result.error();
            m_go = go;
        }
        Q_EMIT changed();
    });
}

void DemoEditor::askBeforeLeaving(const std::function<void()> &go)
{
    if (!isUnsaved()) {
        go();
        return;
    }
    m_go = go;
    Q_EMIT changed();
}

void DemoEditor::stay()
{
    m_go = nullptr;
    Q_EMIT changed();
}

void DemoEditor::discard()
{
    m_form = m_formBefore;
    m_changes.setClean();
    if (const std::function<void()> go = std::exchange(m_go, nullptr)) {
        QTimer::singleShot(0, this, go);
    }
    Q_EMIT changed();
}

} // namespace ao::app

#include "moc_demoeditor.cpp"
