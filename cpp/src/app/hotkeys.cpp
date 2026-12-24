#include "app/hotkeys.h"

#include <QGuiApplication>
#include <QKeySequence>

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

const QKeyCombination noKeys{Qt::Key_unknown};

// The number pad has the same keys once more.
QKeyCombination keysIn(const QKeyEvent &event)
{
    return QKeyCombination(event.modifiers() & ~Qt::KeypadModifier, static_cast<Qt::Key>(event.key()));
}

bool isModifier(int key)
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

QKeyCombination readKeys(const QString &text)
{
    const QKeySequence keys = QKeySequence::fromString(text, QKeySequence::PortableText);
    return keys.isEmpty() ? noKeys : keys[0];
}

const Hotkeys::Hotkey *hotkeyNamed(const QString &name)
{
    const auto *hotkey
        = std::ranges::find(Hotkeys::all, name, [](const Hotkeys::Hotkey &each) { return QString(each.name); });
    return hotkey != Hotkeys::all.end() ? hotkey : nullptr;
}

} // namespace

const std::array<Hotkeys::Hotkey, 15> Hotkeys::all{{
    {.name = "holdit"_L1, .action = "shouts.choose(holdit)"_L1, .usualKey = "Ctrl+1"_L1},
    {.name = "objection"_L1, .action = "shouts.choose(objection)"_L1, .usualKey = "Ctrl+2"_L1},
    {.name = "takethat"_L1, .action = "shouts.choose(takethat)"_L1, .usualKey = "Ctrl+3"_L1},
    {.name = "custom"_L1, .action = "shouts.choose(custom)"_L1, .usualKey = "Ctrl+4"_L1},
    {.name = "emote"_L1, .action = "emote.next"_L1, .usualKey = "Ctrl+E"_L1},
    {.name = "position"_L1, .action = "position.next"_L1, .usualKey = "Ctrl+P"_L1},
    {.name = "silence"_L1, .action = "music.stop"_L1, .usualKey = "Ctrl+M"_L1},
    {.name = "log"_L1, .action = "panel(log)"_L1, .usualKey = "Ctrl+L"_L1},
    {.name = "ooc"_L1, .action = "panel(ooc)"_L1, .usualKey = "Ctrl+O"_L1},
    {.name = "players"_L1, .action = "panel(players)"_L1, .usualKey = "Ctrl+7"_L1},
    {.name = "music"_L1, .action = "panel(music)"_L1, .usualKey = "Ctrl+8"_L1},
    {.name = "evidence"_L1, .action = "over(evidence)"_L1, .usualKey = "Ctrl+9"_L1},
    {.name = "pairing"_L1, .action = "window(pairing)"_L1, .usualKey = "Ctrl+0"_L1},
    {.name = "wardrobe"_L1, .action = "open(wardrobe)"_L1, .usualKey = "Ctrl+6"_L1},
    {.name = "settings"_L1, .action = "open(settings)"_L1, .usualKey = "Ctrl+,"_L1},
}};

Hotkeys::Hotkeys(config::Settings &settings) : m_settings(settings)
{
    qApp->installEventFilter(this);
}

Hotkeys::~Hotkeys() = default;

QKeyCombination Hotkeys::keysOf(const Hotkey &hotkey) const
{
    const QVariantMap own = m_settings.hotkeys();
    const auto chosen = own.constFind(hotkey.name);
    return readKeys(chosen != own.constEnd() ? chosen->toString() : QString(hotkey.usualKey));
}

QString Hotkeys::keyOf(const QString &name) const
{
    const Hotkey *hotkey = hotkeyNamed(name);
    const QKeyCombination keys = hotkey != nullptr ? keysOf(*hotkey) : noKeys;
    return keys == noKeys ? QString() : QKeySequence(keys).toString(QKeySequence::NativeText);
}

void Hotkeys::change(const QString &name)
{
    m_changing = hotkeyNamed(name) == nullptr || name == m_changing ? QString() : name;
    Q_EMIT changed();
}

void Hotkeys::clear(const QString &name)
{
    if (hotkeyNamed(name) != nullptr) {
        m_changing.clear();
        save(name, noKeys);
        Q_EMIT changed();
    }
}

void Hotkeys::reset()
{
    m_changing.clear();
    m_settings.hotkeys.set(QVariantMap());
    Q_EMIT changed();
}

void Hotkeys::save(const QString &name, QKeyCombination keys)
{
    QVariantMap own = m_settings.hotkeys();
    own.insert(name, keys == noKeys ? QString() : QKeySequence(keys).toString(QKeySequence::PortableText));
    m_settings.hotkeys.set(own);
}

void Hotkeys::take(const QKeyEvent &event)
{
    if (event.key() != Qt::Key_Escape) {
        if (!isFree(event)) {
            return;
        }
        const QKeyCombination keys = keysIn(event);
        // A key only does one thing.
        for (const Hotkey &other : all) {
            if (keysOf(other) == keys) {
                save(other.name, noKeys);
            }
        }
        save(m_changing, keys);
    }
    m_changing.clear();
    Q_EMIT changed();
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
    if (!m_changing.isEmpty()) {
        take(key);
        return true;
    }
    const QKeyCombination keys = keysIn(key);
    const auto *hotkey = std::ranges::find_if(all, [this, keys](const Hotkey &each) { return keysOf(each) == keys; });
    if (hotkey == all.end()) {
        return false;
    }
    if (!key.isAutoRepeat()) {
        Q_EMIT pressed(hotkey->action);
    }
    return true;
}

} // namespace ao::app

#include "moc_hotkeys.cpp"
