#pragma once

#include "config/settings.h"
#include "courtroom/assetaddresses.h"
#include "courtroom/chatmessage.h"
#include "stage/stage.h"

#include <QHash>
#include <QString>

#include <ao2/packets.h>
#include <memory>
#include <optional>

namespace ao::app {

// The evidence that a message has brought on the stage, as it was then.
struct ShownEvidence
{
    qsizetype index = 0;
    ao2::LEEvidenceItem item;
    bool isOnTheLeft = true;
    // The message before has presented it too.
    bool isAgain = false;
};

// What the player wants to see.
[[nodiscard]] stage::StageOptions stageOptions(const config::Settings &settings);
// The same of a single message.
[[nodiscard]] std::shared_ptr<const courtroom::ChatMessage>
asWanted(const std::shared_ptr<const courtroom::ChatMessage> &message, const config::Settings &settings);

// The stage and its chatbox, as the theme gets them.
[[nodiscard]] QHash<QString, QString> stageValues(const stage::Stage &stage);
// Those that change while a text appears.
[[nodiscard]] QHash<QString, QString> textValues(const stage::ShownText &text);
// Whoever comments from the corner.
[[nodiscard]] QHash<QString, QString> commentValues(const stage::Comments &comments);
[[nodiscard]] QHash<QString, QString> evidenceValues(const std::optional<ShownEvidence> &evidence,
                                                     const courtroom::AssetAddresses &assets);

} // namespace ao::app
