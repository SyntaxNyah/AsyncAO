// AUTO-GENERATED from spec/ by aolib-gen. Do not edit.
#pragma once

#include "../packet_io.h"

#include <array>

namespace ao2::detail {

template<>
constexpr std::span<const EnumEntry<AreaUpdateType>> enumEntries<AreaUpdateType>()
{
    static constexpr EnumEntry<AreaUpdateType> entries[] = {
        {AreaUpdateType::player_count, QLatin1StringView("player_count"), 0},
        {AreaUpdateType::status, QLatin1StringView("status"), 1},
        {AreaUpdateType::case_manager, QLatin1StringView("case_manager"), 2},
        {AreaUpdateType::locked, QLatin1StringView("locked"), 3},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<AuthState>> enumEntries<AuthState>()
{
    static constexpr EnumEntry<AuthState> entries[] = {
        {AuthState::logout, QLatin1StringView("logout"), -1},
        {AuthState::failed, QLatin1StringView("failed"), 0},
        {AuthState::success, QLatin1StringView("success"), 1},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<CharAvailability>> enumEntries<CharAvailability>()
{
    static constexpr EnumEntry<CharAvailability> entries[] = {
        {CharAvailability::free, QLatin1StringView("free"), 0},
        {CharAvailability::taken, QLatin1StringView("taken"), -1},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<DeskModifier>> enumEntries<DeskModifier>()
{
    static constexpr EnumEntry<DeskModifier> entries[] = {
        {DeskModifier::hidden, QLatin1StringView("hidden"), 0},
        {DeskModifier::shown, QLatin1StringView("shown"), 1},
        {DeskModifier::hide_during_preanim, QLatin1StringView("hide_during_preanim"), 2},
        {DeskModifier::show_during_preanim, QLatin1StringView("show_during_preanim"), 3},
        {DeskModifier::hide_and_center_during_preanim, QLatin1StringView("hide_and_center_during_preanim"), 4},
        {DeskModifier::show_during_preanim_then_center, QLatin1StringView("show_during_preanim_then_center"), 5},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<EmoteModifier>> enumEntries<EmoteModifier>()
{
    static constexpr EnumEntry<EmoteModifier> entries[] = {
        {EmoteModifier::no_preanim, QLatin1StringView("no_preanim"), 0},
        {EmoteModifier::preanim, QLatin1StringView("preanim"), 1},
        {EmoteModifier::preanim_and_objection, QLatin1StringView("preanim_and_objection"), 2},
        {EmoteModifier::unused_3, QLatin1StringView("unused_3"), 3},
        {EmoteModifier::unused_4, QLatin1StringView("unused_4"), 4},
        {EmoteModifier::zoom, QLatin1StringView("zoom"), 5},
        {EmoteModifier::objection_zoom, QLatin1StringView("objection_zoom"), 6},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<Flip>> enumEntries<Flip>()
{
    static constexpr EnumEntry<Flip> entries[] = {
        {Flip::none, QLatin1StringView("none"), 0},
        {Flip::horizontal, QLatin1StringView("horizontal"), 1},
        {Flip::vertical, QLatin1StringView("vertical"), 2},
        {Flip::horizontal_and_vertical, QLatin1StringView("horizontal_and_vertical"), 3},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<JudgeState>> enumEntries<JudgeState>()
{
    static constexpr EnumEntry<JudgeState> entries[] = {
        {JudgeState::by_position, QLatin1StringView("by_position"), -1},
        {JudgeState::hidden, QLatin1StringView("hidden"), 0},
        {JudgeState::shown, QLatin1StringView("shown"), 1},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<MusicChannel>> enumEntries<MusicChannel>()
{
    static constexpr EnumEntry<MusicChannel> entries[] = {
        {MusicChannel::music, QLatin1StringView("music"), 0},
        {MusicChannel::ambience, QLatin1StringView("ambience"), 1},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<PenaltyBar>> enumEntries<PenaltyBar>()
{
    static constexpr EnumEntry<PenaltyBar> entries[] = {
        {PenaltyBar::defense, QLatin1StringView("defense"), 1},
        {PenaltyBar::prosecution, QLatin1StringView("prosecution"), 2},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<PlayerDataType>> enumEntries<PlayerDataType>()
{
    static constexpr EnumEntry<PlayerDataType> entries[] = {
        {PlayerDataType::ooc_name, QLatin1StringView("ooc_name"), 0},
        {PlayerDataType::char_name, QLatin1StringView("char_name"), 1},
        {PlayerDataType::showname, QLatin1StringView("showname"), 2},
        {PlayerDataType::area_id, QLatin1StringView("area_id"), 3},
        {PlayerDataType::ipid, QLatin1StringView("ipid"), 4},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<PlayerListUpdate>> enumEntries<PlayerListUpdate>()
{
    static constexpr EnumEntry<PlayerListUpdate> entries[] = {
        {PlayerListUpdate::add, QLatin1StringView("add"), 0},
        {PlayerListUpdate::remove, QLatin1StringView("remove"), 1},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<RTAnimation>> enumEntries<RTAnimation>()
{
    static constexpr EnumEntry<RTAnimation> entries[] = {
        {RTAnimation::witness_testimony, QLatin1StringView("witness_testimony"), 0},
        {RTAnimation::cross_examination, QLatin1StringView("cross_examination"), 0},
        {RTAnimation::not_guilty, QLatin1StringView("not_guilty"), 0},
        {RTAnimation::guilty, QLatin1StringView("guilty"), 0},
        {RTAnimation::end_animation, QLatin1StringView("end_animation"), 0},
        {RTAnimation::custom, QLatin1StringView("custom"), 0},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<ShoutModifier>> enumEntries<ShoutModifier>()
{
    static constexpr EnumEntry<ShoutModifier> entries[] = {
        {ShoutModifier::none, QLatin1StringView("none"), 0},
        {ShoutModifier::hold_it, QLatin1StringView("hold_it"), 1},
        {ShoutModifier::objection, QLatin1StringView("objection"), 2},
        {ShoutModifier::take_that, QLatin1StringView("take_that"), 3},
        {ShoutModifier::custom, QLatin1StringView("custom"), 4},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<TextColor>> enumEntries<TextColor>()
{
    static constexpr EnumEntry<TextColor> entries[] = {
        {TextColor::white, QLatin1StringView("white"), 0},
        {TextColor::green, QLatin1StringView("green"), 1},
        {TextColor::red, QLatin1StringView("red"), 2},
        {TextColor::orange, QLatin1StringView("orange"), 3},
        {TextColor::blue, QLatin1StringView("blue"), 4},
        {TextColor::yellow, QLatin1StringView("yellow"), 5},
        {TextColor::pink, QLatin1StringView("pink"), 6},
        {TextColor::cyan, QLatin1StringView("cyan"), 7},
        {TextColor::grey, QLatin1StringView("grey"), 8},
        {TextColor::rainbow, QLatin1StringView("rainbow"), 9},
    };
    return entries;
}

template<>
constexpr std::span<const EnumEntry<TimerCommand>> enumEntries<TimerCommand>()
{
    static constexpr EnumEntry<TimerCommand> entries[] = {
        {TimerCommand::start, QLatin1StringView("start"), 0},
        {TimerCommand::pause, QLatin1StringView("pause"), 1},
        {TimerCommand::show, QLatin1StringView("show"), 2},
        {TimerCommand::hide, QLatin1StringView("hide"), 3},
    };
    return entries;
}

inline constexpr ObjectWire effectWire{u'|', 3, false, true};
inline constexpr std::array<FlagBit<MusicEffects>, 4> musicEffectsBits = {
    FlagBit<MusicEffects>{&MusicEffects::fade_in, 1},
    FlagBit<MusicEffects>{&MusicEffects::fade_out, 2},
    FlagBit<MusicEffects>{&MusicEffects::sync_position, 4},
    FlagBit<MusicEffects>{&MusicEffects::no_repeat, 8},
};

inline constexpr ObjectWire offsetWire{u'&', 2, true, true};
inline constexpr ObjectWire cIEntriesItemWire{u'&', 2, false, false};
inline constexpr ObjectWire eIDetailsWire{u'&', 4, false, false};
inline constexpr ObjectWire eMEntriesItemWire{u'&', 2, false, false};
inline constexpr ObjectWire fMMusicListItemWire{u'&', 1, false, false};
inline constexpr ObjectWire gPMembersItemWire{u'&', 8, false, false};
inline constexpr ObjectWire lEEvidenceItemWire{u'&', 3, false, false};
inline constexpr ObjectWire sCCharDataItemWire{u'&', 3, false, false};
inline constexpr ObjectWire sMMusicListItemWire{u'&', 1, false, false};

template<>
inline constexpr QLatin1StringView packetHeader<APToClient>{"AP"};
template<>
inline constexpr QLatin1StringView packetHeader<APToServer>{"AP"};
template<>
inline constexpr QLatin1StringView packetHeader<ARUP>{"ARUP"};
template<>
inline constexpr QLatin1StringView packetHeader<ASS>{"ASS"};
template<>
inline constexpr QLatin1StringView packetHeader<AUTH>{"AUTH"};
template<>
inline constexpr QLatin1StringView packetHeader<BB>{"BB"};
template<>
inline constexpr QLatin1StringView packetHeader<BD>{"BD"};
template<>
inline constexpr QLatin1StringView packetHeader<BN>{"BN"};
template<>
inline constexpr QLatin1StringView packetHeader<CASEAToClient>{"CASEA"};
template<>
inline constexpr QLatin1StringView packetHeader<CASEAToServer>{"CASEA"};
template<>
inline constexpr QLatin1StringView packetHeader<CC>{"CC"};
template<>
inline constexpr QLatin1StringView packetHeader<CH>{"CH"};
template<>
inline constexpr QLatin1StringView packetHeader<CHECK>{"CHECK"};
template<>
inline constexpr QLatin1StringView packetHeader<CI>{"CI"};
template<>
inline constexpr QLatin1StringView packetHeader<CMD>{"CMD"};
template<>
inline constexpr QLatin1StringView packetHeader<CMLToClient>{"CML"};
template<>
inline constexpr QLatin1StringView packetHeader<CMLToServer>{"CML"};
template<>
inline constexpr QLatin1StringView packetHeader<CTToClient>{"CT"};
template<>
inline constexpr QLatin1StringView packetHeader<CTToServer>{"CT"};
template<>
inline constexpr QLatin1StringView packetHeader<CharsCheck>{"CharsCheck"};
template<>
inline constexpr QLatin1StringView packetHeader<DE>{"DE"};
template<>
inline constexpr QLatin1StringView packetHeader<DONE>{"DONE"};
template<>
inline constexpr QLatin1StringView packetHeader<EE>{"EE"};
template<>
inline constexpr QLatin1StringView packetHeader<EI>{"EI"};
template<>
inline constexpr QLatin1StringView packetHeader<EM>{"EM"};
template<>
inline constexpr QLatin1StringView packetHeader<FA>{"FA"};
template<>
inline constexpr QLatin1StringView packetHeader<FL>{"FL"};
template<>
inline constexpr QLatin1StringView packetHeader<FM>{"FM"};
template<>
inline constexpr QLatin1StringView packetHeader<GP>{"GP"};
template<>
inline constexpr QLatin1StringView packetHeader<HI>{"HI"};
template<>
inline constexpr QLatin1StringView packetHeader<HPToClient>{"HP"};
template<>
inline constexpr QLatin1StringView packetHeader<HPToServer>{"HP"};
template<>
inline constexpr QLatin1StringView packetHeader<IDToClient>{"ID"};
template<>
inline constexpr QLatin1StringView packetHeader<IDToServer>{"ID"};
template<>
inline constexpr QLatin1StringView packetHeader<JD>{"JD"};
template<>
inline constexpr QLatin1StringView packetHeader<KB>{"KB"};
template<>
inline constexpr QLatin1StringView packetHeader<KK>{"KK"};
template<>
inline constexpr QLatin1StringView packetHeader<LE>{"LE"};
template<>
inline constexpr QLatin1StringView packetHeader<MA>{"MA"};
template<>
inline constexpr QLatin1StringView packetHeader<MCToClient>{"MC"};
template<>
inline constexpr QLatin1StringView packetHeader<MCToServer>{"MC"};
template<>
inline constexpr QLatin1StringView packetHeader<MEXToClient>{"MEX"};
template<>
inline constexpr QLatin1StringView packetHeader<MEXToServer>{"MEX"};
template<>
inline constexpr QLatin1StringView packetHeader<MSToClient>{"MS"};
template<>
inline constexpr QLatin1StringView packetHeader<MSToServer>{"MS"};
template<>
inline constexpr QLatin1StringView packetHeader<MU>{"MU"};
template<>
inline constexpr QLatin1StringView packetHeader<PE>{"PE"};
template<>
inline constexpr QLatin1StringView packetHeader<PGI>{"PGI"};
template<>
inline constexpr QLatin1StringView packetHeader<PGP>{"PGP"};
template<>
inline constexpr QLatin1StringView packetHeader<PGS>{"PGS"};
template<>
inline constexpr QLatin1StringView packetHeader<PGToClient>{"PG"};
template<>
inline constexpr QLatin1StringView packetHeader<PGToServer>{"PG"};
template<>
inline constexpr QLatin1StringView packetHeader<PN>{"PN"};
template<>
inline constexpr QLatin1StringView packetHeader<PR>{"PR"};
template<>
inline constexpr QLatin1StringView packetHeader<PU>{"PU"};
template<>
inline constexpr QLatin1StringView packetHeader<PV>{"PV"};
template<>
inline constexpr QLatin1StringView packetHeader<RC>{"RC"};
template<>
inline constexpr QLatin1StringView packetHeader<RD>{"RD"};
template<>
inline constexpr QLatin1StringView packetHeader<RM>{"RM"};
template<>
inline constexpr QLatin1StringView packetHeader<RMC>{"RMC"};
template<>
inline constexpr QLatin1StringView packetHeader<RP>{"RP"};
template<>
inline constexpr QLatin1StringView packetHeader<RTToClient>{"RT"};
template<>
inline constexpr QLatin1StringView packetHeader<RTToServer>{"RT"};
template<>
inline constexpr QLatin1StringView packetHeader<SC>{"SC"};
template<>
inline constexpr QLatin1StringView packetHeader<SD>{"SD"};
template<>
inline constexpr QLatin1StringView packetHeader<SETCASE>{"SETCASE"};
template<>
inline constexpr QLatin1StringView packetHeader<SI>{"SI"};
template<>
inline constexpr QLatin1StringView packetHeader<SM>{"SM"};
template<>
inline constexpr QLatin1StringView packetHeader<SP>{"SP"};
template<>
inline constexpr QLatin1StringView packetHeader<ST>{"ST"};
template<>
inline constexpr QLatin1StringView packetHeader<STLToClient>{"STL"};
template<>
inline constexpr QLatin1StringView packetHeader<STLToServer>{"STL"};
template<>
inline constexpr QLatin1StringView packetHeader<TI>{"TI"};
template<>
inline constexpr QLatin1StringView packetHeader<UM>{"UM"};
template<>
inline constexpr QLatin1StringView packetHeader<ZZToClient>{"ZZ"};
template<>
inline constexpr QLatin1StringView packetHeader<ZZToServer>{"ZZ"};
template<>
inline constexpr QLatin1StringView packetHeader<askchaa>{"askchaa"};
template<>
inline constexpr QLatin1StringView packetHeader<checkconnection>{"checkconnection"};
template<>
inline constexpr QLatin1StringView packetHeader<decryptor>{"decryptor"};

template<>
inline constexpr bool jsonOnly<GP> = true;

template<>
inline constexpr qsizetype minSlots<MSToClient> = 15;

} // namespace ao2::detail
