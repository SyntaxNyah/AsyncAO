// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#include "../dispatch.h"
#include "constraints.h"
#include "tables.h"
#include "../codecs.h"

using namespace Qt::StringLiterals;

namespace ao2::detail {

static void readText(TextReader &in, Effect &value)
{
    in.string(value.name);
    in.string(value.folder);
    in.string(value.sound);
}

static void readText(TextReader &in, Offset &value)
{
    in.integer(value.x, "x"_L1);
    in.integer(value.y, "y"_L1);
}

static void readText(TextReader &in, CIEntriesItem &value)
{
    in.integer(value.index, "index"_L1);
    in.string(value.data);
}

static void readText(TextReader &in, EIDetails &value)
{
    in.string(value.name);
    in.string(value.description);
    in.string(value.type);
    in.string(value.image);
}

static void readText(TextReader &in, EMEntriesItem &value)
{
    in.integer(value.index, "index"_L1);
    in.string(value.name);
}

static void readText(TextReader &in, FMMusicListItem &value)
{
    in.string(value.name);
}

static void readText(TextReader &in, LEEvidenceItem &value)
{
    in.string(value.name);
    in.string(value.description);
    in.string(value.image);
}

static void readText(TextReader &in, SCCharDataItem &value)
{
    in.string(value.name);
    in.string(value.desc);
    in.string(value.evidence);
}

static void readText(TextReader &in, SMMusicListItem &value)
{
    in.string(value.name);
}

static void readText(TextReader &in, APToClient &packet)
{
    in.integer(packet.player_id, "player_id"_L1);
    in.string(packet.refusal);
}

static void readText(TextReader &, APToServer &)
{
}

static void readText(TextReader &in, ASS &packet)
{
    in.string(packet.asset_url);
}

static void readText(TextReader &in, AUTH &packet)
{
    in.wireEnum(packet.auth_state, "auth_state"_L1);
}

static void readText(TextReader &in, BB &packet)
{
    in.string(packet.message);
}

static void readText(TextReader &in, BD &packet)
{
    in.string(packet.reason);
}

static void readText(TextReader &in, BN &packet)
{
    in.string(packet.background);
    in.string(packet.position);
}

static void readText(TextReader &in, CASEAToClient &packet)
{
    in.string(packet.message);
    in.boolean(packet.need_def, "need_def"_L1);
    in.boolean(packet.need_pro, "need_pro"_L1);
    in.boolean(packet.need_judge, "need_judge"_L1);
    in.boolean(packet.need_jury, "need_jury"_L1);
    in.boolean(packet.need_steno, "need_steno"_L1);
    in.skip();
}

static void readText(TextReader &in, CASEAToServer &packet)
{
    in.string(packet.title);
    in.boolean(packet.need_def, "need_def"_L1);
    in.boolean(packet.need_pro, "need_pro"_L1);
    in.boolean(packet.need_judge, "need_judge"_L1);
    in.boolean(packet.need_jury, "need_jury"_L1);
    in.boolean(packet.need_steno, "need_steno"_L1);
}

static void readText(TextReader &in, CC &packet)
{
    in.integer(packet.player_id, "player_id"_L1);
    in.integer(packet.char_id, "char_id"_L1);
    in.string(packet.char_password);
}

static void readText(TextReader &in, CH &packet)
{
    in.integer(packet.char_id, "char_id"_L1);
}

static void readText(TextReader &, CHECK &)
{
}

static void readText(TextReader &in, CI &packet)
{
    in.integer(packet.batch_index, "batch_index"_L1);
    in.restObjects(packet.entries, cIEntriesItemWire, "entries"_L1);
}

static void readText(TextReader &in, CMD &packet)
{
    in.string(packet.name);
    in.string(packet.command);
    in.rest(packet.arguments);
}

static void readText(TextReader &in, CMLToClient &packet)
{
    in.rest(packet.commands);
}

static void readText(TextReader &, CMLToServer &)
{
}

static void readText(TextReader &in, CTToClient &packet)
{
    in.string(packet.name);
    in.string(packet.message);
    in.boolean(packet.is_from_server, "is_from_server"_L1);
}

static void readText(TextReader &in, CTToServer &packet)
{
    in.string(packet.name);
    in.string(packet.message);
}

static void readText(TextReader &in, CharsCheck &packet)
{
    in.restEnums(packet.taken, "taken"_L1);
}

static void readText(TextReader &in, DE &packet)
{
    in.integer(packet.id, "id"_L1);
}

static void readText(TextReader &, DONE &)
{
}

static void readText(TextReader &in, EE &packet)
{
    in.integer(packet.id, "id"_L1);
    in.string(packet.name);
    in.string(packet.description);
    in.string(packet.image);
}

static void readText(TextReader &in, EI &packet)
{
    in.integer(packet.id, "id"_L1);
    in.object(packet.details, eIDetailsWire, "details"_L1);
}

static void readText(TextReader &in, EM &packet)
{
    in.integer(packet.batch_index, "batch_index"_L1);
    in.restObjects(packet.entries, eMEntriesItemWire, "entries"_L1);
}

static void readText(TextReader &in, FA &packet)
{
    in.rest(packet.areas);
}

static void readText(TextReader &in, FL &packet)
{
    in.rest(packet.features);
}

static void readText(TextReader &in, FM &packet)
{
    in.restObjects(packet.music_list, fMMusicListItemWire, "music_list"_L1);
}

static void readText(TextReader &in, HI &packet)
{
    in.string(packet.hdid);
}

static void readText(TextReader &in, HPToClient &packet)
{
    in.wireEnum(packet.bar, "bar"_L1);
    in.integer(packet.value, "value"_L1);
}

static void readText(TextReader &in, HPToServer &packet)
{
    in.wireEnum(packet.bar, "bar"_L1);
    in.integer(packet.value, "value"_L1);
}

static void readText(TextReader &in, IDToClient &packet)
{
    in.integer(packet.player_id, "player_id"_L1);
    in.string(packet.software);
    in.string(packet.version);
}

static void readText(TextReader &in, IDToServer &packet)
{
    in.string(packet.software);
    in.string(packet.version);
}

static void readText(TextReader &in, JD &packet)
{
    in.wireEnum(packet.state, "state"_L1);
}

static void readText(TextReader &in, KB &packet)
{
    in.string(packet.reason);
}

static void readText(TextReader &in, KK &packet)
{
    in.string(packet.reason);
}

static void readText(TextReader &in, LE &packet)
{
    in.restObjects(packet.evidence, lEEvidenceItemWire, "evidence"_L1);
}

static void readText(TextReader &in, MA &packet)
{
    in.integer(packet.player_id, "player_id"_L1);
    in.integer(packet.duration_minutes, "duration_minutes"_L1);
    in.string(packet.reason);
}

static void readText(TextReader &in, MCToClient &packet)
{
    in.string(packet.name);
    in.integer(packet.char_id, "char_id"_L1);
    in.string(packet.showname);
    in.boolean(packet.looping, "looping"_L1);
    in.wireEnum(packet.channel, "channel"_L1);
    in.flags(packet.effects, musicEffectsBits, "effects"_L1);
}

static void readText(TextReader &in, MCToServer &packet)
{
    in.string(packet.name);
    in.integer(packet.char_id, "char_id"_L1);
    in.string(packet.showname);
    in.flags(packet.effects, musicEffectsBits, "effects"_L1);
}

static void readText(TextReader &in, MEXToClient &packet)
{
    in.string(packet.look);
    in.string(packet.text_effects);
    in.string(packet.partner_look);
}

static void readText(TextReader &in, MEXToServer &packet)
{
    in.string(packet.look);
    in.string(packet.text_effects);
}

static void readText(TextReader &in, MSToClient &packet)
{
    in.wireEnum(packet.desk_modifier, "desk_modifier"_L1, DeskModifier::shown);
    in.string(packet.preanim);
    in.string(packet.character);
    in.string(packet.emote);
    in.string(packet.message);
    in.string(packet.side);
    in.string(packet.sfx_name);
    in.wireEnum(packet.emote_modifier, "emote_modifier"_L1, EmoteModifier::no_preanim);
    in.integer(packet.char_id, "char_id"_L1);
    in.integerOr(packet.sfx_delay, 0);
    in.enumWithText(packet.shout_modifier, packet.custom_shout, u'&', "shout_modifier"_L1, ShoutModifier::none);
    in.integerOr(packet.evidence_id, 0);
    in.wireEnum(packet.flip, "flip"_L1, Flip::none);
    in.booleanOrFalse(packet.realization);
    in.wireEnum(packet.text_color, "text_color"_L1, TextColor::white);
    in.string(packet.showname);
    in.numberWithSuffixOr(packet.paired_charid, packet.paired_order, 0, -1, 0);
    in.string(packet.paired_name);
    in.string(packet.paired_emote);
    in.object(packet.offset, offsetWire, "offset"_L1, true);
    in.object(packet.paired_offset, offsetWire, "paired_offset"_L1, true);
    in.wireEnum(packet.paired_flip, "paired_flip"_L1, Flip::none);
    in.booleanOrFalse(packet.noninterrupting_preanim);
    in.booleanOrFalse(packet.sfx_looping);
    in.booleanOrFalse(packet.screenshake);
    in.string(packet.frames_shake);
    in.string(packet.frames_realization);
    in.string(packet.frames_sfx);
    in.booleanOrFalse(packet.additive);
    in.object(packet.effect, effectWire, "effect"_L1);
    in.string(packet.blip_name);
    in.booleanOrFalse(packet.slide);
}

static void readText(TextReader &in, MSToServer &packet)
{
    in.wireEnum(packet.desk_modifier, "desk_modifier"_L1);
    in.string(packet.preanim);
    in.string(packet.character);
    in.string(packet.emote);
    in.string(packet.message);
    in.string(packet.side);
    in.string(packet.sfx_name);
    in.wireEnum(packet.emote_modifier, "emote_modifier"_L1);
    in.integer(packet.char_id, "char_id"_L1);
    in.integerOrDefault(packet.sfx_delay, "sfx_delay"_L1);
    in.enumWithText(packet.shout_modifier, packet.custom_shout, u'&', "shout_modifier"_L1);
    in.integerOrDefault(packet.evidence_id, "evidence_id"_L1);
    in.wireEnum(packet.flip, "flip"_L1);
    in.boolean(packet.realization, "realization"_L1);
    in.wireEnum(packet.text_color, "text_color"_L1);
    in.string(packet.showname);
    in.numberWithSuffix(packet.paired_charid, packet.paired_order, 0, "paired_charid"_L1, "paired_order"_L1);
    in.object(packet.offset, offsetWire, "offset"_L1);
    in.boolean(packet.noninterrupting_preanim, "noninterrupting_preanim"_L1);
    in.boolean(packet.sfx_looping, "sfx_looping"_L1);
    in.boolean(packet.screenshake, "screenshake"_L1);
    in.string(packet.frames_shake);
    in.string(packet.frames_realization);
    in.string(packet.frames_sfx);
    in.boolean(packet.additive, "additive"_L1);
    in.object(packet.effect, effectWire, "effect"_L1);
    in.string(packet.blip_name);
    in.boolean(packet.slide, "slide"_L1);
}

static void readText(TextReader &in, MU &packet)
{
    in.integer(packet.char_id, "char_id"_L1);
}

static void readText(TextReader &in, PE &packet)
{
    in.string(packet.name);
    in.string(packet.description);
    in.string(packet.image);
}

static void readText(TextReader &in, PGI &packet)
{
    in.integerOrDefault(packet.uid, "uid"_L1);
    in.string(packet.name);
    in.string(packet.layout);
    in.integerOrDefault(packet.members, "members"_L1);
    in.integerOrDefault(packet.seconds, "seconds"_L1);
    in.string(packet.group);
}

static void readText(TextReader &in, PGP &packet)
{
    in.object(packet.offset, offsetWire, "offset"_L1);
    in.wireEnum(packet.flip, "flip"_L1);
}

static void readText(TextReader &in, PGS &packet)
{
    in.string(packet.layout);
    in.integerOrDefault(packet.focus, "focus"_L1);
    in.integerOrDefault(packet.speaker, "speaker"_L1);
    in.rest(packet.members);
}

static void readText(TextReader &in, PGToClient &packet)
{
    in.string(packet.layout);
    in.integerOrDefault(packet.admin, "admin"_L1);
    in.integerOrDefault(packet.focus, "focus"_L1);
    in.string(packet.name);
    in.rest(packet.members);
}

static void readText(TextReader &, PGToServer &)
{
}

static void readText(TextReader &in, PN &packet)
{
    in.integer(packet.player_count, "player_count"_L1);
    in.integer(packet.max_players, "max_players"_L1);
    in.string(packet.server_description);
}

static void readText(TextReader &in, PR &packet)
{
    in.integer(packet.id, "id"_L1);
    in.wireEnum(packet.type, "type"_L1);
}

static void readText(TextReader &in, PU &packet)
{
    in.integer(packet.id, "id"_L1);
    in.wireEnum(packet.type, "type"_L1);
    in.string(packet.data);
}

static void readText(TextReader &in, PV &packet)
{
    in.integerOrDefault(packet.player_id, "player_id"_L1);
    in.skip();
    in.integer(packet.char_id, "char_id"_L1);
}

static void readText(TextReader &, RC &)
{
}

static void readText(TextReader &, RD &)
{
}

static void readText(TextReader &, RM &)
{
}

static void readText(TextReader &in, RMC &packet)
{
    in.string(packet.to_time);
}

static void readText(TextReader &, RP &)
{
}

static void readText(TextReader &in, SC &packet)
{
    in.restObjects(packet.char_data, sCCharDataItemWire, "char_data"_L1);
}

static void readText(TextReader &in, SD &packet)
{
    in.joined(packet.positions, u'*');
}

static void readText(TextReader &in, SETCASE &packet)
{
    in.string(packet.cases);
    in.boolean(packet.will_cm, "will_cm"_L1);
    in.boolean(packet.will_def, "will_def"_L1);
    in.boolean(packet.will_pro, "will_pro"_L1);
    in.boolean(packet.will_judge, "will_judge"_L1);
    in.boolean(packet.will_jury, "will_jury"_L1);
    in.boolean(packet.will_steno, "will_steno"_L1);
}

static void readText(TextReader &in, SI &packet)
{
    in.integer(packet.char_count, "char_count"_L1);
    in.integerOrDefault(packet.evi_count, "evi_count"_L1);
    in.integerOrDefault(packet.mus_count, "mus_count"_L1);
}

static void readText(TextReader &in, SM &packet)
{
    in.restObjects(packet.music_list, sMMusicListItemWire, "music_list"_L1);
}

static void readText(TextReader &in, SP &packet)
{
    in.string(packet.side);
}

static void readText(TextReader &in, ST &packet)
{
    in.string(packet.subtheme);
    in.boolean(packet.reload, "reload"_L1);
}

static void readText(TextReader &in, STLToClient &packet)
{
    in.string(packet.page);
    in.rest(packet.settings);
}

static void readText(TextReader &in, STLToServer &packet)
{
    in.string(packet.page);
}

static void readText(TextReader &in, TI &packet)
{
    in.integer(packet.timer_id, "timer_id"_L1);
    in.wireEnum(packet.command, "command"_L1);
    in.integerOrDefault(packet.time, "time"_L1);
}

static void readText(TextReader &in, UM &packet)
{
    in.integer(packet.char_id, "char_id"_L1);
}

static void readText(TextReader &in, ZZToClient &packet)
{
    in.string(packet.reason);
}

static void readText(TextReader &in, ZZToServer &packet)
{
    in.string(packet.reason);
    in.integerOrDefault(packet.reported_player_id, "reported_player_id"_L1);
}

static void readText(TextReader &, askchaa &)
{
}

static void readText(TextReader &, checkconnection &)
{
}

static void readText(TextReader &in, decryptor &packet)
{
    in.string(packet.value);
}

static constexpr TextEntry<PacketToClient> clientPackets[] = {
    {"AP"_L1, &readTextAs<APToClient, PacketToClient>},
    {"ARUP"_L1, &readTextAs<ARUP, PacketToClient>},
    {"ASS"_L1, &readTextAs<ASS, PacketToClient>},
    {"AUTH"_L1, &readTextAs<AUTH, PacketToClient>},
    {"BB"_L1, &readTextAs<BB, PacketToClient>},
    {"BD"_L1, &readTextAs<BD, PacketToClient>},
    {"BN"_L1, &readTextAs<BN, PacketToClient>},
    {"CASEA"_L1, &readTextAs<CASEAToClient, PacketToClient>},
    {"CHECK"_L1, &readTextAs<CHECK, PacketToClient>},
    {"CI"_L1, &readTextAs<CI, PacketToClient>},
    {"CML"_L1, &readTextAs<CMLToClient, PacketToClient>},
    {"CT"_L1, &readTextAs<CTToClient, PacketToClient>},
    {"CharsCheck"_L1, &readTextAs<CharsCheck, PacketToClient>},
    {"DONE"_L1, &readTextAs<DONE, PacketToClient>},
    {"EI"_L1, &readTextAs<EI, PacketToClient>},
    {"EM"_L1, &readTextAs<EM, PacketToClient>},
    {"FA"_L1, &readTextAs<FA, PacketToClient>},
    {"FL"_L1, &readTextAs<FL, PacketToClient>},
    {"FM"_L1, &readTextAs<FM, PacketToClient>},
    {"HP"_L1, &readTextAs<HPToClient, PacketToClient>},
    {"ID"_L1, &readTextAs<IDToClient, PacketToClient>},
    {"JD"_L1, &readTextAs<JD, PacketToClient>},
    {"KB"_L1, &readTextAs<KB, PacketToClient>},
    {"KK"_L1, &readTextAs<KK, PacketToClient>},
    {"LE"_L1, &readTextAs<LE, PacketToClient>},
    {"MC"_L1, &readTextAs<MCToClient, PacketToClient>},
    {"MEX"_L1, &readTextAs<MEXToClient, PacketToClient>},
    {"MS"_L1, &readTextAs<MSToClient, PacketToClient>},
    {"MU"_L1, &readTextAs<MU, PacketToClient>},
    {"PG"_L1, &readTextAs<PGToClient, PacketToClient>},
    {"PGI"_L1, &readTextAs<PGI, PacketToClient>},
    {"PGS"_L1, &readTextAs<PGS, PacketToClient>},
    {"PN"_L1, &readTextAs<PN, PacketToClient>},
    {"PR"_L1, &readTextAs<PR, PacketToClient>},
    {"PU"_L1, &readTextAs<PU, PacketToClient>},
    {"PV"_L1, &readTextAs<PV, PacketToClient>},
    {"RMC"_L1, &readTextAs<RMC, PacketToClient>},
    {"RT"_L1, &readTextAs<RTToClient, PacketToClient>},
    {"SC"_L1, &readTextAs<SC, PacketToClient>},
    {"SD"_L1, &readTextAs<SD, PacketToClient>},
    {"SI"_L1, &readTextAs<SI, PacketToClient>},
    {"SM"_L1, &readTextAs<SM, PacketToClient>},
    {"SP"_L1, &readTextAs<SP, PacketToClient>},
    {"ST"_L1, &readTextAs<ST, PacketToClient>},
    {"STL"_L1, &readTextAs<STLToClient, PacketToClient>},
    {"TI"_L1, &readTextAs<TI, PacketToClient>},
    {"UM"_L1, &readTextAs<UM, PacketToClient>},
    {"ZZ"_L1, &readTextAs<ZZToClient, PacketToClient>},
    {"checkconnection"_L1, &readTextAs<checkconnection, PacketToClient>},
    {"decryptor"_L1, &readTextAs<decryptor, PacketToClient>},
};

std::optional<std::expected<PacketToClient, QString>> readTextToClient(QStringView header, TextReader &in)
{
    return dispatch(clientPackets, header, in);
}

static constexpr TextEntry<PacketToServer> serverPackets[] = {
    {"AP"_L1, &readTextAs<APToServer, PacketToServer>},
    {"CASEA"_L1, &readTextAs<CASEAToServer, PacketToServer>},
    {"CC"_L1, &readTextAs<CC, PacketToServer>},
    {"CH"_L1, &readTextAs<CH, PacketToServer>},
    {"CMD"_L1, &readTextAs<CMD, PacketToServer>},
    {"CML"_L1, &readTextAs<CMLToServer, PacketToServer>},
    {"CT"_L1, &readTextAs<CTToServer, PacketToServer>},
    {"DE"_L1, &readTextAs<DE, PacketToServer>},
    {"EE"_L1, &readTextAs<EE, PacketToServer>},
    {"HI"_L1, &readTextAs<HI, PacketToServer>},
    {"HP"_L1, &readTextAs<HPToServer, PacketToServer>},
    {"ID"_L1, &readTextAs<IDToServer, PacketToServer>},
    {"MA"_L1, &readTextAs<MA, PacketToServer>},
    {"MC"_L1, &readTextAs<MCToServer, PacketToServer>},
    {"MEX"_L1, &readTextAs<MEXToServer, PacketToServer>},
    {"MS"_L1, &readTextAs<MSToServer, PacketToServer>},
    {"PE"_L1, &readTextAs<PE, PacketToServer>},
    {"PG"_L1, &readTextAs<PGToServer, PacketToServer>},
    {"PGP"_L1, &readTextAs<PGP, PacketToServer>},
    {"RC"_L1, &readTextAs<RC, PacketToServer>},
    {"RD"_L1, &readTextAs<RD, PacketToServer>},
    {"RM"_L1, &readTextAs<RM, PacketToServer>},
    {"RP"_L1, &readTextAs<RP, PacketToServer>},
    {"RT"_L1, &readTextAs<RTToServer, PacketToServer>},
    {"SETCASE"_L1, &readTextAs<SETCASE, PacketToServer>},
    {"STL"_L1, &readTextAs<STLToServer, PacketToServer>},
    {"ZZ"_L1, &readTextAs<ZZToServer, PacketToServer>},
    {"askchaa"_L1, &readTextAs<askchaa, PacketToServer>},
};

std::optional<std::expected<PacketToServer, QString>> readTextToServer(QStringView header, TextReader &in)
{
    return dispatch(serverPackets, header, in);
}

} // namespace ao2::detail
