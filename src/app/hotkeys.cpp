// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/hotkeys.h"

#include <QGuiApplication>
#include <QKeySequence>
#include <QVariantMap>

#include <algorithm>
#include <array>
#include <chrono>
#include <iterator>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

constexpr QKeyCombination noKeys{Qt::Key_unknown};
// Not for the screen: the steps after it come later.
constexpr QLatin1StringView waitAction{"wait"};
constexpr double longestWaitSeconds = 60;

// The number pad has the same keys once more.
QKeyCombination keysIn(const QKeyEvent &event)
{
    return QKeyCombination(event.modifiers() & ~Qt::KeypadModifier, static_cast<Qt::Key>(event.key()));
}

constexpr bool isModifier(int key)
{
    return key == Qt::Key_Control || key == Qt::Key_Shift || key == Qt::Key_Alt || key == Qt::Key_AltGr
        || key == Qt::Key_Meta || key == Qt::Key_unknown || key == 0;
}

// Writing has to go on working.
bool isFree(const QKeyEvent &event)
{
    const bool isFunctionKey = event.key() >= Qt::Key_F1 && event.key() <= Qt::Key_F35;
    const bool isCombined = event.modifiers().testAnyFlags(Qt::ControlModifier | Qt::AltModifier | Qt::MetaModifier);
    // Windows tells of AltGr as both of them.
    const bool writes = event.modifiers().testFlags(Qt::ControlModifier | Qt::AltModifier) && !event.text().isEmpty()
        && event.text().front().isPrint();
    constexpr std::array edits{QKeySequence::Copy,      QKeySequence::Paste, QKeySequence::Cut,
                               QKeySequence::SelectAll, QKeySequence::Undo,  QKeySequence::Redo};
    return (isFunctionKey || (isCombined && !writes))
        && std::ranges::none_of(edits, [&event](QKeySequence::StandardKey edit) { return event.matches(edit); });
}

bool has(const auto &list, qsizetype index)
{
    return index >= 0 && index < list.size();
}

// The file can have anything.
double percentIn(const QVariant &value)
{
    constexpr double whole = 100;
    const double number = value.toDouble();
    return number >= 0 ? std::min(number, whole) : 0;
}

std::chrono::milliseconds waitTime(QString seconds)
{
    const double wanted = seconds.replace(u',', u'.').toDouble();
    return std::chrono::duration_cast<std::chrono::milliseconds>(
        std::chrono::duration<double>(std::clamp(wanted, 0.0, longestWaitSeconds)));
}

} // namespace

Hotkeys::Hotkeys(config::Settings &settings) : m_settings(settings), m_wait(this)
{
    m_wait.setSingleShot(true);
    connect(&m_wait, &QTimer::timeout, this, &Hotkeys::goOn);
    qApp->installEventFilter(this);
}

Hotkeys::~Hotkeys() = default;

QList<Hotkeys::Action> Hotkeys::actions(const QList<ui::PanelInfo> &panels)
{
    QList<Action> actions{
        {.id = u"say"_s, .title = tr("Say"), .hint = tr("Your message; empty sends what you have written")},
        {.id = u"ooc-say"_s,
         .title = tr("Write in the OOC chat"),
         .hint = tr("Your message, or a command like /pos wit")},
        {.id = waitAction, .title = tr("Wait"), .hint = tr("Seconds, for example 2")},
        {.id = u"emote.use"_s, .title = tr("Use an emote"), .hint = tr("Its name or its number")},
        {.id = u"emote.next"_s, .title = tr("Next emote"), .hint = {}},
        {.id = u"position.use"_s, .title = tr("Go to a position"), .hint = tr("Its name, for example wit")},
        {.id = u"position.next"_s, .title = tr("Next position"), .hint = {}},
        {.id = u"color.pick"_s, .title = tr("Text color"), .hint = tr("Its name, for example red; white for none")},
        {.id = u"shouts.use(holdit)"_s, .title = tr("Shout: Hold it!"), .hint = {}},
        {.id = u"shouts.use(objection)"_s, .title = tr("Shout: Objection!"), .hint = {}},
        {.id = u"shouts.use(takethat)"_s, .title = tr("Shout: Take that!"), .hint = {}},
        {.id = u"shouts.use(custom)"_s, .title = tr("Shout: the character's own"), .hint = {}},
        {.id = u"shouts.use(none)"_s, .title = tr("No shout"), .hint = {}},
        {.id = u"sounds.pick"_s,
         .title = tr("Sound of my messages"),
         .hint = tr("Its name in the files of the server; empty for none")},
        {.id = u"sounds.usual"_s, .title = tr("Sound of my messages: the emote's own"), .hint = {}},
        {.id = u"music.song"_s, .title = tr("Play a song"), .hint = tr("Its name, or a part of it")},
        {.id = u"music.any"_s, .title = tr("Play any song"), .hint = {}},
        {.id = u"music.stop"_s, .title = tr("Stop the music"), .hint = {}},
        {.id = u"judge.testimony"_s, .title = tr("Judge: Testimony"), .hint = {}},
        {.id = u"judge.examination"_s, .title = tr("Judge: Cross-examination"), .hint = {}},
        {.id = u"judge.notguilty"_s, .title = tr("Judge: Not guilty"), .hint = {}},
        {.id = u"judge.guilty"_s, .title = tr("Judge: Guilty"), .hint = {}},
        {.id = u"open(wardrobe)"_s, .title = tr("Open the wardrobe"), .hint = {}},
        {.id = u"server.add-player"_s, .title = tr("Another player on this server"), .hint = {}},
        {.id = u"open(settings)"_s, .title = tr("Open the settings"), .hint = {}},
    };
    for (const ui::PanelInfo &panel : panels) {
        const QString title = panel.title.isEmpty() ? panel.name : panel.title;
        if (panel.start == ui::PanelPlace::Tab) {
            actions.append(
                {.id = u"panel(%1)"_s.arg(panel.name), .title = tr("Show panel: %1").arg(title), .hint = {}});
        } else {
            const QString opens = panel.opens == ui::PanelPlace::Over ? u"over"_s : u"window"_s;
            actions.append(
                {.id = u"%1(%2)"_s.arg(opens, panel.name), .title = tr("%1 on or off").arg(title), .hint = {}});
        }
    }
    return actions;
}

QList<Hotkeys::Hotkey> Hotkeys::list() const
{
    QList<Hotkey> hotkeys;
    const QVariantList saved = m_settings.hotkeys();
    for (const QVariant &entry : saved) {
        const QVariantMap map = entry.toMap();
        const QKeySequence keys = QKeySequence::fromString(map.value(u"keys"_s).toString(), QKeySequence::PortableText);
        Hotkey hotkey{.keys = keys.isEmpty() ? noKeys : keys[0], .steps = {}};
        hotkey.name = map.value(u"name"_s).toString().left(longestName);
        if (map.contains(u"left"_s) && map.contains(u"top"_s)) {
            hotkey.place = QPointF(percentIn(map.value(u"left"_s)), percentIn(map.value(u"top"_s)));
        }
        const QVariantList steps = map.value(u"steps"_s).toList();
        for (const QVariant &step : steps) {
            const QVariantMap parts = step.toMap();
            hotkey.steps.append({.action = parts.value(u"do"_s).toString(), .text = parts.value(u"text"_s).toString()});
        }
        hotkeys.append(hotkey);
    }
    return hotkeys;
}

void Hotkeys::save(const QList<Hotkey> &hotkeys)
{
    QVariantList saved;
    for (const Hotkey &hotkey : hotkeys) {
        QVariantList steps;
        for (const Step &step : hotkey.steps) {
            steps.append(QVariantMap{{u"do"_s, step.action}, {u"text"_s, step.text}});
        }
        const QString keys
            = hotkey.keys == noKeys ? QString() : QKeySequence(hotkey.keys).toString(QKeySequence::PortableText);
        QVariantMap map{{u"keys"_s, keys}, {u"steps"_s, steps}};
        if (!hotkey.name.isEmpty()) {
            map.insert(u"name"_s, hotkey.name);
        }
        if (const auto place = hotkey.place) {
            map.insert(u"left"_s, place->x());
            map.insert(u"top"_s, place->y());
        }
        saved.append(map);
    }
    m_settings.hotkeys.set(saved);
    Q_EMIT changed();
}

QString Hotkeys::textOf(QKeyCombination keys)
{
    return keys == noKeys ? QString() : QKeySequence(keys).toString(QKeySequence::NativeText);
}

void Hotkeys::add()
{
    QList<Hotkey> hotkeys = list();
    if (hotkeys.size() < mostHotkeys) {
        hotkeys.append({.steps = {Step()}});
        m_changing = hotkeys.size() - 1;
        m_wasRefused = false;
        save(hotkeys);
    }
}

void Hotkeys::remove(qsizetype hotkey)
{
    QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey)) {
        hotkeys.removeAt(hotkey);
        m_changing.reset();
        save(hotkeys);
    }
}

void Hotkeys::change(qsizetype hotkey)
{
    if (has(list(), hotkey) && m_changing != hotkey) {
        m_changing = hotkey;
        m_wasRefused = false;
        Q_EMIT changed();
    } else {
        stopChanging();
    }
}

void Hotkeys::stopChanging()
{
    if (m_changing) {
        m_changing.reset();
        m_wasRefused = false;
        Q_EMIT changed();
    }
}

void Hotkeys::addStep(qsizetype hotkey)
{
    QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey) && hotkeys[hotkey].steps.size() < mostSteps) {
        hotkeys[hotkey].steps.append(Step());
        save(hotkeys);
    }
}

void Hotkeys::changeSteps(qsizetype hotkey, qsizetype step, const std::function<void(QList<Step> &)> &change)
{
    QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey) && has(hotkeys[hotkey].steps, step)) {
        change(hotkeys[hotkey].steps);
        save(hotkeys);
    }
}

void Hotkeys::removeStep(qsizetype hotkey, qsizetype step)
{
    changeSteps(hotkey, step, [step](QList<Step> &steps) { steps.removeAt(step); });
}

void Hotkeys::moveStepUp(qsizetype hotkey, qsizetype step)
{
    if (step > 0) {
        changeSteps(hotkey, step, [step](QList<Step> &steps) { steps.swapItemsAt(step - 1, step); });
    }
}

void Hotkeys::setAction(qsizetype hotkey, qsizetype step, const QString &action)
{
    // A text for one action says nothing to another.
    changeSteps(hotkey, step, [step, &action](QList<Step> &steps) { steps[step] = {.action = action, .text = {}}; });
}

void Hotkeys::setText(qsizetype hotkey, qsizetype step, const QString &text)
{
    changeSteps(hotkey, step, [step, &text](QList<Step> &steps) { steps[step].text = text; });
}

void Hotkeys::setName(qsizetype hotkey, const QString &name)
{
    QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey)) {
        hotkeys[hotkey].name = name.left(longestName);
        save(hotkeys);
    }
}

void Hotkeys::setPlace(qsizetype hotkey, std::optional<QPointF> place)
{
    QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey)) {
        hotkeys[hotkey].place = place;
        save(hotkeys);
    }
}

void Hotkeys::run(qsizetype hotkey)
{
    const QList<Hotkey> hotkeys = list();
    if (has(hotkeys, hotkey)) {
        stop();
        m_left = hotkeys.at(hotkey).steps;
        goOn();
    }
}

void Hotkeys::assignKey(const QKeyEvent &event)
{
    if (event.key() == Qt::Key_Escape) {
        stopChanging();
        return;
    }
    if (!isFree(event)) {
        m_wasRefused = true;
        Q_EMIT changed();
        return;
    }
    const QKeyCombination keys = keysIn(event);
    QList<Hotkey> hotkeys = list();
    // A key belongs to one only.
    for (Hotkey &other : hotkeys) {
        if (other.keys == keys) {
            other.keys = noKeys;
        }
    }
    if (const qsizetype hotkey = m_changing.value_or(-1); has(hotkeys, hotkey)) {
        hotkeys[hotkey].keys = keys;
    }
    m_changing.reset();
    m_wasRefused = false;
    save(hotkeys);
}

void Hotkeys::stop()
{
    m_wait.stop();
    m_left.clear();
}

void Hotkeys::goOn()
{
    while (!m_left.isEmpty()) {
        const Step step = m_left.takeFirst();
        if (step.action == waitAction) {
            m_wait.start(waitTime(step.text));
            return;
        }
        if (!step.action.isEmpty()) {
            Q_EMIT requested(ui::Request::ofPlayer(step.action, step.text));
        }
    }
}

bool Hotkeys::eventFilter(QObject *watched, QEvent *event)
{
    if (event->type() != QEvent::KeyPress || !watched->isWindowType()) {
        return false;
    }
    const auto &key = *static_cast<QKeyEvent *>(event);
    if (isModifier(key.key())) {
        return false;
    }
    if (m_changing) {
        assignKey(key);
        return true;
    }
    const QList<Hotkey> hotkeys = list();
    const auto hotkey = std::ranges::find(hotkeys, keysIn(key), &Hotkey::keys);
    if (hotkey == hotkeys.end()) {
        return false;
    }
    if (!key.isAutoRepeat()) {
        run(std::distance(hotkeys.begin(), hotkey));
    }
    return true;
}

} // namespace ao::app

#include "moc_hotkeys.cpp"
