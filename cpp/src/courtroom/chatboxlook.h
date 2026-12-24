#pragma once

#include <QByteArray>
#include <QColor>
#include <QHash>
#include <QRectF>
#include <QString>

#include <ao2/packets.h>
#include <optional>

namespace ao::courtroom {

// The letters of a name or a text in a chatbox. Sizes are in the pixels of its stage.
struct ChatboxLetters
{
    double size = 0;
    QColor color;
    bool isBold = false;
    // Empty when nobody names one.
    QString font{}; // NOLINT(readability-redundant-member-init)
    // Around each letter; nothing for none.
    std::optional<QColor> outline{}; // NOLINT(readability-redundant-member-init)
};

// How the chatbox that a character brings is laid out, on a stage of that size. The box is on the stage; the name and
// the text are in the box.
struct ChatboxLook
{
    QSizeF stage;
    QRectF box;
    QRectF name;
    QRectF text;
    // How much wider the name gets with each of the wider pictures.
    double extraNameWidth = 0;
    Qt::Alignment nameAlignment = Qt::AlignLeft;
    ChatboxLetters nameLetters;
    ChatboxLetters textLetters;
    // Only those that its files say.
    QHash<ao2::TextColor, QColor> colors{}; // NOLINT(readability-redundant-member-init)
};

// The files of its folder; each may be empty. What they leave out is as in AO2's own theme.
struct ChatboxFiles
{
    // courtroom_design.ini
    QByteArray design{}; // NOLINT(readability-redundant-member-init)
    // courtroom_fonts.ini
    QByteArray fonts{}; // NOLINT(readability-redundant-member-init)
    // chat_config.ini, or config.ini in old ones
    QByteArray colors{}; // NOLINT(readability-redundant-member-init)
};

[[nodiscard]] ChatboxLook readChatboxLook(const ChatboxFiles &files);

} // namespace ao::courtroom
