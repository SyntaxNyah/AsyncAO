#include "protocol/serverprotocol.h"

#include <algorithm>
#include <cctype>
#include <charconv>
#include <exception>
#include <format>
#include <ranges>
#include <string_view>
#include <vector>

namespace ao::protocol {

namespace {

bool equalsIgnoringCase(std::string_view left, std::string_view right)
{
    return std::ranges::equal(left, right,
                              [](unsigned char a, unsigned char b) { return std::tolower(a) == std::tolower(b); });
}

constexpr char playerMark = '@';
constexpr std::string_view addPlayerHeader = "AP";
constexpr std::string_view removePlayerHeader = "RP";

struct MarkedFrame
{
    std::optional<int> player;
    std::string frame;
};

std::optional<int> toNumber(std::string_view text)
{
    int number = 0;
    const auto [end, error] = std::from_chars(text.begin(), text.end(), number);
    const bool isNumber = error == std::errc() && end == text.end() && number >= 0;
    return isNumber ? std::optional(number) : std::nullopt;
}

// "@3#CT#…" is the packet "CT#…" for player 3.
MarkedFrame withoutMark(const std::string &frame)
{
    const auto end = frame.find('#');
    if (!frame.starts_with(playerMark) || end == std::string::npos) {
        return {.player = {}, .frame = frame};
    }
    const auto player = toNumber(std::string_view(frame).substr(1, end - 1));
    return player ? MarkedFrame{.player = player, .frame = frame.substr(end + 1)}
                  : MarkedFrame{.player = {}, .frame = frame};
}

std::string readHeader(const std::string &frame)
{
    try {
        return aolib::read_header(frame);
    } catch (const aolib::Error &) {
        return {};
    }
}

AddPlayerAnswer readAddPlayerAnswer(const std::string &frame)
{
    if (frame.starts_with('{')) {
        const auto fields = nlohmann::json::parse(frame);
        const int player = fields.value("player_id", -1);
        return {.player = player >= 0 ? std::optional(player) : std::nullopt,
                .refusal = fields.value("refusal", std::string()),
                .extras = {}};
    }
    std::vector<std::string> fields;
    for (const auto field : std::views::split(frame, '#')) {
        fields.emplace_back(field.begin(), field.end());
    }
    // The first one is the header, the last one the closing "%".
    constexpr std::size_t withRefusal = 4;
    return {.player = fields.size() > 2 ? toNumber(fields.at(1)) : std::nullopt,
            .refusal = fields.size() >= withRefusal ? aolib::unescape_fanta(fields.at(2)) : std::string(),
            .extras = {}};
}

} // namespace

std::string OutgoingPacket::header() const
{
    if (const auto *typed = std::get_if<std::shared_ptr<const aolib::Outgoing>>(&packet)) {
        return (*typed)->header();
    }
    return std::string(std::holds_alternative<AddPlayer>(packet) ? addPlayerHeader : removePlayerHeader);
}

ServerProtocol::ServerProtocol() : m_session(errorsGoToTheReceivedPacket())
{
    listenFor(&aolib::ServerSession::OnARUP);
    listenFor(&aolib::ServerSession::OnASS);
    listenFor(&aolib::ServerSession::OnAUTH);
    listenFor(&aolib::ServerSession::OnBB);
    listenFor(&aolib::ServerSession::OnBD);
    listenFor(&aolib::ServerSession::OnBN);
    listenFor(&aolib::ServerSession::OnCASEA);
    listenFor(&aolib::ServerSession::OnCHECK);
    listenFor(&aolib::ServerSession::OnCI);
    listenFor(&aolib::ServerSession::OnCT);
    listenFor(&aolib::ServerSession::OnCharsCheck);
    listenFor(&aolib::ServerSession::OnDONE);
    listenFor(&aolib::ServerSession::OnEI);
    listenFor(&aolib::ServerSession::OnEM);
    listenFor(&aolib::ServerSession::OnFA);
    listenFor(&aolib::ServerSession::OnFL);
    listenFor(&aolib::ServerSession::OnFM);
    listenFor(&aolib::ServerSession::OnHP);
    listenFor(&aolib::ServerSession::OnID);
    listenFor(&aolib::ServerSession::OnJD);
    listenFor(&aolib::ServerSession::OnKB);
    listenFor(&aolib::ServerSession::OnKK);
    listenFor(&aolib::ServerSession::OnLE);
    listenFor(&aolib::ServerSession::OnMC);
    listenFor(&aolib::ServerSession::OnMS);
    listenFor(&aolib::ServerSession::OnPN);
    listenFor(&aolib::ServerSession::OnPR);
    listenFor(&aolib::ServerSession::OnPU);
    listenFor(&aolib::ServerSession::OnPV);
    listenFor(&aolib::ServerSession::OnRMC);
    listenFor(&aolib::ServerSession::OnRT);
    listenFor(&aolib::ServerSession::OnSC);
    listenFor(&aolib::ServerSession::OnSI);
    listenFor(&aolib::ServerSession::OnSM);
    listenFor(&aolib::ServerSession::OnSP);
    listenFor(&aolib::ServerSession::OnST);
    listenFor(&aolib::ServerSession::OnTI);
    listenFor(&aolib::ServerSession::OnZZ);
    listenFor(&aolib::ServerSession::OnCML);
    listenFor(&aolib::ServerSession::OnGP);
    listenFor(&aolib::ServerSession::OnMEX);
    listenFor(&aolib::ServerSession::OnMU);
    listenFor(&aolib::ServerSession::OnSD);
    listenFor(&aolib::ServerSession::OnSTL);
    listenFor(&aolib::ServerSession::OnUM);
    listenFor(&aolib::ServerSession::OnCheckconnection);
    listenFor(&aolib::ServerSession::OnDecryptor);
}

aolib::SessionConfig ServerProtocol::errorsGoToTheReceivedPacket()
{
    aolib::SessionConfig config;
    config.on_malformed_frame = [this](const aolib::Error &error, const std::string &) { fail({}, error.what()); };
    config.on_unknown_header
        = [this](const std::string &header, const std::string &) { fail(header, "unknown packet"); };
    config.on_decode_error = [this](const std::string &header, const aolib::Error &error, const std::string &) {
        fail(header, error.what());
    };
    config.on_unhandled
        = [this](const std::string &header, const std::any &) { fail(header, "not a packet the client reads"); };
    return config;
}

void ServerProtocol::fail(std::string header, std::string reason)
{
    m_received = std::unexpected(ProtocolError{.header = std::move(header), .reason = std::move(reason)});
}

template<typename Packet>
void ServerProtocol::listenFor(void (aolib::ServerSession::*on)(std::function<void(const Packet &)>))
{
    (m_session.*on)([this](const Packet &packet) { m_received = ServerPacket{packet}; });
}

std::expected<ReceivedPacket, ProtocolError> ServerProtocol::receive(const std::string &frame)
{
    const MarkedFrame marked = withoutMark(frame);
    return receiveUnmarked(marked.frame).transform([&marked](const ServerPacket &packet) {
        return ReceivedPacket{.player = marked.player, .packet = packet};
    });
}

std::expected<ServerPacket, ProtocolError> ServerProtocol::receiveUnmarked(const std::string &frame)
{
    if (readHeader(frame) == addPlayerHeader) {
        try {
            return readAddPlayerAnswer(frame);
        } catch (const nlohmann::json::exception &error) {
            return std::unexpected(ProtocolError{.header = std::string(addPlayerHeader), .reason = error.what()});
        }
    }
    m_received.reset();
    try {
        m_session.receive(frame);
    } catch (const std::exception &error) {
        // aolib reports damaged packets itself, except for numbers that are too large.
        fail(readHeader(frame), error.what());
    }
    if (!m_received) {
        return std::unexpected(ProtocolError{.header = {}, .reason = "the frame produced no packet"});
    }
    auto result = std::move(*m_received);
    if (result) {
        switchToJsonIfAnnounced(frame, *result);
    }
    return result;
}

std::expected<std::string, ProtocolError> ServerProtocol::encode(const OutgoingPacket &packet) const
{
    const std::string mark = packet.player ? std::format("{}{}#", playerMark, *packet.player) : std::string();
    const auto *typed = std::get_if<std::shared_ptr<const aolib::Outgoing>>(&packet.packet);
    if (typed == nullptr) {
        return mark + (usesJson() ? std::format(R"({{"$header":"{}"}})", packet.header()) : packet.header() + "#%");
    }
    const auto wireMode = usesJson() ? aolib::WireMode::json : aolib::WireMode::fanta;
    try {
        return mark + aolib::encode(**typed, wireMode);
    } catch (const aolib::Error &error) {
        return std::unexpected(ProtocolError{.header = packet.header(), .reason = error.what()});
    }
}

bool ServerProtocol::usesJson() const
{
    return m_session.json_mode();
}

// A server that sends JSON, or announces it in its decryptor greeting, gets JSON back.
void ServerProtocol::switchToJsonIfAnnounced(const std::string &frame, const ServerPacket &packet)
{
    const bool frameIsJson = frame.starts_with('{');
    const auto *greeting = std::get_if<aolib::decryptor>(&packet);
    const bool greetingAnnouncesJson = greeting != nullptr && equalsIgnoringCase(greeting->value, "json");
    if (frameIsJson || greetingAnnouncesJson) {
        m_session.set_json_mode(true);
    }
}

} // namespace ao::protocol
