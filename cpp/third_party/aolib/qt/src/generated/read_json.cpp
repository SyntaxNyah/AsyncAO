// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#include "../dispatch.h"
#include "constraints.h"
#include "tables.h"
#include "../codecs.h"

using namespace Qt::StringLiterals;

namespace ao2::detail {

static void readJson(JsonReader &in, Effect &value)
{
    in.string("name"_L1, value.name, Need::Required);
    in.string("folder"_L1, value.folder, Need::Required);
    in.string("sound"_L1, value.sound, Need::Required);
}

static void readJson(JsonReader &in, MusicEffects &value)
{
    in.boolean("fade_in"_L1, value.fade_in, Need::Required);
    in.boolean("fade_out"_L1, value.fade_out, Need::Required);
    in.boolean("sync_position"_L1, value.sync_position, Need::Required);
    in.boolean("no_repeat"_L1, value.no_repeat, Need::Optional);
}

static void readJson(JsonReader &in, Offset &value)
{
    in.integer("x"_L1, value.x, Need::Required);
    in.integer("y"_L1, value.y, Need::Required);
}

static void readJson(JsonReader &in, CIEntriesItem &value)
{
    in.integer("index"_L1, value.index, Need::Required);
    in.string("data"_L1, value.data, Need::Required);
}

static void readJson(JsonReader &in, EIDetails &value)
{
    in.string("name"_L1, value.name, Need::Required);
    in.string("description"_L1, value.description, Need::Required);
    in.string("type"_L1, value.type, Need::Required);
    in.string("image"_L1, value.image, Need::Required);
}

static void readJson(JsonReader &in, EMEntriesItem &value)
{
    in.integer("index"_L1, value.index, Need::Required);
    in.string("name"_L1, value.name, Need::Required);
}

static void readJson(JsonReader &in, FMMusicListItem &value)
{
    in.string("name"_L1, value.name, Need::Required);
}

static void readJson(JsonReader &in, GPMembersItem &value)
{
    in.integer("uid"_L1, value.uid, Need::Required);
    in.integer("char_id"_L1, value.char_id, Need::Required);
    in.string("name"_L1, value.name, Need::Required);
    in.string("emote"_L1, value.emote, Need::Required);
    in.string("side"_L1, value.side, Need::Required);
    in.object("offset"_L1, value.offset, Need::Required);
    in.enumeration("flip"_L1, value.flip, Need::Required);
    in.integer("order"_L1, value.order, Need::Required);
}

static void readJson(JsonReader &in, LEEvidenceItem &value)
{
    in.string("name"_L1, value.name, Need::Required);
    in.string("description"_L1, value.description, Need::Required);
    in.string("image"_L1, value.image, Need::Required);
}

static void readJson(JsonReader &in, SCCharDataItem &value)
{
    in.string("name"_L1, value.name, Need::Required);
    in.string("desc"_L1, value.desc, Need::Optional);
    in.string("evidence"_L1, value.evidence, Need::Optional);
}

static void readJson(JsonReader &in, SMMusicListItem &value)
{
    in.string("name"_L1, value.name, Need::Required);
}

static void readJson(JsonReader &in, APToClient &packet)
{
    in.integer("player_id"_L1, packet.player_id, Need::Required);
    in.string("refusal"_L1, packet.refusal, Need::Optional);
}

static void readJson(JsonReader &, APToServer &)
{
}

static void readJson(JsonReader &in, ASS &packet)
{
    in.string("asset_url"_L1, packet.asset_url, Need::Required);
}

static void readJson(JsonReader &in, AUTH &packet)
{
    in.enumeration("auth_state"_L1, packet.auth_state, Need::Required);
}

static void readJson(JsonReader &in, BB &packet)
{
    in.string("message"_L1, packet.message, Need::Required);
}

static void readJson(JsonReader &in, BD &packet)
{
    in.string("reason"_L1, packet.reason, Need::Required);
}

static void readJson(JsonReader &in, BN &packet)
{
    in.string("background"_L1, packet.background, Need::Required);
    in.string("position"_L1, packet.position);
}

static void readJson(JsonReader &in, CASEAToClient &packet)
{
    in.string("message"_L1, packet.message, Need::Required);
    in.boolean("need_def"_L1, packet.need_def, Need::Optional);
    in.boolean("need_pro"_L1, packet.need_pro, Need::Optional);
    in.boolean("need_judge"_L1, packet.need_judge, Need::Optional);
    in.boolean("need_jury"_L1, packet.need_jury, Need::Optional);
    in.boolean("need_steno"_L1, packet.need_steno, Need::Optional);
    in.ignore("_legacy"_L1);
}

static void readJson(JsonReader &in, CASEAToServer &packet)
{
    in.string("title"_L1, packet.title, Need::Optional);
    in.boolean("need_def"_L1, packet.need_def, Need::Optional);
    in.boolean("need_pro"_L1, packet.need_pro, Need::Optional);
    in.boolean("need_judge"_L1, packet.need_judge, Need::Optional);
    in.boolean("need_jury"_L1, packet.need_jury, Need::Optional);
    in.boolean("need_steno"_L1, packet.need_steno, Need::Optional);
}

static void readJson(JsonReader &in, CC &packet)
{
    in.integer("player_id"_L1, packet.player_id, Need::Required);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
    in.string("char_password"_L1, packet.char_password, Need::Optional);
}

static void readJson(JsonReader &in, CH &packet)
{
    in.integer("char_id"_L1, packet.char_id, Need::Required);
}

static void readJson(JsonReader &, CHECK &)
{
}

static void readJson(JsonReader &in, CI &packet)
{
    in.integer("batch_index"_L1, packet.batch_index, Need::Required);
    in.list("entries"_L1, packet.entries, Need::Required);
}

static void readJson(JsonReader &in, CMD &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.string("command"_L1, packet.command, Need::Required);
    in.list("arguments"_L1, packet.arguments, Need::Required);
}

static void readJson(JsonReader &in, CMLToClient &packet)
{
    in.list("commands"_L1, packet.commands, Need::Required);
}

static void readJson(JsonReader &, CMLToServer &)
{
}

static void readJson(JsonReader &in, CTToClient &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.string("message"_L1, packet.message, Need::Required);
    in.boolean("is_from_server"_L1, packet.is_from_server, Need::Optional);
}

static void readJson(JsonReader &in, CTToServer &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.string("message"_L1, packet.message, Need::Required);
}

static void readJson(JsonReader &in, CharsCheck &packet)
{
    in.list("taken"_L1, packet.taken, Need::Required);
}

static void readJson(JsonReader &in, DE &packet)
{
    in.integer("id"_L1, packet.id, Need::Required);
}

static void readJson(JsonReader &, DONE &)
{
}

static void readJson(JsonReader &in, EE &packet)
{
    in.integer("id"_L1, packet.id, Need::Required);
    in.string("name"_L1, packet.name, Need::Required);
    in.string("description"_L1, packet.description, Need::Required);
    in.string("image"_L1, packet.image, Need::Required);
}

static void readJson(JsonReader &in, EI &packet)
{
    in.integer("id"_L1, packet.id, Need::Required);
    in.object("details"_L1, packet.details, Need::Required);
}

static void readJson(JsonReader &in, EM &packet)
{
    in.integer("batch_index"_L1, packet.batch_index, Need::Required);
    in.list("entries"_L1, packet.entries, Need::Required);
}

static void readJson(JsonReader &in, FA &packet)
{
    in.list("areas"_L1, packet.areas, Need::Required);
}

static void readJson(JsonReader &in, FL &packet)
{
    in.list("features"_L1, packet.features, Need::Required);
}

static void readJson(JsonReader &in, FM &packet)
{
    in.list("music_list"_L1, packet.music_list, Need::Required);
}

static void readJson(JsonReader &in, GP &packet)
{
    in.string("group_id"_L1, packet.group_id, Need::Required);
    in.list("members"_L1, packet.members, Need::Required);
}

static void readJson(JsonReader &in, HI &packet)
{
    in.string("hdid"_L1, packet.hdid, Need::Required);
}

static void readJson(JsonReader &in, HPToClient &packet)
{
    in.enumeration("bar"_L1, packet.bar, Need::Required);
    in.integer("value"_L1, packet.value, Need::Required);
}

static void readJson(JsonReader &in, HPToServer &packet)
{
    in.enumeration("bar"_L1, packet.bar, Need::Required);
    in.integer("value"_L1, packet.value, Need::Required);
}

static void readJson(JsonReader &in, IDToClient &packet)
{
    in.integer("player_id"_L1, packet.player_id, Need::Required);
    in.string("software"_L1, packet.software, Need::Required);
    in.string("version"_L1, packet.version, Need::Optional);
}

static void readJson(JsonReader &in, IDToServer &packet)
{
    in.string("software"_L1, packet.software, Need::Required);
    in.string("version"_L1, packet.version, Need::Required);
}

static void readJson(JsonReader &in, JD &packet)
{
    in.enumeration("state"_L1, packet.state, Need::Required);
}

static void readJson(JsonReader &in, KB &packet)
{
    in.string("reason"_L1, packet.reason, Need::Required);
}

static void readJson(JsonReader &in, KK &packet)
{
    in.string("reason"_L1, packet.reason, Need::Required);
}

static void readJson(JsonReader &in, LE &packet)
{
    in.list("evidence"_L1, packet.evidence, Need::Required);
}

static void readJson(JsonReader &in, MA &packet)
{
    in.integer("player_id"_L1, packet.player_id, Need::Required);
    in.integer("duration_minutes"_L1, packet.duration_minutes, Need::Required);
    in.string("reason"_L1, packet.reason, Need::Required);
}

static void readJson(JsonReader &in, MCToClient &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
    in.string("showname"_L1, packet.showname, Need::Optional);
    in.boolean("looping"_L1, packet.looping, Need::Optional);
    in.enumeration("channel"_L1, packet.channel, Need::Optional);
    in.object("effects"_L1, packet.effects, Need::Optional);
}

static void readJson(JsonReader &in, MCToServer &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
    in.string("showname"_L1, packet.showname, Need::Optional);
    in.object("effects"_L1, packet.effects, Need::Optional);
}

static void readJson(JsonReader &in, MEXToClient &packet)
{
    in.string("look"_L1, packet.look, Need::Optional);
    in.string("text_effects"_L1, packet.text_effects, Need::Optional);
    in.string("partner_look"_L1, packet.partner_look, Need::Optional);
}

static void readJson(JsonReader &in, MEXToServer &packet)
{
    in.string("look"_L1, packet.look, Need::Optional);
    in.string("text_effects"_L1, packet.text_effects, Need::Optional);
}

static void readJson(JsonReader &in, MSToClient &packet)
{
    in.enumeration("desk_modifier"_L1, packet.desk_modifier, Need::Optional);
    in.string("preanim"_L1, packet.preanim, Need::Optional);
    in.string("character"_L1, packet.character, Need::Required);
    in.string("emote"_L1, packet.emote, Need::Required);
    in.string("message"_L1, packet.message, Need::Required);
    in.string("side"_L1, packet.side, Need::Required);
    in.string("sfx_name"_L1, packet.sfx_name, Need::Optional);
    in.enumeration("emote_modifier"_L1, packet.emote_modifier, Need::Optional);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
    in.integer("sfx_delay"_L1, packet.sfx_delay, Need::Optional);
    in.enumeration("shout_modifier"_L1, packet.shout_modifier, Need::Optional);
    in.string("custom_shout"_L1, packet.custom_shout);
    in.integer("evidence_id"_L1, packet.evidence_id, Need::Optional);
    in.enumeration("flip"_L1, packet.flip, Need::Optional);
    in.boolean("realization"_L1, packet.realization, Need::Optional);
    in.enumeration("text_color"_L1, packet.text_color, Need::Optional);
    in.string("showname"_L1, packet.showname, Need::Optional);
    in.integer("paired_charid"_L1, packet.paired_charid, Need::Optional);
    in.integer("paired_order"_L1, packet.paired_order, Need::Optional);
    in.string("paired_name"_L1, packet.paired_name, Need::Optional);
    in.string("paired_emote"_L1, packet.paired_emote, Need::Optional);
    in.object("offset"_L1, packet.offset, Need::Optional);
    in.object("paired_offset"_L1, packet.paired_offset, Need::Optional);
    in.enumeration("paired_flip"_L1, packet.paired_flip, Need::Optional);
    in.boolean("noninterrupting_preanim"_L1, packet.noninterrupting_preanim, Need::Optional);
    in.boolean("sfx_looping"_L1, packet.sfx_looping, Need::Optional);
    in.boolean("screenshake"_L1, packet.screenshake, Need::Optional);
    in.string("frames_shake"_L1, packet.frames_shake, Need::Optional);
    in.string("frames_realization"_L1, packet.frames_realization, Need::Optional);
    in.string("frames_sfx"_L1, packet.frames_sfx, Need::Optional);
    in.boolean("additive"_L1, packet.additive, Need::Optional);
    in.object("effect"_L1, packet.effect, Need::Optional);
    in.string("blip_name"_L1, packet.blip_name);
    in.boolean("slide"_L1, packet.slide);
}

static void readJson(JsonReader &in, MSToServer &packet)
{
    in.enumeration("desk_modifier"_L1, packet.desk_modifier, Need::Optional);
    in.string("preanim"_L1, packet.preanim, Need::Optional);
    in.string("character"_L1, packet.character, Need::Required);
    in.string("emote"_L1, packet.emote, Need::Required);
    in.string("message"_L1, packet.message, Need::Required);
    in.string("side"_L1, packet.side, Need::Required);
    in.string("sfx_name"_L1, packet.sfx_name, Need::Optional);
    in.enumeration("emote_modifier"_L1, packet.emote_modifier, Need::Optional);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
    in.integer("sfx_delay"_L1, packet.sfx_delay, Need::Optional);
    in.enumeration("shout_modifier"_L1, packet.shout_modifier, Need::Optional);
    in.string("custom_shout"_L1, packet.custom_shout);
    in.integer("evidence_id"_L1, packet.evidence_id, Need::Optional);
    in.enumeration("flip"_L1, packet.flip, Need::Optional);
    in.boolean("realization"_L1, packet.realization, Need::Optional);
    in.enumeration("text_color"_L1, packet.text_color, Need::Optional);
    in.string("showname"_L1, packet.showname, Need::Optional);
    in.integer("paired_charid"_L1, packet.paired_charid, Need::Optional);
    in.integer("paired_order"_L1, packet.paired_order, Need::Optional);
    in.object("offset"_L1, packet.offset, Need::Optional);
    in.boolean("noninterrupting_preanim"_L1, packet.noninterrupting_preanim, Need::Optional);
    in.boolean("sfx_looping"_L1, packet.sfx_looping, Need::Optional);
    in.boolean("screenshake"_L1, packet.screenshake, Need::Optional);
    in.string("frames_shake"_L1, packet.frames_shake, Need::Optional);
    in.string("frames_realization"_L1, packet.frames_realization, Need::Optional);
    in.string("frames_sfx"_L1, packet.frames_sfx, Need::Optional);
    in.boolean("additive"_L1, packet.additive, Need::Optional);
    in.object("effect"_L1, packet.effect, Need::Optional);
    in.string("blip_name"_L1, packet.blip_name);
    in.boolean("slide"_L1, packet.slide);
}

static void readJson(JsonReader &in, MU &packet)
{
    in.integer("char_id"_L1, packet.char_id, Need::Required);
}

static void readJson(JsonReader &in, PE &packet)
{
    in.string("name"_L1, packet.name, Need::Required);
    in.string("description"_L1, packet.description, Need::Required);
    in.string("image"_L1, packet.image, Need::Required);
}

static void readJson(JsonReader &in, PGI &packet)
{
    in.integer("uid"_L1, packet.uid, Need::Optional);
    in.string("name"_L1, packet.name, Need::Optional);
    in.string("layout"_L1, packet.layout, Need::Optional);
    in.integer("members"_L1, packet.members, Need::Optional);
    in.integer("seconds"_L1, packet.seconds, Need::Optional);
    in.string("group"_L1, packet.group, Need::Optional);
}

static void readJson(JsonReader &in, PGP &packet)
{
    in.object("offset"_L1, packet.offset, Need::Optional);
    in.enumeration("flip"_L1, packet.flip, Need::Optional);
}

static void readJson(JsonReader &in, PGS &packet)
{
    in.string("layout"_L1, packet.layout, Need::Optional);
    in.integer("focus"_L1, packet.focus, Need::Optional);
    in.integer("speaker"_L1, packet.speaker, Need::Optional);
    in.list("members"_L1, packet.members, Need::Required);
}

static void readJson(JsonReader &in, PGToClient &packet)
{
    in.string("layout"_L1, packet.layout, Need::Optional);
    in.integer("admin"_L1, packet.admin, Need::Optional);
    in.integer("focus"_L1, packet.focus, Need::Optional);
    in.string("name"_L1, packet.name, Need::Optional);
    in.list("members"_L1, packet.members, Need::Required);
}

static void readJson(JsonReader &, PGToServer &)
{
}

static void readJson(JsonReader &in, PN &packet)
{
    in.integer("player_count"_L1, packet.player_count, Need::Required);
    in.integer("max_players"_L1, packet.max_players, Need::Required);
    in.string("server_description"_L1, packet.server_description, Need::Optional);
}

static void readJson(JsonReader &in, PR &packet)
{
    in.integer("id"_L1, packet.id, Need::Required);
    in.enumeration("type"_L1, packet.type, Need::Required);
}

static void readJson(JsonReader &in, PU &packet)
{
    in.integer("id"_L1, packet.id, Need::Required);
    in.enumeration("type"_L1, packet.type, Need::Required);
    in.string("data"_L1, packet.data, Need::Required);
}

static void readJson(JsonReader &in, PV &packet)
{
    in.integer("player_id"_L1, packet.player_id, Need::Required);
    in.ignore("_cid"_L1);
    in.integer("char_id"_L1, packet.char_id, Need::Required);
}

static void readJson(JsonReader &, RC &)
{
}

static void readJson(JsonReader &, RD &)
{
}

static void readJson(JsonReader &, RM &)
{
}

static void readJson(JsonReader &in, RMC &packet)
{
    in.string("to_time"_L1, packet.to_time, Need::Required);
}

static void readJson(JsonReader &, RP &)
{
}

static void readJson(JsonReader &in, RTToClient &packet)
{
    in.enumeration("animation"_L1, packet.animation, Need::Required);
    in.string("name"_L1, packet.name, Need::Optional);
}

static void readJson(JsonReader &in, RTToServer &packet)
{
    in.enumeration("animation"_L1, packet.animation, Need::Required);
    in.string("name"_L1, packet.name, Need::Optional);
}

static void readJson(JsonReader &in, SC &packet)
{
    in.list("char_data"_L1, packet.char_data, Need::Required);
}

static void readJson(JsonReader &in, SD &packet)
{
    in.list("positions"_L1, packet.positions, Need::Required);
}

static void readJson(JsonReader &in, SETCASE &packet)
{
    in.string("cases"_L1, packet.cases, Need::Optional);
    in.boolean("will_cm"_L1, packet.will_cm, Need::Optional);
    in.boolean("will_def"_L1, packet.will_def, Need::Optional);
    in.boolean("will_pro"_L1, packet.will_pro, Need::Optional);
    in.boolean("will_judge"_L1, packet.will_judge, Need::Optional);
    in.boolean("will_jury"_L1, packet.will_jury, Need::Optional);
    in.boolean("will_steno"_L1, packet.will_steno, Need::Optional);
}

static void readJson(JsonReader &in, SI &packet)
{
    in.integer("char_count"_L1, packet.char_count, Need::Required);
    in.integer("evi_count"_L1, packet.evi_count, Need::Required);
    in.integer("mus_count"_L1, packet.mus_count, Need::Required);
}

static void readJson(JsonReader &in, SM &packet)
{
    in.list("music_list"_L1, packet.music_list, Need::Required);
}

static void readJson(JsonReader &in, SP &packet)
{
    in.string("side"_L1, packet.side, Need::Required);
}

static void readJson(JsonReader &in, ST &packet)
{
    in.string("subtheme"_L1, packet.subtheme, Need::Required);
    in.boolean("reload"_L1, packet.reload, Need::Optional);
}

static void readJson(JsonReader &in, STLToClient &packet)
{
    in.string("page"_L1, packet.page, Need::Required);
    in.list("settings"_L1, packet.settings, Need::Required);
}

static void readJson(JsonReader &in, STLToServer &packet)
{
    in.string("page"_L1, packet.page, Need::Optional);
}

static void readJson(JsonReader &in, TI &packet)
{
    in.integer("timer_id"_L1, packet.timer_id, Need::Required);
    in.enumeration("command"_L1, packet.command, Need::Required);
    in.integer("time"_L1, packet.time, Need::Optional);
}

static void readJson(JsonReader &in, UM &packet)
{
    in.integer("char_id"_L1, packet.char_id, Need::Required);
}

static void readJson(JsonReader &in, ZZToClient &packet)
{
    in.string("reason"_L1, packet.reason, Need::Required);
}

static void readJson(JsonReader &in, ZZToServer &packet)
{
    in.string("reason"_L1, packet.reason, Need::Required);
    in.integer("reported_player_id"_L1, packet.reported_player_id, Need::Optional);
}

static void readJson(JsonReader &, askchaa &)
{
}

static void readJson(JsonReader &, checkconnection &)
{
}

static void readJson(JsonReader &in, decryptor &packet)
{
    in.string("value"_L1, packet.value, Need::Required);
}

static constexpr JsonEntry<PacketToClient> clientPackets[] = {
    {"AP"_L1, &readJsonAs<APToClient, PacketToClient>},
    {"ARUP"_L1, &readJsonAs<ARUP, PacketToClient>},
    {"ASS"_L1, &readJsonAs<ASS, PacketToClient>},
    {"AUTH"_L1, &readJsonAs<AUTH, PacketToClient>},
    {"BB"_L1, &readJsonAs<BB, PacketToClient>},
    {"BD"_L1, &readJsonAs<BD, PacketToClient>},
    {"BN"_L1, &readJsonAs<BN, PacketToClient>},
    {"CASEA"_L1, &readJsonAs<CASEAToClient, PacketToClient>},
    {"CHECK"_L1, &readJsonAs<CHECK, PacketToClient>},
    {"CI"_L1, &readJsonAs<CI, PacketToClient>},
    {"CML"_L1, &readJsonAs<CMLToClient, PacketToClient>},
    {"CT"_L1, &readJsonAs<CTToClient, PacketToClient>},
    {"CharsCheck"_L1, &readJsonAs<CharsCheck, PacketToClient>},
    {"DONE"_L1, &readJsonAs<DONE, PacketToClient>},
    {"EI"_L1, &readJsonAs<EI, PacketToClient>},
    {"EM"_L1, &readJsonAs<EM, PacketToClient>},
    {"FA"_L1, &readJsonAs<FA, PacketToClient>},
    {"FL"_L1, &readJsonAs<FL, PacketToClient>},
    {"FM"_L1, &readJsonAs<FM, PacketToClient>},
    {"GP"_L1, &readJsonAs<GP, PacketToClient>},
    {"HP"_L1, &readJsonAs<HPToClient, PacketToClient>},
    {"ID"_L1, &readJsonAs<IDToClient, PacketToClient>},
    {"JD"_L1, &readJsonAs<JD, PacketToClient>},
    {"KB"_L1, &readJsonAs<KB, PacketToClient>},
    {"KK"_L1, &readJsonAs<KK, PacketToClient>},
    {"LE"_L1, &readJsonAs<LE, PacketToClient>},
    {"MC"_L1, &readJsonAs<MCToClient, PacketToClient>},
    {"MEX"_L1, &readJsonAs<MEXToClient, PacketToClient>},
    {"MS"_L1, &readJsonAs<MSToClient, PacketToClient>},
    {"MU"_L1, &readJsonAs<MU, PacketToClient>},
    {"PG"_L1, &readJsonAs<PGToClient, PacketToClient>},
    {"PGI"_L1, &readJsonAs<PGI, PacketToClient>},
    {"PGS"_L1, &readJsonAs<PGS, PacketToClient>},
    {"PN"_L1, &readJsonAs<PN, PacketToClient>},
    {"PR"_L1, &readJsonAs<PR, PacketToClient>},
    {"PU"_L1, &readJsonAs<PU, PacketToClient>},
    {"PV"_L1, &readJsonAs<PV, PacketToClient>},
    {"RMC"_L1, &readJsonAs<RMC, PacketToClient>},
    {"RT"_L1, &readJsonAs<RTToClient, PacketToClient>},
    {"SC"_L1, &readJsonAs<SC, PacketToClient>},
    {"SD"_L1, &readJsonAs<SD, PacketToClient>},
    {"SI"_L1, &readJsonAs<SI, PacketToClient>},
    {"SM"_L1, &readJsonAs<SM, PacketToClient>},
    {"SP"_L1, &readJsonAs<SP, PacketToClient>},
    {"ST"_L1, &readJsonAs<ST, PacketToClient>},
    {"STL"_L1, &readJsonAs<STLToClient, PacketToClient>},
    {"TI"_L1, &readJsonAs<TI, PacketToClient>},
    {"UM"_L1, &readJsonAs<UM, PacketToClient>},
    {"ZZ"_L1, &readJsonAs<ZZToClient, PacketToClient>},
    {"checkconnection"_L1, &readJsonAs<checkconnection, PacketToClient>},
    {"decryptor"_L1, &readJsonAs<decryptor, PacketToClient>},
};

std::optional<std::expected<PacketToClient, QString>> readJsonToClient(QStringView header, const QJsonObject &object)
{
    return dispatch(clientPackets, header, object);
}

static constexpr JsonEntry<PacketToServer> serverPackets[] = {
    {"AP"_L1, &readJsonAs<APToServer, PacketToServer>},
    {"CASEA"_L1, &readJsonAs<CASEAToServer, PacketToServer>},
    {"CC"_L1, &readJsonAs<CC, PacketToServer>},
    {"CH"_L1, &readJsonAs<CH, PacketToServer>},
    {"CMD"_L1, &readJsonAs<CMD, PacketToServer>},
    {"CML"_L1, &readJsonAs<CMLToServer, PacketToServer>},
    {"CT"_L1, &readJsonAs<CTToServer, PacketToServer>},
    {"DE"_L1, &readJsonAs<DE, PacketToServer>},
    {"EE"_L1, &readJsonAs<EE, PacketToServer>},
    {"HI"_L1, &readJsonAs<HI, PacketToServer>},
    {"HP"_L1, &readJsonAs<HPToServer, PacketToServer>},
    {"ID"_L1, &readJsonAs<IDToServer, PacketToServer>},
    {"MA"_L1, &readJsonAs<MA, PacketToServer>},
    {"MC"_L1, &readJsonAs<MCToServer, PacketToServer>},
    {"MEX"_L1, &readJsonAs<MEXToServer, PacketToServer>},
    {"MS"_L1, &readJsonAs<MSToServer, PacketToServer>},
    {"PE"_L1, &readJsonAs<PE, PacketToServer>},
    {"PG"_L1, &readJsonAs<PGToServer, PacketToServer>},
    {"PGP"_L1, &readJsonAs<PGP, PacketToServer>},
    {"RC"_L1, &readJsonAs<RC, PacketToServer>},
    {"RD"_L1, &readJsonAs<RD, PacketToServer>},
    {"RM"_L1, &readJsonAs<RM, PacketToServer>},
    {"RP"_L1, &readJsonAs<RP, PacketToServer>},
    {"RT"_L1, &readJsonAs<RTToServer, PacketToServer>},
    {"SETCASE"_L1, &readJsonAs<SETCASE, PacketToServer>},
    {"STL"_L1, &readJsonAs<STLToServer, PacketToServer>},
    {"ZZ"_L1, &readJsonAs<ZZToServer, PacketToServer>},
    {"askchaa"_L1, &readJsonAs<askchaa, PacketToServer>},
};

std::optional<std::expected<PacketToServer, QString>> readJsonToServer(QStringView header, const QJsonObject &object)
{
    return dispatch(serverPackets, header, object);
}

} // namespace ao2::detail
