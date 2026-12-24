#include "app/stylepanel.h"

#include "ui/condition.h"

#include <QLineF>

#include <algorithm>
#include <array>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// The options of the format that the theme can set as they are.
constexpr std::array options{u"tint",    u"filter", u"outline", u"opacity", u"brightness", u"scale", u"rotate",
                             u"rainbow", u"mirror", u"glow",    u"wobble",  u"spin",       u"shadow"};

// Where the second color of a painted character begins, in percent from the top: usually below the head.
constexpr int usualSplit = 30;

QString hueOf(const QString &color)
{
    const auto known = look::colorNamed(color);
    return QString::number(known ? std::max(known->hsvHue(), 0) : 0);
}

QString withHue(const QString &degrees)
{
    constexpr int full = 255;
    constexpr int most = 359;
    return QColor::fromHsv(std::clamp(degrees.toInt(), 0, most), full, full).name().sliced(1);
}

} // namespace

StylePanel::StylePanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    handleInput();
    m_screen.embed(u"style-preview"_s, m_preview);
    m_screen.embed(u"style-path"_s, m_path);
    connect(&m_path, &PathInput::drawn, this, &StylePanel::setPath);
    connect(&m_courtroom, &Courtroom::changed, this, &StylePanel::showPreview);
    connect(&m_courtroom.stage(), &stage::Stage::sceneryChanged, this, &StylePanel::showPreview);
    // Nothing is loaded for it before the theme shows it.
    connect(&m_preview, &QQuickItem::windowChanged, this, &StylePanel::showPreview);
    connect(&m_courtroom.sprites(), &stage::Sprites::changed, this, [this](const stage::SpritePointer &sprite) {
        if (sprite == m_sprite) {
            showPreview();
        }
    });
    showPreview();
}

StylePanel::~StylePanel() = default;

void StylePanel::handleInput()
{
    for (const auto *name : options) {
        const QString option(name);
        const auto set = [this, option](const QString &value) { setOption(option, value); };
        // A click on a color, or a control with a value.
        m_handlers.onAction(u"look."_s + option, set);
        m_handlers.onValue(u"look."_s + option, set);
    }
    const auto setMotion = [this](const QString &name) {
        look::Look look = m_courtroom.look();
        // A drawn way would hide it.
        look.path.clear();
        look.motion = look::motionNamed(name);
        m_courtroom.setLook(look);
    };
    m_handlers.onValue(u"look.motion"_s, setMotion);
    m_handlers.onAction(u"look.path.clear"_s, [this](const QString &) { setPath({}); });
    // The kind stays with other colors, and the colors with another kind.
    const auto setGlitch = [this](const QString &kind, const QString &colors) {
        setOption(u"glitch"_s, kind.isEmpty() || colors.isEmpty() ? kind : kind + u'.' + colors);
    };
    const auto glitch = [this] { return look::optionOf(m_courtroom.look(), u"glitch"_s); };
    m_handlers.onValue(u"look.glitch"_s,
                       [setGlitch, glitch](const QString &kind) { setGlitch(kind, glitch().section(u'.', 1)); });
    m_handlers.onAction(u"look.glitch-colors"_s, [setGlitch, glitch](const QString &colors) {
        setGlitch(glitch().section(u'.', 0, 0), colors);
    });

    // Together with a tint this one paints the character.
    m_handlers.onValue(u"look.paint"_s, [this](const QString &isOn) {
        setOption(u"filter"_s, ui::isTrue(isOn) ? look::nameOf(look::Filter::Grayscale) : QString());
    });
    const auto split
        = [this] { return m_courtroom.look().split.value_or(look::Split{.from = usualSplit, .color = Qt::white}); };
    const auto setSplit = [this](const look::Split &value) {
        look::Look look = m_courtroom.look();
        look.split = value;
        m_courtroom.setLook(look);
    };
    m_handlers.onValue(u"look.split"_s, [this, split, setSplit](const QString &isOn) {
        if (ui::isTrue(isOn)) {
            setSplit(split());
        } else {
            setOption(u"split"_s, {});
        }
    });
    m_handlers.onValue(u"look.split.from"_s, [split, setSplit](const QString &percent) {
        setSplit({.from = percent.toInt(), .color = split().color});
    });
    const auto setSplitColor = [split, setSplit](const QString &color) {
        if (const auto known = look::colorNamed(color)) {
            setSplit({.from = split().from, .color = *known});
        }
    };
    m_handlers.onAction(u"look.split.color"_s, setSplitColor);
    m_handlers.onValue(u"look.split.hue"_s,
                       [setSplitColor](const QString &degrees) { setSplitColor(withHue(degrees)); });
    m_handlers.onValue(u"look.tint.hue"_s, [this](const QString &degrees) { setOption(u"tint"_s, withHue(degrees)); });
    m_handlers.onValue(u"look.outline.hue"_s,
                       [this](const QString &degrees) { setOption(u"outline"_s, withHue(degrees)); });

    m_handlers.onValue(u"look.letters"_s,
                       [this](const QString &effect) { m_courtroom.setLetterEffect(look::letterEffectNamed(effect)); });
    m_handlers.onValue(u"look.words"_s, [this](const QString &effect) {
        m_courtroom.setSelectedEffect(look::letterEffectNamed(effect));
    });
    m_handlers.onAction(u"look.words.remove"_s,
                        [this](const QString &index) { m_courtroom.removeWordEffect(index.toLongLong()); });
    m_handlers.onAction(u"look.reset"_s, [this](const QString &) {
        m_courtroom.setLetterEffect(look::LetterEffect::None);
        m_courtroom.setLook({});
    });
}

void StylePanel::setPath(const QList<QPoint> &path)
{
    look::Look look = m_courtroom.look();
    look.path = path;
    m_courtroom.setLook(look);
}

void StylePanel::setOption(const QString &name, const QString &value)
{
    m_courtroom.setLook(look::withOption(m_courtroom.look(), name, value));
}

void StylePanel::showPreview()
{
    const QList<courtroom::Emote> &emotes = m_courtroom.emotes();
    if (m_preview.window() == nullptr || emotes.isEmpty()) {
        m_sprite.reset();
        m_preview.setLayers({});
        return;
    }
    const courtroom::AssetAddresses &assets = m_courtroom.room().assets();
    m_sprite = m_courtroom.sprites().get(
        assets.emote(m_courtroom.character(), emotes.at(m_courtroom.emote()).picture, courtroom::EmotePicture::Idle),
        media::Group::Sprite);
    const viewport::Layer character{.picture = m_sprite->picture, .look = m_courtroom.look()};
    QList<viewport::Layer> layers
        = m_courtroom.stage().background() + QList<viewport::Layer>{character} + m_courtroom.stage().desk();
    for (viewport::Layer &layer : layers) {
        // The stage counts from another moment.
        layer.start = {};
    }
    m_preview.setLayers(layers);
}

namespace {

// The lines from each point to the next, and from the last back to the first, in percent of the field.
QList<ui::Model::Entry> linesOf(const QList<QPoint> &path)
{
    constexpr double wholeField = 100;
    constexpr double percent = wholeField / look::pathGrid;
    constexpr int middle = look::pathGrid / 2;
    QList<ui::Model::Entry> lines;
    for (qsizetype i = 0; i < path.size(); ++i) {
        const QPoint point = path.at(i);
        const QLineF line(point, path.at((i + 1) % path.size()));
        lines.append({{u"id"_s, QString::number(i)},
                      {u"x"_s, QString::number((point.x() + middle) * percent)},
                      {u"y"_s, QString::number((point.y() + middle) * percent)},
                      {u"length"_s, QString::number(line.length() * percent)},
                      // It counts against the clock, and the theme with it.
                      {u"angle"_s, QString::number(-line.angle())}});
    }
    return lines;
}

} // namespace

void StylePanel::addTo(ui::Model &model) const
{
    const look::Look look = m_courtroom.look();
    for (const auto *name : options) {
        const QString option(name);
        const QString value = look::optionOf(look, option);
        model.texts.insert(u"look."_s + option, value);
        model.texts.insert(u"look.%1.%2"_s.arg(option, value.isEmpty() ? u"none"_s : value), flag(true));
    }
    const QString glitch = look::optionOf(look, u"glitch"_s);
    const QString colors = glitch.section(u'.', 1);
    const QString split = look.split ? look.split->color.name().sliced(1) : QString();
    const bool isPainted = look.filter == look::Filter::Grayscale && look.tint;
    model.texts.insert(
        {{u"look.known"_s, flag(m_courtroom.room().features().has(courtroom::feature::messageExtras))},
         {u"look.glitch"_s, glitch.section(u'.', 0, 0)},
         {u"look.glitch-colors.%1"_s.arg(colors.isEmpty() ? u"none"_s : colors), flag(true)},
         {u"look.tint.hue"_s, hueOf(look::optionOf(look, u"tint"_s))},
         {u"look.outline.hue"_s, hueOf(look::optionOf(look, u"outline"_s))},
         {u"look.paint"_s, flag(look.filter == look::Filter::Grayscale)},
         {u"look.painted"_s, flag(isPainted)},
         {u"look.split"_s, flag(look.split.has_value())},
         {u"look.split.from"_s, QString::number(look.split ? look.split->from : usualSplit)},
         {u"look.split.color.%1"_s.arg(split), flag(true)},
         {u"look.split.hue"_s, hueOf(split)},
         {u"look.motion"_s, look::nameOf(look.path.isEmpty() ? look.motion : look::Motion::None)},
         {u"look.path"_s, flag(!look.path.isEmpty())},
         {u"look.selected"_s, m_courtroom.selectedText()},
         {u"look.words"_s, look::nameOf(m_courtroom.selectedEffect())},
         {u"look.words.any"_s, flag(!m_courtroom.wordEffects().isEmpty())},
         {u"look.letters"_s, look::nameOf(m_courtroom.letterEffect())},
         {u"look.usual"_s, flag(look.isUsual() && m_courtroom.letterEffect() == look::LetterEffect::None)}});
    model.lists.insert(u"look.path"_s, linesOf(look.path));
    QList<ui::Model::Entry> words;
    qsizetype index = 0;
    for (const look::EffectRange &range : m_courtroom.wordEffects()) {
        words.append({{u"id"_s, QString::number(index)},
                      {u"text"_s, m_courtroom.text().mid(range.start, range.length)},
                      {u"effect"_s, look::nameOf(range.effect)}});
        ++index;
    }
    model.lists.insert(u"look.words"_s, words);
}

} // namespace ao::app

#include "moc_stylepanel.cpp"
