#include "ao2/codec.h"

#include "dispatch.h"

#include <QJsonDocument>

using namespace Qt::StringLiterals;

namespace ao2 {

namespace {

constexpr QLatin1StringView headerKey("$header");
constexpr QLatin1StringView legacyHeaderKey("header");
constexpr QStringView whitespace = u" \t\n\v\f\r";

ParseError damaged(const QString &header, const QString &reason)
{
    return {ParseError::Kind::Damaged, header, reason};
}

bool isBlank(QStringView text)
{
    return std::ranges::all_of(text, [](QChar c) { return whitespace.contains(c); });
}

// "HEADER#slot#slot#%": a closing '%' and one empty slot after the last '#' are not slots.
struct TextFrame
{
    QStringView header;
    detail::TextReader body;
};

std::expected<TextFrame, ParseError> splitTextFrame(QStringView frame)
{
    if (frame.endsWith(u'%'))
        frame.chop(1);
    const qsizetype hash = frame.indexOf(u'#');
    const QStringView header = hash < 0 ? frame : frame.first(hash);
    if (isBlank(header))
        return std::unexpected(damaged({}, u"the header is empty"_s));

    QStringView body = hash < 0 ? QStringView() : frame.sliced(hash + 1);
    if (body.isEmpty())
        return TextFrame{header, detail::TextReader::withoutSlots(u'#')};
    if (body.endsWith(u'#'))
        body.chop(1);
    return TextFrame{header, detail::TextReader(body, u'#')};
}

struct JsonFrame
{
    QString header;
    QJsonObject object;
};

std::expected<JsonFrame, ParseError> parseJsonFrame(QStringView frame)
{
    QJsonParseError parseError;
    const QJsonDocument document = QJsonDocument::fromJson(frame.toUtf8(), &parseError);
    if (parseError.error != QJsonParseError::NoError)
        return std::unexpected(damaged({}, u"invalid JSON: "_s + parseError.errorString()));
    if (!document.isObject())
        return std::unexpected(damaged({}, u"JSON frame is not an object"_s));

    const QJsonObject object = document.object();
    for (const QLatin1StringView key : {headerKey, legacyHeaderKey}) {
        const QJsonValue header = object.value(key);
        if (header.isString())
            return JsonFrame{header.toString(), object};
    }
    return std::unexpected(damaged({}, u"JSON frame has no $header string"_s));
}

template<class Variant>
std::expected<Variant, ParseError> finish(std::optional<std::expected<Variant, QString>> result, QStringView header)
{
    if (!result)
        return std::unexpected(ParseError{ParseError::Kind::UnknownHeader, header.toString(), u"unknown header '"_s + header + u"'"_s});
    if (!*result)
        return std::unexpected(damaged(header.toString(), result->error()));
    return std::move(**result);
}

template<class Variant, class ReadText, class ReadJson>
std::expected<Variant, ParseError> readFrame(QStringView frame, ReadText readText, ReadJson readJson)
{
    if (frame.startsWith(u'{')) {
        const auto json = parseJsonFrame(frame);
        if (!json)
            return std::unexpected(json.error());
        return finish<Variant>(readJson(json->header, json->object), json->header);
    }
    auto text = splitTextFrame(frame);
    if (!text)
        return std::unexpected(text.error());
    return finish<Variant>(readText(text->header, text->body), text->header);
}

template<class Variant>
std::expected<QString, WriteError> write(const Variant &packet, WireFormat format)
{
    return format == WireFormat::Json ? detail::writeJson(packet) : detail::writeText(packet);
}

} // namespace

std::expected<PacketToClient, ParseError> readPacketToClient(QStringView frame)
{
    return readFrame<PacketToClient>(frame, detail::readTextToClient, detail::readJsonToClient);
}

std::expected<PacketToServer, ParseError> readPacketToServer(QStringView frame)
{
    return readFrame<PacketToServer>(frame, detail::readTextToServer, detail::readJsonToServer);
}

std::expected<QString, WriteError> writePacket(const PacketToClient &packet, WireFormat format)
{
    return write(packet, format);
}

std::expected<QString, WriteError> writePacket(const PacketToServer &packet, WireFormat format)
{
    return write(packet, format);
}

std::expected<QString, ParseError> readHeader(QStringView frame)
{
    if (frame.startsWith(u'{')) {
        const auto json = parseJsonFrame(frame);
        if (!json)
            return std::unexpected(json.error());
        return json->header;
    }
    if (frame.endsWith(u'%'))
        frame.chop(1);
    const qsizetype hash = frame.indexOf(u'#');
    const QStringView header = hash < 0 ? frame : frame.first(hash);
    if (isBlank(header))
        return std::unexpected(damaged({}, u"the header is empty"_s));
    return header.toString();
}

} // namespace ao2
