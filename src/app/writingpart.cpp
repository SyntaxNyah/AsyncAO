// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/writingpart.h"

#include "app/chattext.h"
#include "ui/flag.h"

#include <algorithm>

namespace ao::app {

using namespace Qt::StringLiterals;
using ui::flag;

WritingPart::WritingPart(ui::Screen &screen, Courtroom &courtroom, QObject *page)
    : CourtroomPart(screen, courtroom, page)
{
    connect(&m_list, &OpenState::changed, this, &WritingPart::changed);
    onStep(u"color"_s, [this](int step) {
        constexpr int count = static_cast<int>(ao2::TextColor::grey) + 1;
        const ao2::TextColor color = m_courtroom.selectedText().isEmpty()
            ? m_courtroom.textColor()
            : courtroom::selectedMarks(m_courtroom.draft()).color;
        // One that no menu has can only come from the server.
        const auto place = std::min<qsizetype>(static_cast<int>(color), count - 1);
        m_courtroom.pickColor(static_cast<ao2::TextColor>(stepFrom(place, step, count)));
    });
    m_handlers.onAction(u"color.pick"_s, [this](const QString &name) {
        if (const auto color = textColorNamed(name)) {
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
    for (const courtroom::WrittenPiece &part : m_courtroom.writtenColors()) {
        const QString own = colorInTheme(part.color);
        parts.append({{u"length"_s, QString::number(part.length)},
                      {u"color"_s, part.isCode ? u"var(--chat-code, %1)"_s.arg(own) : own}});
    }
    model.lists.insert(u"say.colors"_s, parts);
}

} // namespace ao::app

#include "moc_writingpart.cpp"
