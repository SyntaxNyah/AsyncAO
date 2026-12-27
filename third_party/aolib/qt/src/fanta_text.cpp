#include "fanta_text.h"

#include <QLatin1StringView>

#include <algorithm>
#include <array>
#include <limits>

namespace ao2::detail {

namespace {

struct Escape
{
    QChar character;
    QLatin1StringView text;
};

constexpr std::array<Escape, 4> escapes{{
    {u'#', QLatin1StringView("<num>")},
    {u'&', QLatin1StringView("<and>")},
    {u'%', QLatin1StringView("<percent>")},
    {u'$', QLatin1StringView("<dollar>")},
}};

constexpr int decimalBase = 10;

} // namespace

QString unescapeFanta(QStringView text)
{
    if (!text.contains(u'<'))
        return text.toString();

    QString out;
    out.reserve(text.size());
    qsizetype pos = 0;
    while (pos < text.size()) {
        bool replaced = false;
        if (text[pos] == u'<') {
            for (const Escape &escape : escapes) {
                if (text.sliced(pos).startsWith(escape.text)) {
                    out += escape.character;
                    pos += escape.text.size();
                    replaced = true;
                    break;
                }
            }
        }
        if (!replaced)
            out += text[pos++];
    }
    return out;
}

void appendEscaped(QString &out, QStringView text)
{
    for (const QChar c : text) {
        const auto escape = std::ranges::find(escapes, c, &Escape::character);
        if (escape == escapes.end())
            out += c;
        else
            out += escape->text;
    }
}

bool isWireInteger(QStringView token)
{
    const qsizetype digits = !token.isEmpty() && (token[0] == u'+' || token[0] == u'-') ? 1 : 0;
    return token.size() > digits && std::ranges::all_of(token.sliced(digits), [](QChar c) { return c >= u'0' && c <= u'9'; });
}

bool parseWireInt(QStringView token, int &value)
{
    qsizetype pos = 0;
    bool negative = false;
    if (!token.isEmpty() && (token[0] == u'+' || token[0] == u'-')) {
        negative = token[0] == u'-';
        pos = 1;
    }
    if (pos == token.size())
        return false;

    // Accumulate negatively so that INT_MIN fits.
    qint64 total = 0;
    const qint64 limit = static_cast<qint64>(std::numeric_limits<int>::max()) + (negative ? 1 : 0);
    for (; pos < token.size(); ++pos) {
        const char16_t c = token[pos].unicode();
        if (c < u'0' || c > u'9')
            return false;
        total = total * decimalBase + (c - u'0');
        if (total > limit)
            return false;
    }
    value = static_cast<int>(negative ? -total : total);
    return true;
}

} // namespace ao2::detail
