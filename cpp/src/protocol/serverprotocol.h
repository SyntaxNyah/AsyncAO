#pragma once

#include <aolib/aolib.hpp>
#include <aolib/session.hpp>
#include <expected>
#include <functional>
#include <memory>
#include <optional>
#include <string>
#include <variant>

namespace ao::protocol {

// How a server answers the wish for one more player on this connection. aolib knows AP and RP from its next release.
struct AddPlayerAnswer
{
    // Nothing when it refuses.
    std::optional<int> player;
    std::string refusal;
    nlohmann::json extras;

    [[nodiscard]] std::string header() const { return "AP"; }
};

// Every packet a server can send, as aolib decodes it.
using ServerPacket
    = std::variant<aolib::ARUP, aolib::ASS, aolib::AUTH, aolib::BB, aolib::BD, aolib::BN, aolib::CASEAToClient,
                   aolib::CHECK, aolib::CI, aolib::CTToClient, aolib::CharsCheck, aolib::DONE, aolib::EI, aolib::EM,
                   aolib::FA, aolib::FL, aolib::FM, aolib::HPToClient, aolib::IDToClient, aolib::JD, aolib::KB,
                   aolib::KK, aolib::LE, aolib::MCToClient, aolib::MSToClient, aolib::PN, aolib::PR, aolib::PU,
                   aolib::PV, aolib::RMC, aolib::RTToClient, aolib::SC, aolib::SI, aolib::SM, aolib::SP, aolib::ST,
                   aolib::TI, aolib::ZZToClient, aolib::CMLToClient, aolib::GP, aolib::MEXToClient, aolib::MU,
                   aolib::SD, aolib::STLToClient, aolib::UM, aolib::checkconnection, aolib::decryptor, AddPlayerAnswer>;

// A connection can have several players. What is meant for only one of them carries that player's number.
struct ReceivedPacket
{
    std::optional<int> player;
    ServerPacket packet;
};

struct AddPlayer
{
};
struct RemovePlayer
{
};

struct OutgoingPacket
{
    // The first player of a connection has no number here.
    std::optional<int> player;
    std::variant<std::shared_ptr<const aolib::Outgoing>, AddPlayer, RemovePlayer> packet;

    [[nodiscard]] std::string header() const;
};

struct ProtocolError
{
    std::string header;
    std::string reason;
};

// Turns the frames a server sends into packets, and the client's packets into frames in the server's wire form.
class ServerProtocol
{
public:
    ServerProtocol();
    ServerProtocol(const ServerProtocol &) = delete;
    ServerProtocol &operator=(const ServerProtocol &) = delete;
    ServerProtocol(ServerProtocol &&) = delete;
    ServerProtocol &operator=(ServerProtocol &&) = delete;
    ~ServerProtocol() = default;

    [[nodiscard]] std::expected<ReceivedPacket, ProtocolError> receive(const std::string &frame);
    [[nodiscard]] std::expected<std::string, ProtocolError> encode(const OutgoingPacket &packet) const;
    [[nodiscard]] bool usesJson() const;

private:
    [[nodiscard]] std::expected<ServerPacket, ProtocolError> receiveUnmarked(const std::string &frame);
    aolib::SessionConfig errorsGoToTheReceivedPacket();
    void fail(std::string header, std::string reason);
    template<typename Packet> void listenFor(void (aolib::ServerSession::*on)(std::function<void(const Packet &)>));
    void switchToJsonIfAnnounced(const std::string &frame, const ServerPacket &packet);

    aolib::ServerSession m_session;
    std::optional<std::expected<ServerPacket, ProtocolError>> m_received;
};

} // namespace ao::protocol
