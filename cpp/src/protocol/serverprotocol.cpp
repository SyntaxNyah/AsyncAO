#include "protocol/serverprotocol.h"

#include <algorithm>
#include <cctype>
#include <string_view>

namespace ao::protocol {

namespace {

bool equalsIgnoringCase(std::string_view left, std::string_view right)
{
    return std::ranges::equal(left, right,
                              [](unsigned char a, unsigned char b) { return std::tolower(a) == std::tolower(b); });
}

} // namespace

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

std::expected<ServerPacket, ProtocolError> ServerProtocol::receive(const std::string &frame)
{
    m_received.reset();
    m_session.receive(frame);
    if (!m_received) {
        return std::unexpected(ProtocolError{.header = {}, .reason = "the frame produced no packet"});
    }
    auto result = std::move(*m_received);
    if (result) {
        switchToJsonIfAnnounced(frame, *result);
    }
    return result;
}

std::expected<std::string, ProtocolError> ServerProtocol::encode(const aolib::Outgoing &packet) const
{
    const auto wireMode = usesJson() ? aolib::WireMode::json : aolib::WireMode::fanta;
    try {
        return aolib::encode(packet, wireMode);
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
