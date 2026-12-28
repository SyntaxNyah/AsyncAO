// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/writingpart.h"

#include "app/chattext.h"
#include "ui/flag.h"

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

WritingPart::WritingPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page)
{
    connect(&m_list, &OpenState::changed, this, &WritingPart::changed);
    m_handlers.onAction(u"color.pick"_s, [this](const QString &name) {
        if (const auto color = colorNamed(name)) {
            m_list.close();
            m_courtroom.pickColor(*color);
            goOnWriting();
        }
    });
    m_handlers.onValue(u"additive"_s, [this](const QString &isOn) {
        m_courtroom.setAdditive(ui::isTrue(isOn));
        goOnWriting();
    });
    m_handlers.onValue(u"immediate"_s, [this](const QString &isOn) {
        m_courtroom.setImmediate(ui::isTrue(isOn));
        goOnWriting();
    });
    m_handlers.onMessage(u"say"_s, [this](const QString &text) {
        if (text.isEmpty()) {
            m_courtroom.say();
        } else {
            m_courtroom.say(text);
        }
    });
    m_handlers.onValue(u"say"_s, [this](const QString &text) { m_courtroom.write(text); });
    connect(&m_screen, &ui::Screen::textSelected, this, [this](const QString &name, qsizetype start, qsizetype length) {
        if (name == u"say") {
            m_courtroom.selectText(start, length);
        }
    });
    m_handlers.onValue(u"showname"_s, [this](const QString &name) { m_courtroom.setShowname(name); });
    m_handlers.onValue(u"preanimation"_s, [this](const QString &isOn) {
        m_courtroom.setPlaysPreanimation(ui::isTrue(isOn));
        goOnWriting();
    });
    connect(&m_courtroom.room(), &Room::mutedChanged, this, [this] {
        Q_EMIT changed();
        // The field had to let go of the keyboard.
        if (!m_courtroom.room().isMuted()) {
            goOnWriting();
        }
    });
}

void WritingPart::addTo(ui::Model &model) const
{
    const courtroom::ServerFeatures &features = m_courtroom.room().features();
    const QString color = nameOf(m_courtroom.textColor());
    model.fields.insert(u"say"_s, m_courtroom.text());
    model.fields.insert(u"showname"_s, m_courtroom.showname());
    model.texts.insert({{u"showname.usual"_s, m_courtroom.usualShowname()},
                        {u"shownames"_s, flag(features.has(courtroom::feature::shownames))},
                        {u"preanimation"_s, flag(m_courtroom.playsPreanimation())},
                        {u"color"_s, color},
                        {u"color.%1"_s.arg(color), flag(true)},
                        {u"color.selected"_s, flag(!m_courtroom.selectedText().isEmpty())},
                        {u"additive"_s, flag(m_courtroom.isAdditive())},
                        {u"additive.can"_s, flag(features.has(courtroom::feature::additiveText))},
                        {u"immediate"_s, flag(m_courtroom.isImmediate())},
                        {u"immediate.can"_s, flag(features.has(courtroom::feature::shownames))},
                        // It is about the preanimation.
                        {u"immediate.off"_s, flag(!m_courtroom.playsPreanimation())},
                        {u"muted"_s, flag(m_courtroom.room().isMuted())}});
    m_list.addTo(model);
    QList<ui::Model::Entry> parts;
    for (const courtroom::ColoredPart &part : m_courtroom.writtenColors()) {
        parts.append({{u"length"_s, QString::number(part.length)}, {u"color"_s, colorInTheme(part.color)}});
    }
    model.lists.insert(u"say.colors"_s, parts);
}

} // namespace ao::app

#include "moc_writingpart.cpp"
