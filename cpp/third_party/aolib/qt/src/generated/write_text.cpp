// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#include "../dispatch.h"
#include "constraints.h"
#include "tables.h"
#include "../codecs.h"

using namespace Qt::StringLiterals;

namespace ao2::detail {

static void writeText(TextWriter &out, const Effect &value)
{
    out.string(value.name);
    out.string(value.folder);
    out.string(value.sound);
}

static void writeText(TextWriter &out, const Offset &value)
{
    out.integer(value.x);
    out.integer(value.y);
}

static void writeText(TextWriter &out, const CIEntriesItem &value)
{
    out.integer(value.index);
    out.string(value.data);
}

static void writeText(TextWriter &out, const EIDetails &value)
{
    out.string(value.name);
    out.string(value.description);
    out.string(value.type);
    out.string(value.image);
}

static void writeText(TextWriter &out, const EMEntriesItem &value)
{
    out.integer(value.index);
    out.string(value.name);
}

static void writeText(TextWriter &out, const FMMusicListItem &value)
{
    out.string(value.name);
}

static void writeText(TextWriter &out, const LEEvidenceItem &value)
{
    out.string(value.name);
    out.string(value.description);
    out.string(value.image);
}

static void writeText(TextWriter &out, const SCCharDataItem &value)
{
    out.string(value.name);
    out.string(value.desc);
    out.string(value.evidence);
}

static void writeText(TextWriter &out, const SMMusicListItem &value)
{
    out.string(value.name);
}

static void writeText(TextWriter &out, const APToClient &packet)
{
    out.integer(packet.player_id);
    out.string(packet.refusal);
}

static void writeText(TextWriter &, const APToServer &)
{
}

static void writeText(TextWriter &out, const ASS &packet)
{
    out.string(packet.asset_url);
}

static void writeText(TextWriter &out, const AUTH &packet)
{
    out.wireEnum(packet.auth_state);
}

static void writeText(TextWriter &out, const BB &packet)
{
    out.string(packet.message);
}

static void writeText(TextWriter &out, const BD &packet)
{
    out.string(packet.reason);
}

static void writeText(TextWriter &out, const BN &packet)
{
    out.string(packet.background);
    out.string(packet.position);
}

static void writeText(TextWriter &out, const CASEAToClient &packet)
{
    out.string(packet.message);
    out.boolean(packet.need_def);
    out.boolean(packet.need_pro);
    out.boolean(packet.need_judge);
    out.boolean(packet.need_jury);
    out.boolean(packet.need_steno);
    out.constant("1"_L1);
}

static void writeText(TextWriter &out, const CASEAToServer &packet)
{
    out.string(packet.title);
    out.boolean(packet.need_def);
    out.boolean(packet.need_pro);
    out.boolean(packet.need_judge);
    out.boolean(packet.need_jury);
    out.boolean(packet.need_steno);
}

static void writeText(TextWriter &out, const CC &packet)
{
    out.integer(packet.player_id);
    out.integer(packet.char_id);
    out.string(packet.char_password);
}

static void writeText(TextWriter &out, const CH &packet)
{
    out.integer(packet.char_id);
}

static void writeText(TextWriter &, const CHECK &)
{
}

static void writeText(TextWriter &out, const CI &packet)
{
    out.integer(packet.batch_index);
    out.restObjects(packet.entries, cIEntriesItemWire, "entries"_L1);
}

static void writeText(TextWriter &out, const CMD &packet)
{
    out.string(packet.name);
    out.string(packet.command);
    out.rest(packet.arguments);
}

static void writeText(TextWriter &out, const CMLToClient &packet)
{
    out.rest(packet.commands);
}

static void writeText(TextWriter &, const CMLToServer &)
{
}

static void writeText(TextWriter &out, const CTToClient &packet)
{
    out.string(packet.name);
    out.string(packet.message);
    out.boolean(packet.is_from_server);
}

static void writeText(TextWriter &out, const CTToServer &packet)
{
    out.string(packet.name);
    out.string(packet.message);
}

static void writeText(TextWriter &out, const CharsCheck &packet)
{
    out.restEnums(packet.taken);
}

static void writeText(TextWriter &out, const DE &packet)
{
    out.integer(packet.id);
}

static void writeText(TextWriter &, const DONE &)
{
}

static void writeText(TextWriter &out, const EE &packet)
{
    out.integer(packet.id);
    out.string(packet.name);
    out.string(packet.description);
    out.string(packet.image);
}

static void writeText(TextWriter &out, const EI &packet)
{
    out.integer(packet.id);
    out.object(packet.details, eIDetailsWire, "details"_L1);
}

static void writeText(TextWriter &out, const EM &packet)
{
    out.integer(packet.batch_index);
    out.restObjects(packet.entries, eMEntriesItemWire, "entries"_L1);
}

static void writeText(TextWriter &out, const FA &packet)
{
    out.rest(packet.areas);
}

static void writeText(TextWriter &out, const FL &packet)
{
    out.rest(packet.features);
}

static void writeText(TextWriter &out, const FM &packet)
{
    out.restObjects(packet.music_list, fMMusicListItemWire, "music_list"_L1);
}

static void writeText(TextWriter &out, const HI &packet)
{
    out.string(packet.hdid);
}

static void writeText(TextWriter &out, const HPToClient &packet)
{
    out.wireEnum(packet.bar);
    out.integer(packet.value);
}

static void writeText(TextWriter &out, const HPToServer &packet)
{
    out.wireEnum(packet.bar);
    out.integer(packet.value);
}

static void writeText(TextWriter &out, const IDToClient &packet)
{
    out.integer(packet.player_id);
    out.string(packet.software);
    out.string(packet.version);
}

static void writeText(TextWriter &out, const IDToServer &packet)
{
    out.string(packet.software);
    out.string(packet.version);
}

static void writeText(TextWriter &out, const JD &packet)
{
    out.wireEnum(packet.state);
}

static void writeText(TextWriter &out, const KB &packet)
{
    out.string(packet.reason);
}

static void writeText(TextWriter &out, const KK &packet)
{
    out.string(packet.reason);
}

static void writeText(TextWriter &out, const LE &packet)
{
    out.restObjects(packet.evidence, lEEvidenceItemWire, "evidence"_L1);
}

static void writeText(TextWriter &out, const MA &packet)
{
    out.integer(packet.player_id);
    out.integer(packet.duration_minutes);
    out.string(packet.reason);
}

static void writeText(TextWriter &out, const MCToClient &packet)
{
    out.string(packet.name);
    out.integer(packet.char_id);
    out.string(packet.showname);
    out.boolean(packet.looping);
    out.wireEnum(packet.channel);
    out.flags(packet.effects, musicEffectsBits);
}

static void writeText(TextWriter &out, const MCToServer &packet)
{
    out.string(packet.name);
    out.integer(packet.char_id);
    out.string(packet.showname);
    out.flags(packet.effects, musicEffectsBits);
}

static void writeText(TextWriter &out, const MEXToClient &packet)
{
    out.string(packet.look);
    out.string(packet.text_effects);
    out.string(packet.partner_look);
}

static void writeText(TextWriter &out, const MEXToServer &packet)
{
    out.string(packet.look);
    out.string(packet.text_effects);
}

static void writeText(TextWriter &out, const MSToClient &packet)
{
    out.wireEnum(packet.desk_modifier);
    out.string(packet.preanim);
    out.string(packet.character);
    out.string(packet.emote);
    out.string(packet.message);
    out.string(packet.side);
    out.string(packet.sfx_name);
    out.wireEnum(packet.emote_modifier);
    out.integer(packet.char_id);
    out.integer(packet.sfx_delay);
    out.enumWithText(packet.shout_modifier, packet.custom_shout, u'&', ShoutModifier::none);
    out.integer(packet.evidence_id);
    out.wireEnum(packet.flip);
    out.boolean(packet.realization);
    out.wireEnum(packet.text_color);
    out.string(packet.showname);
    out.numberWithSuffix(packet.paired_charid, packet.paired_order, -1, 0);
    out.string(packet.paired_name);
    out.string(packet.paired_emote);
    out.object(packet.offset, offsetWire, "offset"_L1);
    out.object(packet.paired_offset, offsetWire, "paired_offset"_L1);
    out.wireEnum(packet.paired_flip);
    out.boolean(packet.noninterrupting_preanim);
    out.boolean(packet.sfx_looping);
    out.boolean(packet.screenshake);
    out.string(packet.frames_shake);
    out.string(packet.frames_realization);
    out.string(packet.frames_sfx);
    out.boolean(packet.additive);
    out.object(packet.effect, effectWire, "effect"_L1);
    out.string(packet.blip_name, packet.slide.has_value());
    out.boolean(packet.slide);
}

static void writeText(TextWriter &out, const MSToServer &packet)
{
    out.wireEnum(packet.desk_modifier);
    out.string(packet.preanim);
    out.string(packet.character);
    out.string(packet.emote);
    out.string(packet.message);
    out.string(packet.side);
    out.string(packet.sfx_name);
    out.wireEnum(packet.emote_modifier);
    out.integer(packet.char_id);
    out.integer(packet.sfx_delay);
    out.enumWithText(packet.shout_modifier, packet.custom_shout, u'&', ShoutModifier::none);
    out.integer(packet.evidence_id);
    out.wireEnum(packet.flip);
    out.boolean(packet.realization);
    out.wireEnum(packet.text_color);
    out.string(packet.showname);
    out.numberWithSuffix(packet.paired_charid, packet.paired_order, -1, 0);
    out.object(packet.offset, offsetWire, "offset"_L1);
    out.boolean(packet.noninterrupting_preanim);
    out.boolean(packet.sfx_looping);
    out.boolean(packet.screenshake);
    out.string(packet.frames_shake);
    out.string(packet.frames_realization);
    out.string(packet.frames_sfx);
    out.boolean(packet.additive);
    out.object(packet.effect, effectWire, "effect"_L1);
    out.string(packet.blip_name, packet.slide.has_value());
    out.boolean(packet.slide);
}

static void writeText(TextWriter &out, const MU &packet)
{
    out.integer(packet.char_id);
}

static void writeText(TextWriter &out, const PE &packet)
{
    out.string(packet.name);
    out.string(packet.description);
    out.string(packet.image);
}

static void writeText(TextWriter &out, const PGI &packet)
{
    out.integer(packet.uid);
    out.string(packet.name);
    out.string(packet.layout);
    out.integer(packet.members);
    out.integer(packet.seconds);
    out.string(packet.group);
}

static void writeText(TextWriter &out, const PGP &packet)
{
    out.object(packet.offset, offsetWire, "offset"_L1);
    out.wireEnum(packet.flip);
}

static void writeText(TextWriter &out, const PGS &packet)
{
    out.string(packet.layout);
    out.integer(packet.focus);
    out.integer(packet.speaker);
    out.rest(packet.members);
}

static void writeText(TextWriter &out, const PGToClient &packet)
{
    out.string(packet.layout);
    out.integer(packet.admin);
    out.integer(packet.focus);
    out.string(packet.name);
    out.rest(packet.members);
}

static void writeText(TextWriter &, const PGToServer &)
{
}

static void writeText(TextWriter &out, const PN &packet)
{
    out.integer(packet.player_count);
    out.integer(packet.max_players);
    out.string(packet.server_description);
}

static void writeText(TextWriter &out, const PR &packet)
{
    out.integer(packet.id);
    out.wireEnum(packet.type);
}

static void writeText(TextWriter &out, const PU &packet)
{
    out.integer(packet.id);
    out.wireEnum(packet.type);
    out.string(packet.data);
}

static void writeText(TextWriter &out, const PV &packet)
{
    out.integer(packet.player_id);
    out.constant("CID"_L1);
    out.integer(packet.char_id);
}

static void writeText(TextWriter &, const RC &)
{
}

static void writeText(TextWriter &, const RD &)
{
}

static void writeText(TextWriter &, const RM &)
{
}

static void writeText(TextWriter &out, const RMC &packet)
{
    out.string(packet.to_time);
}

static void writeText(TextWriter &, const RP &)
{
}

static void writeText(TextWriter &out, const SC &packet)
{
    out.restObjects(packet.char_data, sCCharDataItemWire, "char_data"_L1);
}

static void writeText(TextWriter &out, const SD &packet)
{
    out.joined(packet.positions, u'*', "positions"_L1);
}

static void writeText(TextWriter &out, const SETCASE &packet)
{
    out.string(packet.cases);
    out.boolean(packet.will_cm);
    out.boolean(packet.will_def);
    out.boolean(packet.will_pro);
    out.boolean(packet.will_judge);
    out.boolean(packet.will_jury);
    out.boolean(packet.will_steno);
}

static void writeText(TextWriter &out, const SI &packet)
{
    out.integer(packet.char_count);
    out.integer(packet.evi_count);
    out.integer(packet.mus_count);
}

static void writeText(TextWriter &out, const SM &packet)
{
    out.restObjects(packet.music_list, sMMusicListItemWire, "music_list"_L1);
}

static void writeText(TextWriter &out, const SP &packet)
{
    out.string(packet.side);
}

static void writeText(TextWriter &out, const ST &packet)
{
    out.string(packet.subtheme);
    out.boolean(packet.reload);
}

static void writeText(TextWriter &out, const STLToClient &packet)
{
    out.string(packet.page);
    out.rest(packet.settings);
}

static void writeText(TextWriter &out, const STLToServer &packet)
{
    out.string(packet.page);
}

static void writeText(TextWriter &out, const TI &packet)
{
    out.integer(packet.timer_id);
    out.wireEnum(packet.command);
    out.integer(packet.time);
}

static void writeText(TextWriter &out, const UM &packet)
{
    out.integer(packet.char_id);
}

static void writeText(TextWriter &out, const ZZToClient &packet)
{
    out.string(packet.reason);
}

static void writeText(TextWriter &out, const ZZToServer &packet)
{
    out.string(packet.reason);
    out.integer(packet.reported_player_id);
}

static void writeText(TextWriter &, const askchaa &)
{
}

static void writeText(TextWriter &, const checkconnection &)
{
}

static void writeText(TextWriter &out, const decryptor &packet)
{
    out.string(packet.value);
}

std::expected<QString, WriteError> writeText(const PacketToClient &packet)
{
    return std::visit([](const auto &alternative) { return writeTextOf(alternative); }, packet);
}

std::expected<QString, WriteError> writeText(const PacketToServer &packet)
{
    return std::visit([](const auto &alternative) { return writeTextOf(alternative); }, packet);
}

} // namespace ao2::detail
