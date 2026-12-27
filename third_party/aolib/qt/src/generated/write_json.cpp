// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#include "../dispatch.h"
#include "constraints.h"
#include "tables.h"
#include "../codecs.h"

using namespace Qt::StringLiterals;

namespace ao2::detail {

static void writeJson(JsonWriter &out, const Effect &value)
{
    out.field("name"_L1, value.name);
    out.field("folder"_L1, value.folder);
    out.field("sound"_L1, value.sound);
}

static void writeJson(JsonWriter &out, const MusicEffects &value)
{
    out.field("fade_in"_L1, value.fade_in);
    out.field("fade_out"_L1, value.fade_out);
    out.field("sync_position"_L1, value.sync_position);
    out.field("no_repeat"_L1, value.no_repeat);
}

static void writeJson(JsonWriter &out, const Offset &value)
{
    out.field("x"_L1, value.x);
    out.field("y"_L1, value.y);
}

static void writeJson(JsonWriter &out, const CIEntriesItem &value)
{
    out.field("index"_L1, value.index);
    out.field("data"_L1, value.data);
}

static void writeJson(JsonWriter &out, const EIDetails &value)
{
    out.field("name"_L1, value.name);
    out.field("description"_L1, value.description);
    out.field("type"_L1, value.type);
    out.field("image"_L1, value.image);
}

static void writeJson(JsonWriter &out, const EMEntriesItem &value)
{
    out.field("index"_L1, value.index);
    out.field("name"_L1, value.name);
}

static void writeJson(JsonWriter &out, const FMMusicListItem &value)
{
    out.field("name"_L1, value.name);
}

static void writeJson(JsonWriter &out, const GPMembersItem &value)
{
    out.field("uid"_L1, value.uid);
    out.field("char_id"_L1, value.char_id);
    out.field("name"_L1, value.name);
    out.field("emote"_L1, value.emote);
    out.field("side"_L1, value.side);
    out.field("offset"_L1, value.offset);
    out.field("flip"_L1, value.flip);
    out.field("order"_L1, value.order);
}

static void writeJson(JsonWriter &out, const LEEvidenceItem &value)
{
    out.field("name"_L1, value.name);
    out.field("description"_L1, value.description);
    out.field("image"_L1, value.image);
}

static void writeJson(JsonWriter &out, const SCCharDataItem &value)
{
    out.field("name"_L1, value.name);
    out.field("desc"_L1, value.desc);
    out.field("evidence"_L1, value.evidence);
}

static void writeJson(JsonWriter &out, const SMMusicListItem &value)
{
    out.field("name"_L1, value.name);
}

static void writeJson(JsonWriter &out, const APToClient &packet)
{
    out.field("player_id"_L1, packet.player_id);
    out.field("refusal"_L1, packet.refusal);
}

static void writeJson(JsonWriter &, const APToServer &)
{
}

static void writeJson(JsonWriter &out, const ASS &packet)
{
    out.field("asset_url"_L1, packet.asset_url);
}

static void writeJson(JsonWriter &out, const AUTH &packet)
{
    out.field("auth_state"_L1, packet.auth_state);
}

static void writeJson(JsonWriter &out, const BB &packet)
{
    out.field("message"_L1, packet.message);
}

static void writeJson(JsonWriter &out, const BD &packet)
{
    out.field("reason"_L1, packet.reason);
}

static void writeJson(JsonWriter &out, const BN &packet)
{
    out.field("background"_L1, packet.background);
    out.field("position"_L1, packet.position);
}

static void writeJson(JsonWriter &out, const CASEAToClient &packet)
{
    out.field("message"_L1, packet.message);
    out.field("need_def"_L1, packet.need_def);
    out.field("need_pro"_L1, packet.need_pro);
    out.field("need_judge"_L1, packet.need_judge);
    out.field("need_jury"_L1, packet.need_jury);
    out.field("need_steno"_L1, packet.need_steno);
    out.constant("_legacy"_L1, "1"_L1);
}

static void writeJson(JsonWriter &out, const CASEAToServer &packet)
{
    out.field("title"_L1, packet.title);
    out.field("need_def"_L1, packet.need_def);
    out.field("need_pro"_L1, packet.need_pro);
    out.field("need_judge"_L1, packet.need_judge);
    out.field("need_jury"_L1, packet.need_jury);
    out.field("need_steno"_L1, packet.need_steno);
}

static void writeJson(JsonWriter &out, const CC &packet)
{
    out.field("player_id"_L1, packet.player_id);
    out.field("char_id"_L1, packet.char_id);
    out.field("char_password"_L1, packet.char_password);
}

static void writeJson(JsonWriter &out, const CH &packet)
{
    out.field("char_id"_L1, packet.char_id);
}

static void writeJson(JsonWriter &, const CHECK &)
{
}

static void writeJson(JsonWriter &out, const CI &packet)
{
    out.field("batch_index"_L1, packet.batch_index);
    out.field("entries"_L1, packet.entries);
}

static void writeJson(JsonWriter &out, const CMD &packet)
{
    out.field("name"_L1, packet.name);
    out.field("command"_L1, packet.command);
    out.field("arguments"_L1, packet.arguments);
}

static void writeJson(JsonWriter &out, const CMLToClient &packet)
{
    out.field("commands"_L1, packet.commands);
}

static void writeJson(JsonWriter &, const CMLToServer &)
{
}

static void writeJson(JsonWriter &out, const CTToClient &packet)
{
    out.field("name"_L1, packet.name);
    out.field("message"_L1, packet.message);
    out.field("is_from_server"_L1, packet.is_from_server);
}

static void writeJson(JsonWriter &out, const CTToServer &packet)
{
    out.field("name"_L1, packet.name);
    out.field("message"_L1, packet.message);
}

static void writeJson(JsonWriter &out, const CharsCheck &packet)
{
    out.field("taken"_L1, packet.taken);
}

static void writeJson(JsonWriter &out, const DE &packet)
{
    out.field("id"_L1, packet.id);
}

static void writeJson(JsonWriter &, const DONE &)
{
}

static void writeJson(JsonWriter &out, const EE &packet)
{
    out.field("id"_L1, packet.id);
    out.field("name"_L1, packet.name);
    out.field("description"_L1, packet.description);
    out.field("image"_L1, packet.image);
}

static void writeJson(JsonWriter &out, const EI &packet)
{
    out.field("id"_L1, packet.id);
    out.field("details"_L1, packet.details);
}

static void writeJson(JsonWriter &out, const EM &packet)
{
    out.field("batch_index"_L1, packet.batch_index);
    out.field("entries"_L1, packet.entries);
}

static void writeJson(JsonWriter &out, const FA &packet)
{
    out.field("areas"_L1, packet.areas);
}

static void writeJson(JsonWriter &out, const FL &packet)
{
    out.field("features"_L1, packet.features);
}

static void writeJson(JsonWriter &out, const FM &packet)
{
    out.field("music_list"_L1, packet.music_list);
}

static void writeJson(JsonWriter &out, const GP &packet)
{
    out.field("group_id"_L1, packet.group_id);
    out.field("members"_L1, packet.members);
}

static void writeJson(JsonWriter &out, const HI &packet)
{
    out.field("hdid"_L1, packet.hdid);
}

static void writeJson(JsonWriter &out, const HPToClient &packet)
{
    out.field("bar"_L1, packet.bar);
    out.field("value"_L1, packet.value);
}

static void writeJson(JsonWriter &out, const HPToServer &packet)
{
    out.field("bar"_L1, packet.bar);
    out.field("value"_L1, packet.value);
}

static void writeJson(JsonWriter &out, const IDToClient &packet)
{
    out.field("player_id"_L1, packet.player_id);
    out.field("software"_L1, packet.software);
    out.field("version"_L1, packet.version);
}

static void writeJson(JsonWriter &out, const IDToServer &packet)
{
    out.field("software"_L1, packet.software);
    out.field("version"_L1, packet.version);
}

static void writeJson(JsonWriter &out, const JD &packet)
{
    out.field("state"_L1, packet.state);
}

static void writeJson(JsonWriter &out, const KB &packet)
{
    out.field("reason"_L1, packet.reason);
}

static void writeJson(JsonWriter &out, const KK &packet)
{
    out.field("reason"_L1, packet.reason);
}

static void writeJson(JsonWriter &out, const LE &packet)
{
    out.field("evidence"_L1, packet.evidence);
}

static void writeJson(JsonWriter &out, const MA &packet)
{
    out.field("player_id"_L1, packet.player_id);
    out.field("duration_minutes"_L1, packet.duration_minutes);
    out.field("reason"_L1, packet.reason);
}

static void writeJson(JsonWriter &out, const MCToClient &packet)
{
    out.field("name"_L1, packet.name);
    out.field("char_id"_L1, packet.char_id);
    out.field("showname"_L1, packet.showname);
    out.field("looping"_L1, packet.looping);
    out.field("channel"_L1, packet.channel);
    out.field("effects"_L1, packet.effects);
}

static void writeJson(JsonWriter &out, const MCToServer &packet)
{
    out.field("name"_L1, packet.name);
    out.field("char_id"_L1, packet.char_id);
    out.field("showname"_L1, packet.showname);
    out.field("effects"_L1, packet.effects);
}

static void writeJson(JsonWriter &out, const MEXToClient &packet)
{
    out.field("look"_L1, packet.look);
    out.field("text_effects"_L1, packet.text_effects);
    out.field("partner_look"_L1, packet.partner_look);
}

static void writeJson(JsonWriter &out, const MEXToServer &packet)
{
    out.field("look"_L1, packet.look);
    out.field("text_effects"_L1, packet.text_effects);
}

static void writeJson(JsonWriter &out, const MSToClient &packet)
{
    out.field("desk_modifier"_L1, packet.desk_modifier);
    out.field("preanim"_L1, packet.preanim);
    out.field("character"_L1, packet.character);
    out.field("emote"_L1, packet.emote);
    out.field("message"_L1, packet.message);
    out.field("side"_L1, packet.side);
    out.field("sfx_name"_L1, packet.sfx_name);
    out.field("emote_modifier"_L1, packet.emote_modifier);
    out.field("char_id"_L1, packet.char_id);
    out.field("sfx_delay"_L1, packet.sfx_delay);
    out.field("shout_modifier"_L1, packet.shout_modifier);
    out.field("custom_shout"_L1, packet.custom_shout);
    out.field("evidence_id"_L1, packet.evidence_id);
    out.field("flip"_L1, packet.flip);
    out.field("realization"_L1, packet.realization);
    out.field("text_color"_L1, packet.text_color);
    out.field("showname"_L1, packet.showname);
    out.field("paired_charid"_L1, packet.paired_charid);
    out.field("paired_order"_L1, packet.paired_order);
    out.field("paired_name"_L1, packet.paired_name);
    out.field("paired_emote"_L1, packet.paired_emote);
    out.field("offset"_L1, packet.offset);
    out.field("paired_offset"_L1, packet.paired_offset);
    out.field("paired_flip"_L1, packet.paired_flip);
    out.field("noninterrupting_preanim"_L1, packet.noninterrupting_preanim);
    out.field("sfx_looping"_L1, packet.sfx_looping);
    out.field("screenshake"_L1, packet.screenshake);
    out.field("frames_shake"_L1, packet.frames_shake);
    out.field("frames_realization"_L1, packet.frames_realization);
    out.field("frames_sfx"_L1, packet.frames_sfx);
    out.field("additive"_L1, packet.additive);
    out.field("effect"_L1, packet.effect);
    out.field("blip_name"_L1, packet.blip_name);
    out.field("slide"_L1, packet.slide);
}

static void writeJson(JsonWriter &out, const MSToServer &packet)
{
    out.field("desk_modifier"_L1, packet.desk_modifier);
    out.field("preanim"_L1, packet.preanim);
    out.field("character"_L1, packet.character);
    out.field("emote"_L1, packet.emote);
    out.field("message"_L1, packet.message);
    out.field("side"_L1, packet.side);
    out.field("sfx_name"_L1, packet.sfx_name);
    out.field("emote_modifier"_L1, packet.emote_modifier);
    out.field("char_id"_L1, packet.char_id);
    out.field("sfx_delay"_L1, packet.sfx_delay);
    out.field("shout_modifier"_L1, packet.shout_modifier);
    out.field("custom_shout"_L1, packet.custom_shout);
    out.field("evidence_id"_L1, packet.evidence_id);
    out.field("flip"_L1, packet.flip);
    out.field("realization"_L1, packet.realization);
    out.field("text_color"_L1, packet.text_color);
    out.field("showname"_L1, packet.showname);
    out.field("paired_charid"_L1, packet.paired_charid);
    out.field("paired_order"_L1, packet.paired_order);
    out.field("offset"_L1, packet.offset);
    out.field("noninterrupting_preanim"_L1, packet.noninterrupting_preanim);
    out.field("sfx_looping"_L1, packet.sfx_looping);
    out.field("screenshake"_L1, packet.screenshake);
    out.field("frames_shake"_L1, packet.frames_shake);
    out.field("frames_realization"_L1, packet.frames_realization);
    out.field("frames_sfx"_L1, packet.frames_sfx);
    out.field("additive"_L1, packet.additive);
    out.field("effect"_L1, packet.effect);
    out.field("blip_name"_L1, packet.blip_name);
    out.field("slide"_L1, packet.slide);
}

static void writeJson(JsonWriter &out, const MU &packet)
{
    out.field("char_id"_L1, packet.char_id);
}

static void writeJson(JsonWriter &out, const PE &packet)
{
    out.field("name"_L1, packet.name);
    out.field("description"_L1, packet.description);
    out.field("image"_L1, packet.image);
}

static void writeJson(JsonWriter &out, const PGI &packet)
{
    out.field("uid"_L1, packet.uid);
    out.field("name"_L1, packet.name);
    out.field("layout"_L1, packet.layout);
    out.field("members"_L1, packet.members);
    out.field("seconds"_L1, packet.seconds);
    out.field("group"_L1, packet.group);
}

static void writeJson(JsonWriter &out, const PGP &packet)
{
    out.field("offset"_L1, packet.offset);
    out.field("flip"_L1, packet.flip);
}

static void writeJson(JsonWriter &out, const PGS &packet)
{
    out.field("layout"_L1, packet.layout);
    out.field("focus"_L1, packet.focus);
    out.field("speaker"_L1, packet.speaker);
    out.field("members"_L1, packet.members);
}

static void writeJson(JsonWriter &out, const PGToClient &packet)
{
    out.field("layout"_L1, packet.layout);
    out.field("admin"_L1, packet.admin);
    out.field("focus"_L1, packet.focus);
    out.field("name"_L1, packet.name);
    out.field("members"_L1, packet.members);
}

static void writeJson(JsonWriter &, const PGToServer &)
{
}

static void writeJson(JsonWriter &out, const PN &packet)
{
    out.field("player_count"_L1, packet.player_count);
    out.field("max_players"_L1, packet.max_players);
    out.field("server_description"_L1, packet.server_description);
}

static void writeJson(JsonWriter &out, const PR &packet)
{
    out.field("id"_L1, packet.id);
    out.field("type"_L1, packet.type);
}

static void writeJson(JsonWriter &out, const PU &packet)
{
    out.field("id"_L1, packet.id);
    out.field("type"_L1, packet.type);
    out.field("data"_L1, packet.data);
}

static void writeJson(JsonWriter &out, const PV &packet)
{
    out.field("player_id"_L1, packet.player_id);
    out.constant("_cid"_L1, "CID"_L1);
    out.field("char_id"_L1, packet.char_id);
}

static void writeJson(JsonWriter &, const RC &)
{
}

static void writeJson(JsonWriter &, const RD &)
{
}

static void writeJson(JsonWriter &, const RM &)
{
}

static void writeJson(JsonWriter &out, const RMC &packet)
{
    out.field("to_time"_L1, packet.to_time);
}

static void writeJson(JsonWriter &, const RP &)
{
}

static void writeJson(JsonWriter &out, const RTToClient &packet)
{
    out.field("animation"_L1, packet.animation);
    out.field("name"_L1, packet.name);
}

static void writeJson(JsonWriter &out, const RTToServer &packet)
{
    out.field("animation"_L1, packet.animation);
    out.field("name"_L1, packet.name);
}

static void writeJson(JsonWriter &out, const SC &packet)
{
    out.field("char_data"_L1, packet.char_data);
}

static void writeJson(JsonWriter &out, const SD &packet)
{
    out.field("positions"_L1, packet.positions);
}

static void writeJson(JsonWriter &out, const SETCASE &packet)
{
    out.field("cases"_L1, packet.cases);
    out.field("will_cm"_L1, packet.will_cm);
    out.field("will_def"_L1, packet.will_def);
    out.field("will_pro"_L1, packet.will_pro);
    out.field("will_judge"_L1, packet.will_judge);
    out.field("will_jury"_L1, packet.will_jury);
    out.field("will_steno"_L1, packet.will_steno);
}

static void writeJson(JsonWriter &out, const SI &packet)
{
    out.field("char_count"_L1, packet.char_count);
    out.field("evi_count"_L1, packet.evi_count);
    out.field("mus_count"_L1, packet.mus_count);
}

static void writeJson(JsonWriter &out, const SM &packet)
{
    out.field("music_list"_L1, packet.music_list);
}

static void writeJson(JsonWriter &out, const SP &packet)
{
    out.field("side"_L1, packet.side);
}

static void writeJson(JsonWriter &out, const ST &packet)
{
    out.field("subtheme"_L1, packet.subtheme);
    out.field("reload"_L1, packet.reload);
}

static void writeJson(JsonWriter &out, const STLToClient &packet)
{
    out.field("page"_L1, packet.page);
    out.field("settings"_L1, packet.settings);
}

static void writeJson(JsonWriter &out, const STLToServer &packet)
{
    out.field("page"_L1, packet.page);
}

static void writeJson(JsonWriter &out, const TI &packet)
{
    out.field("timer_id"_L1, packet.timer_id);
    out.field("command"_L1, packet.command);
    out.field("time"_L1, packet.time);
}

static void writeJson(JsonWriter &out, const UM &packet)
{
    out.field("char_id"_L1, packet.char_id);
}

static void writeJson(JsonWriter &out, const ZZToClient &packet)
{
    out.field("reason"_L1, packet.reason);
}

static void writeJson(JsonWriter &out, const ZZToServer &packet)
{
    out.field("reason"_L1, packet.reason);
    out.field("reported_player_id"_L1, packet.reported_player_id);
}

static void writeJson(JsonWriter &, const askchaa &)
{
}

static void writeJson(JsonWriter &, const checkconnection &)
{
}

static void writeJson(JsonWriter &out, const decryptor &packet)
{
    out.field("value"_L1, packet.value);
}

std::expected<QString, WriteError> writeJson(const PacketToClient &packet)
{
    return std::visit([](const auto &alternative) { return writeJsonOf(alternative); }, packet);
}

std::expected<QString, WriteError> writeJson(const PacketToServer &packet)
{
    return std::visit([](const auto &alternative) { return writeJsonOf(alternative); }, packet);
}

} // namespace ao2::detail
