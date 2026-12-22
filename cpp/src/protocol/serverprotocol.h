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

// Every packet a server can send, as aolib decodes it.
using ServerPacket
    = std::variant<aolib::ARUP, aolib::ASS, aolib::AUTH, aolib::BB, aolib::BD, aolib::BN, aolib::CASEAToClient,
                   aolib::CHECK, aolib::CI, aolib::CTToClient, aolib::CharsCheck, aolib::DONE, aolib::EI, aolib::EM,
                   aolib::FA, aolib::FL, aolib::FM, aolib::HPToClient, aolib::IDToClient, aolib::JD, aolib::KB,
                   aolib::KK, aolib::LE, aolib::MCToClient, aolib::MSToClient, aolib::PN, aolib::PR, aolib::PU,
                   aolib::PV, aolib::RMC, aolib::RTToClient, aolib::SC, aolib::SI, aolib::SM, aolib::SP, aolib::ST,
                   aolib::TI, aolib::ZZToClient, aolib::decryptor>;

// A packet of the client, as it is handed from thread to thread.
using OutgoingPacket = std::shared_ptr<const aolib::Outgoing>;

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

    [[nodiscard]] std::expected<ServerPacket, ProtocolError> receive(const std::string &frame);
    [[nodiscard]] std::expected<std::string, ProtocolError> encode(const aolib::Outgoing &packet) const;
    [[nodiscard]] bool usesJson() const;

private:
    aolib::SessionConfig errorsGoToTheReceivedPacket();
    void fail(std::string header, std::string reason);
    template<typename Packet> void listenFor(void (aolib::ServerSession::*on)(std::function<void(const Packet &)>));
    void switchToJsonIfAnnounced(const std::string &frame, const ServerPacket &packet);

    aolib::ServerSession m_session;
    std::optional<std::expected<ServerPacket, ProtocolError>> m_received;
};

} // namespace ao::protocol
