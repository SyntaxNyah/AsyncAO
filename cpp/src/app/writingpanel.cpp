#include "app/writingpanel.h"

#include "app/chattext.h"
#include "ui/condition.h"

#include <QMetaEnum>

#include <optional>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

namespace {

// The names in the theme are those of the protocol. AO2-Client sends none after the last one here.
constexpr auto lastColor = ao2::TextColor::grey;

QString nameOf(ao2::TextColor color)
{
    return QString::fromLatin1(QMetaEnum::fromType<ao2::TextColor>().valueToKey(static_cast<quint64>(color)));
}

std::optional<ao2::TextColor> colorNamed(const QString &name)
{
    const QByteArray wanted = name.trimmed().toLower().toLatin1();
    const auto color = QMetaEnum::fromType<ao2::TextColor>().keyToValue(wanted.constData());
    return color >= 0 && color <= static_cast<int>(lastColor) ? std::optional(static_cast<ao2::TextColor>(color))
                                                              : std::nullopt;
}

} // namespace

WritingPanel::WritingPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : QObject(page), m_screen(screen), m_courtroom(courtroom)
{
    m_handlers.onAction(u"color.list"_s, [this](const QString &) {
        m_isOpen = !m_isOpen;
        Q_EMIT changed();
    });
    m_handlers.onAction(u"color.pick"_s, [this](const QString &name) {
        if (const auto color = colorNamed(name)) {
            m_isOpen = false;
            m_courtroom.pickColor(*color);
            m_screen.focus(u"say"_s);
        }
    });
    m_handlers.onValue(u"additive"_s, [this](const QString &isOn) {
        m_courtroom.setAdditive(ui::isTrue(isOn));
        m_screen.focus(u"say"_s);
    });
    m_handlers.onValue(u"immediate"_s, [this](const QString &isOn) {
        m_courtroom.setImmediate(ui::isTrue(isOn));
        m_screen.focus(u"say"_s);
    });
    connect(&m_courtroom.room(), &Room::mutedChanged, this, [this] {
        Q_EMIT changed();
        // The field had to let go of the keyboard.
        if (!m_courtroom.room().isMuted()) {
            m_screen.focus(u"say"_s);
        }
    });
}

WritingPanel::~WritingPanel() = default;

void WritingPanel::addTo(ui::Model &model) const
{
    const courtroom::ServerFeatures &features = m_courtroom.room().features();
    const QString color = nameOf(m_courtroom.textColor());
    model.texts.insert({{u"color"_s, color},
                        {u"color.%1"_s.arg(color), flag(true)},
                        {u"color.open"_s, flag(m_isOpen)},
                        {u"color.selected"_s, flag(!m_courtroom.selectedText().isEmpty())},
                        {u"additive"_s, flag(m_courtroom.isAdditive())},
                        {u"additive.can"_s, flag(features.has(courtroom::feature::additiveText))},
                        {u"immediate"_s, flag(m_courtroom.isImmediate())},
                        {u"immediate.can"_s, flag(features.has(courtroom::feature::shownames))},
                        // It is about the preanimation.
                        {u"immediate.off"_s, flag(!m_courtroom.playsPreanimation())},
                        {u"muted"_s, flag(m_courtroom.room().isMuted())}});
    QList<ui::Model::Entry> parts;
    for (const courtroom::ColoredPart &part : m_courtroom.writtenColors()) {
        parts.append({{u"length"_s, QString::number(part.length)}, {u"color"_s, colorInTheme(part.color)}});
    }
    model.lists.insert(u"say.colors"_s, parts);
}

} // namespace ao::app

#include "moc_writingpanel.cpp"
