// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#pragma once

#include <QJsonObject>
#include <QLatin1StringView>
#include <QList>
#include <QString>
#include <QStringList>
#include <QtCore/qobjectdefs.h>

#include <optional>
#include <variant>

namespace ao2 {
Q_NAMESPACE

// Discriminator for ARUP payloads: 0 = player counts (numbers), 1/2/3 = area metadata strings.
enum class AreaUpdateType {
    player_count,
    status,
    case_manager,
    locked,
};
Q_ENUM_NS(AreaUpdateType)

// Moderator authentication state (AUTH packet).
enum class AuthState {
    logout,
    failed,
    success,
};
Q_ENUM_NS(AuthState)

// Per-character availability in a CharsCheck list.
enum class CharAvailability {
    free,
    taken,
};
Q_ENUM_NS(CharAvailability)

// Desk visibility behavior.
enum class DeskModifier {
    hidden,
    shown,
    hide_during_preanim,
    show_during_preanim,
    hide_and_center_during_preanim,
    show_during_preanim_then_center,
};
Q_ENUM_NS(DeskModifier)

// Emote behavior selector.
enum class EmoteModifier {
    no_preanim,
    preanim,
    preanim_and_objection,
    unused_3,
    unused_4,
    zoom,
    objection_zoom,
};
Q_ENUM_NS(EmoteModifier)

// Sprite mirroring.
enum class Flip {
    none,
    horizontal,
    vertical,
    horizontal_and_vertical,
};
Q_ENUM_NS(Flip)

// Judge-control visibility carried by the JD packet.
enum class JudgeState {
    by_position,
    hidden,
    shown,
};
Q_ENUM_NS(JudgeState)

// MC audio channel.
enum class MusicChannel {
    music,
    ambience,
};
Q_ENUM_NS(MusicChannel)

// Which penalty (health) bar an HP packet updates.
enum class PenaltyBar {
    defense,
    prosecution,
};
Q_ENUM_NS(PenaltyBar)

// PU packet field selector: which playerlist datum the packet updates.
enum class PlayerDataType {
    ooc_name,
    char_name,
    showname,
    area_id,
    ipid,
};
Q_ENUM_NS(PlayerDataType)

// PR packet update type: add or remove a player from the playerlist.
enum class PlayerListUpdate {
    add,
    remove,
};
Q_ENUM_NS(PlayerListUpdate)

// Judge-control overlay animation played by RT.
enum class RTAnimation {
    witness_testimony,
    cross_examination,
    not_guilty,
    guilty,
    end_animation,
    custom,
};
Q_ENUM_NS(RTAnimation)

// Shout / objection selector.
enum class ShoutModifier {
    none,
    hold_it,
    objection,
    take_that,
    custom,
};
Q_ENUM_NS(ShoutModifier)

// Character position.
namespace Side {
inline constexpr QLatin1StringView def{"def"};
inline constexpr QLatin1StringView pro{"pro"};
inline constexpr QLatin1StringView hld{"hld"};
inline constexpr QLatin1StringView hlp{"hlp"};
inline constexpr QLatin1StringView wit{"wit"};
inline constexpr QLatin1StringView jud{"jud"};
inline constexpr QLatin1StringView jur{"jur"};
inline constexpr QLatin1StringView sea{"sea"};
} // namespace Side

// Chat message text color.
enum class TextColor {
    white,
    green,
    red,
    orange,
    blue,
    yellow,
    pink,
    cyan,
    grey,
    rainbow,
};
Q_ENUM_NS(TextColor)

// TI packet command: how to manipulate a timer.
enum class TimerCommand {
    start,
    pause,
    show,
    hide,
};
Q_ENUM_NS(TimerCommand)

// MS screen-effect overlay request: effect name, misc folder, and sound, packed into one
// `name|folder|sound` wire slot.
struct Effect {
    QString name;
    QString folder;
    QString sound;

    bool operator==(const Effect &) const = default;
};

// Transition effects for an MC track change.
struct MusicEffects {
    bool fade_in = false;
    bool fade_out = false;
    bool sync_position = false;
    bool no_repeat = false;

    bool operator==(const MusicEffects &) const = default;
};

// Integer (x, y) screen-coordinate pair carried in MS offset / paired_offset slots.
struct Offset {
    int x = 0;
    int y = 0;

    bool operator==(const Offset &) const = default;
};

struct CIEntriesItem {
    int index = 0;
    QString data;

    bool operator==(const CIEntriesItem &) const = default;
};

struct EIDetails {
    QString name;
    QString description;
    QString type;
    QString image;

    bool operator==(const EIDetails &) const = default;
};

struct EMEntriesItem {
    int index = 0;
    QString name;

    bool operator==(const EMEntriesItem &) const = default;
};

struct FMMusicListItem {
    QString name;

    bool operator==(const FMMusicListItem &) const = default;
};

struct GPMembersItem {
    int uid = 0;
    int char_id = 0;
    QString name;
    QString emote;
    QString side;
    Offset offset;
    Flip flip = Flip::none;
    int order = 0;

    bool operator==(const GPMembersItem &) const = default;
};

struct LEEvidenceItem {
    QString name;
    QString description;
    QString image;

    bool operator==(const LEEvidenceItem &) const = default;
};

struct SCCharDataItem {
    QString name;
    QString desc;
    QString evidence;

    bool operator==(const SCCharDataItem &) const = default;
};

struct SMMusicListItem {
    QString name;

    bool operator==(const SMMusicListItem &) const = default;
};

// Answers AP: the new player's number, or why there is none.
struct APToClient {
    int player_id = 0;
    QString refusal;
    QJsonObject extras;

    bool operator==(const APToClient &) const = default;
};

// Asks for one more player over this connection; akashi's `several_players` feature.
struct APToServer {
    QJsonObject extras;

    bool operator==(const APToServer &) const = default;
};

// Refreshes one column of the area list (player counts, status, case managers or lock state).
struct ARUP {
    AreaUpdateType update_type = AreaUpdateType::player_count;
    QStringList update_data;
    QJsonObject extras;

    bool operator==(const ARUP &) const = default;
};

// Base URL the client downloads missing assets from.
struct ASS {
    QString asset_url;
    QJsonObject extras;

    bool operator==(const ASS &) const = default;
};

// Result of a moderator login or logout.
struct AUTH {
    AuthState auth_state = AuthState::logout;
    QJsonObject extras;

    bool operator==(const AUTH &) const = default;
};

// Server notice shown to the client in a popup.
struct BB {
    QString message;
    QJsonObject extras;

    bool operator==(const BB &) const = default;
};

// Tells a connecting client it is banned.
struct BD {
    QString reason;
    QJsonObject extras;

    bool operator==(const BD &) const = default;
};

// Changes the area background, optionally moving the client to a position.
struct BN {
    QString background;
    std::optional<QString> position;
    QJsonObject extras;

    bool operator==(const BN &) const = default;
};

// Case announcement relayed by the server to clients whose SETCASE preferences match.
struct CASEAToClient {
    QString message;
    bool need_def = false;
    bool need_pro = false;
    bool need_judge = false;
    bool need_jury = false;
    bool need_steno = false;
    QJsonObject extras;

    bool operator==(const CASEAToClient &) const = default;
};

// Announces a case, naming the roles it needs; the server alerts clients whose SETCASE preferences
// match.
struct CASEAToServer {
    QString title;
    bool need_def = false;
    bool need_pro = false;
    bool need_judge = false;
    bool need_jury = false;
    bool need_steno = false;
    QJsonObject extras;

    bool operator==(const CASEAToServer &) const = default;
};

// Character selection request; the server confirms with PV.
struct CC {
    int player_id = 0;
    int char_id = 0;
    QString char_password;
    QJsonObject extras;

    bool operator==(const CC &) const = default;
};

// Keepalive sent periodically from the courtroom; the server answers with CHECK.
struct CH {
    int char_id = 0;
    QJsonObject extras;

    bool operator==(const CH &) const = default;
};

// Keepalive reply to CH; the client uses the round trip as its latency.
struct CHECK {
    QJsonObject extras;

    bool operator==(const CHECK &) const = default;
};

// Legacy batched character list from before SC; webAO's old loader only.
struct CI {
    int batch_index = 0;
    QList<CIEntriesItem> entries;
    QJsonObject extras;

    bool operator==(const CI &) const = default;
};

// Runs a slash command without an OOC line around it; akashi's `command_packets` feature.
struct CMD {
    QString name;
    QString command;
    QStringList arguments;
    QJsonObject extras;

    bool operator==(const CMD &) const = default;
};

// The commands the player may use; sent again whenever they change.
struct CMLToClient {
    QStringList commands;
    QJsonObject extras;

    bool operator==(const CMLToClient &) const = default;
};

// Asks for the commands the player may use, now and whenever they change; akashi's `command_packets`
// feature.
struct CMLToServer {
    QJsonObject extras;

    bool operator==(const CMLToServer &) const = default;
};

// Out-of-character chat message.
struct CTToClient {
    QString name;
    QString message;
    bool is_from_server = false;
    QJsonObject extras;

    bool operator==(const CTToClient &) const = default;
};

// Out-of-character chat message; servers treat a leading `/` as a command.
struct CTToServer {
    QString name;
    QString message;
    QJsonObject extras;

    bool operator==(const CTToServer &) const = default;
};

// Which characters are taken.
struct CharsCheck {
    QList<CharAvailability> taken;
    QJsonObject extras;

    bool operator==(const CharsCheck &) const = default;
};

// Deletes an evidence item from the current area.
struct DE {
    int id = 0;
    QJsonObject extras;

    bool operator==(const DE &) const = default;
};

// Ends the loading handshake; the client leaves the lobby and enters the courtroom.
struct DONE {
    QJsonObject extras;

    bool operator==(const DONE &) const = default;
};

// Replaces an evidence item in the current area.
struct EE {
    int id = 0;
    QString name;
    QString description;
    QString image;
    QJsonObject extras;

    bool operator==(const EE &) const = default;
};

// Legacy single evidence item sent during loading, from before LE; webAO's old loader only.
struct EI {
    int id = 0;
    EIDetails details;
    QJsonObject extras;

    bool operator==(const EI &) const = default;
};

// Legacy batched area and music list from before SM; webAO's old loader only.
struct EM {
    int batch_index = 0;
    QList<EMEntriesItem> entries;
    QJsonObject extras;

    bool operator==(const EM &) const = default;
};

// Full area list; replaces the client's areas.
struct FA {
    QStringList areas;
    QJsonObject extras;

    bool operator==(const FA &) const = default;
};

// Optional protocol features the server supports.
struct FL {
    QStringList features;
    QJsonObject extras;

    bool operator==(const FL &) const = default;
};

// Full music list; replaces the client's music list.
struct FM {
    QList<FMMusicListItem> music_list;
    QJsonObject extras;

    bool operator==(const FM &) const = default;
};

// The members of a pair group, in drawing order; Nyathena's group pairing, sent only on JSON
// connections.
struct GP {
    QString group_id;
    QList<GPMembersItem> members;
    QJsonObject extras;

    bool operator==(const GP &) const = default;
};

// Client hardware ID, sent in reply to decryptor; servers use it for bans.
struct HI {
    QString hdid;
    QJsonObject extras;

    bool operator==(const HI &) const = default;
};

// Sets a penalty bar.
struct HPToClient {
    PenaltyBar bar = PenaltyBar::defense;
    int value = 0;
    QJsonObject extras;

    bool operator==(const HPToClient &) const = default;
};

// Requests a penalty bar change.
struct HPToServer {
    PenaltyBar bar = PenaltyBar::defense;
    int value = 0;
    QJsonObject extras;

    bool operator==(const HPToServer &) const = default;
};

// Server identification, sent after HI; the client replies with its own ID.
struct IDToClient {
    int player_id = 0;
    QString software;
    QString version;
    QJsonObject extras;

    bool operator==(const IDToClient &) const = default;
};

// Client identification, sent in reply to IDToClient.
struct IDToServer {
    QString software;
    QString version;
    QJsonObject extras;

    bool operator==(const IDToServer &) const = default;
};

// Shows or hides the judge controls for this client.
struct JD {
    JudgeState state = JudgeState::by_position;
    QJsonObject extras;

    bool operator==(const JD &) const = default;
};

// Tells the client it was banned; the client returns to the lobby.
struct KB {
    QString reason;
    QJsonObject extras;

    bool operator==(const KB &) const = default;
};

// Tells the client it was kicked; the client returns to the lobby.
struct KK {
    QString reason;
    QJsonObject extras;

    bool operator==(const KK &) const = default;
};

// Full evidence list for the current area.
struct LE {
    QList<LEEvidenceItem> evidence;
    QJsonObject extras;

    bool operator==(const LE &) const = default;
};

// Moderator action: kicks or bans a player.
struct MA {
    int player_id = 0;
    int duration_minutes = 0;
    QString reason;
    QJsonObject extras;

    bool operator==(const MA &) const = default;
};

// Plays a track on a music channel.
struct MCToClient {
    QString name;
    int char_id = 0;
    QString showname;
    bool looping = false;
    MusicChannel channel = MusicChannel::music;
    MusicEffects effects;
    QJsonObject extras;

    bool operator==(const MCToClient &) const = default;
};

// Requests a track, or an area change when `name` is an area name.
struct MCToServer {
    QString name;
    int char_id = 0;
    QString showname;
    MusicEffects effects;
    QJsonObject extras;

    bool operator==(const MCToServer &) const = default;
};

// How the character and the text of the MS that follows look, with the look of its pair partner.
struct MEXToClient {
    QString look;
    QString text_effects;
    QString partner_look;
    QJsonObject extras;

    bool operator==(const MEXToClient &) const = default;
};

// How the character and the text of the client's next MS look; with both fields empty, asks to get
// them for other players' messages too.
struct MEXToServer {
    QString look;
    QString text_effects;
    QJsonObject extras;

    bool operator==(const MEXToServer &) const = default;
};

// In-character message as broadcast by the server, with the pair's data filled in.
struct MSToClient {
    DeskModifier desk_modifier = DeskModifier::shown;
    QString preanim;
    QString character;
    QString emote;
    QString message;
    QString side = QString(Side::def);
    QString sfx_name;
    EmoteModifier emote_modifier = EmoteModifier::no_preanim;
    int char_id = 0;
    int sfx_delay = 0;
    ShoutModifier shout_modifier = ShoutModifier::none;
    std::optional<QString> custom_shout;
    int evidence_id = 0;
    Flip flip = Flip::none;
    bool realization = false;
    TextColor text_color = TextColor::white;
    QString showname;
    int paired_charid = -1;
    int paired_order = 0;
    QString paired_name;
    QString paired_emote;
    Offset offset;
    Offset paired_offset;
    Flip paired_flip = Flip::none;
    bool noninterrupting_preanim = false;
    bool sfx_looping = false;
    bool screenshake = false;
    QString frames_shake;
    QString frames_realization;
    QString frames_sfx;
    bool additive = false;
    Effect effect;
    std::optional<QString> blip_name;
    std::optional<bool> slide;
    QJsonObject extras;

    bool operator==(const MSToClient &) const = default;
};

// In-character message sent by the speaker.
struct MSToServer {
    DeskModifier desk_modifier = DeskModifier::shown;
    QString preanim;
    QString character;
    QString emote;
    QString message;
    QString side = QString(Side::def);
    QString sfx_name = QStringLiteral("0");
    EmoteModifier emote_modifier = EmoteModifier::no_preanim;
    int char_id = 0;
    int sfx_delay = 0;
    ShoutModifier shout_modifier = ShoutModifier::none;
    std::optional<QString> custom_shout;
    int evidence_id = 0;
    Flip flip = Flip::none;
    bool realization = false;
    TextColor text_color = TextColor::white;
    QString showname;
    int paired_charid = -1;
    int paired_order = 0;
    Offset offset;
    bool noninterrupting_preanim = false;
    bool sfx_looping = false;
    bool screenshake = false;
    QString frames_shake = QStringLiteral("-");
    QString frames_realization = QStringLiteral("-");
    QString frames_sfx = QStringLiteral("-");
    bool additive = false;
    Effect effect;
    std::optional<QString> blip_name;
    std::optional<bool> slide;
    QJsonObject extras;

    bool operator==(const MSToServer &) const = default;
};

// Mutes a character: the client may not send IC messages while it plays it.
struct MU {
    int char_id = 0;
    QJsonObject extras;

    bool operator==(const MU &) const = default;
};

// Adds an evidence item to the current area.
struct PE {
    QString name;
    QString description;
    QString image;
    QJsonObject extras;

    bool operator==(const PE &) const = default;
};

// Somebody invites the player into their pair group; the answer is the command `/accept` or `/deny`.
struct PGI {
    int uid = -1;
    QString name;
    QString layout;
    int members = 0;
    int seconds = 0;
    QString group;
    QJsonObject extras;

    bool operator==(const PGI &) const = default;
};

// Where the player stands now, for the others in their pair group, who get it with the next PG.
struct PGP {
    Offset offset;
    Flip flip = Flip::none;
    QJsonObject extras;

    bool operator==(const PGP &) const = default;
};

// The pair group in which the MS that follows is spoken, sent right before that MS and its MEX.
struct PGS {
    QString layout;
    int focus = -1;
    int speaker = -1;
    QStringList members;
    QJsonObject extras;

    bool operator==(const PGS &) const = default;
};

// The pair group of the player, sent again whenever it changes; without members they are in none.
struct PGToClient {
    QString layout;
    int admin = -1;
    int focus = -1;
    QString name;
    QStringList members;
    QJsonObject extras;

    bool operator==(const PGToClient &) const = default;
};

// Asks for PG, PGI and PGS, which are only sent to clients that asked.
struct PGToServer {
    QJsonObject extras;

    bool operator==(const PGToServer &) const = default;
};

// Player count and server description, shown in the lobby.
struct PN {
    int player_count = 0;
    int max_players = 0;
    QString server_description;
    QJsonObject extras;

    bool operator==(const PN &) const = default;
};

// Adds or removes a player-list entry.
struct PR {
    int id = 0;
    PlayerListUpdate type = PlayerListUpdate::add;
    QJsonObject extras;

    bool operator==(const PR &) const = default;
};

// Updates one field of a player-list entry.
struct PU {
    int id = 0;
    PlayerDataType type = PlayerDataType::ooc_name;
    QString data;
    QJsonObject extras;

    bool operator==(const PU &) const = default;
};

// Confirms a character selection (reply to CC).
struct PV {
    int player_id = -1;
    int char_id = 0;
    QJsonObject extras;

    bool operator==(const PV &) const = default;
};

// Requests the character list; the server replies with SC.
struct RC {
    QJsonObject extras;

    bool operator==(const RC &) const = default;
};

// Tells the server the client has loaded its lists; the server sends area state and DONE.
struct RD {
    QJsonObject extras;

    bool operator==(const RD &) const = default;
};

// Requests the music list; the server replies with SM.
struct RM {
    QJsonObject extras;

    bool operator==(const RM &) const = default;
};

// Seeks the currently playing track to an offset.
struct RMC {
    QString to_time;
    QJsonObject extras;

    bool operator==(const RMC &) const = default;
};

// Makes the player this packet's player mark names leave the connection; the first player leaves only
// with the connection.
struct RP {
    QJsonObject extras;

    bool operator==(const RP &) const = default;
};

// Plays a testimony or verdict animation.
struct RTToClient {
    RTAnimation animation = RTAnimation::witness_testimony;
    QString name;
    QJsonObject extras;

    bool operator==(const RTToClient &) const = default;
};

// Requests a testimony or verdict animation.
struct RTToServer {
    RTAnimation animation = RTAnimation::witness_testimony;
    QString name;
    QJsonObject extras;

    bool operator==(const RTToServer &) const = default;
};

// Character list, sent in reply to RC.
struct SC {
    QList<SCCharDataItem> char_data;
    QJsonObject extras;

    bool operator==(const SC &) const = default;
};

// Sets the positions the client offers in its position list.
struct SD {
    QStringList positions;
    QJsonObject extras;

    bool operator==(const SD &) const = default;
};

// Sets which roles the client wants case announcements (CASEA) for.
struct SETCASE {
    QString cases;
    bool will_cm = false;
    bool will_def = false;
    bool will_pro = false;
    bool will_judge = false;
    bool will_jury = false;
    bool will_steno = false;
    QJsonObject extras;

    bool operator==(const SETCASE &) const = default;
};

// List sizes, sent in reply to askchaa; the client then requests SC with RC.
struct SI {
    int char_count = 0;
    int evi_count = 0;
    int mus_count = 0;
    QJsonObject extras;

    bool operator==(const SI &) const = default;
};

// Legacy combined area and music list, sent in reply to RM; the client replies with RD.
struct SM {
    QList<SMMusicListItem> music_list;
    QJsonObject extras;

    bool operator==(const SM &) const = default;
};

// Moves the client to a position.
struct SP {
    QString side = QString(Side::def);
    QJsonObject extras;

    bool operator==(const SP &) const = default;
};

// Sets the client's theme subtheme; akashi sends it for /subtheme.
struct ST {
    QString subtheme;
    bool reload = false;
    QJsonObject extras;

    bool operator==(const ST &) const = default;
};

// The settings of one page, or the list of pages; sent again whenever it changes.
struct STLToClient {
    QString page;
    QStringList settings;
    QJsonObject extras;

    bool operator==(const STLToClient &) const = default;
};

// Asks for one page of settings, or for the list of pages, now and whenever it changes; akashi's
// `settings_list` feature.
struct STLToServer {
    QString page;
    QJsonObject extras;

    bool operator==(const STLToServer &) const = default;
};

// Controls a countdown clock.
struct TI {
    int timer_id = 0;
    TimerCommand command = TimerCommand::start;
    int time = 0;
    QJsonObject extras;

    bool operator==(const TI &) const = default;
};

// Lifts a mute that MU set.
struct UM {
    int char_id = 0;
    QJsonObject extras;

    bool operator==(const UM &) const = default;
};

// Mod call notice delivered to moderators.
struct ZZToClient {
    QString reason;
    QJsonObject extras;

    bool operator==(const ZZToClient &) const = default;
};

// Calls a moderator.
struct ZZToServer {
    QString reason;
    int reported_player_id = -1;
    QJsonObject extras;

    bool operator==(const ZZToServer &) const = default;
};

// Asks for the list sizes to start loading; the server replies with SI.
struct askchaa {
    QJsonObject extras;

    bool operator==(const askchaa &) const = default;
};

// Keepalive some servers send; it needs no reply, and AO2-Client only leaves it out of its debug log.
struct checkconnection {
    QJsonObject extras;

    bool operator==(const checkconnection &) const = default;
};

// First packet from the server; the client replies with HI.
struct decryptor {
    QString value;
    QJsonObject extras;

    bool operator==(const decryptor &) const = default;
};

// Every packet a client can receive.
using PacketToClient = std::variant<
    APToClient,
    ARUP,
    ASS,
    AUTH,
    BB,
    BD,
    BN,
    CASEAToClient,
    CHECK,
    CI,
    CMLToClient,
    CTToClient,
    CharsCheck,
    DONE,
    EI,
    EM,
    FA,
    FL,
    FM,
    GP,
    HPToClient,
    IDToClient,
    JD,
    KB,
    KK,
    LE,
    MCToClient,
    MEXToClient,
    MSToClient,
    MU,
    PGI,
    PGS,
    PGToClient,
    PN,
    PR,
    PU,
    PV,
    RMC,
    RTToClient,
    SC,
    SD,
    SI,
    SM,
    SP,
    ST,
    STLToClient,
    TI,
    UM,
    ZZToClient,
    checkconnection,
    decryptor
>;

// Every packet a server can receive.
using PacketToServer = std::variant<
    APToServer,
    CASEAToServer,
    CC,
    CH,
    CMD,
    CMLToServer,
    CTToServer,
    DE,
    EE,
    HI,
    HPToServer,
    IDToServer,
    MA,
    MCToServer,
    MEXToServer,
    MSToServer,
    PE,
    PGP,
    PGToServer,
    RC,
    RD,
    RM,
    RP,
    RTToServer,
    SETCASE,
    STLToServer,
    ZZToServer,
    askchaa
>;

} // namespace ao2
