#include "text_reader.h"

namespace ao2::detail {

std::optional<QStringView> TextReader::take()
{
    if (!m_more)
        return std::nullopt;
    const qsizetype end = m_partsLeft > 1 ? m_text.indexOf(m_separator) : -1;
    if (end < 0) {
        m_more = false;
        return m_text;
    }
    const QStringView slot = m_text.first(end);
    m_text = m_text.sliced(end + 1);
    --m_partsLeft;
    return slot;
}

void TextReader::string(QString &out)
{
    if (const std::optional<QStringView> slot = take())
        out = unescapeFanta(*slot);
}

void TextReader::string(std::optional<QString> &out)
{
    if (const std::optional<QStringView> slot = take())
        out = unescapeFanta(*slot);
}

void TextReader::integer(int &out, QLatin1StringView name)
{
    const std::optional<QStringView> slot = take();
    if (!slot || parseWireInt(*slot, out))
        return;
    if (!m_lenient)
        return failField(name, notANumber(*slot));
    // AO2-Client reads a part of an offset up to the next '&'.
    const qsizetype cut = slot->indexOf(m_separator);
    if (cut < 0 || !parseWireInt(slot->first(cut), out))
        out = 0;
}

void TextReader::integerOr(int &out, int unknown)
{
    const std::optional<QStringView> slot = take();
    if (slot && !parseWireInt(*slot, out))
        out = unknown;
}

void TextReader::booleanOrFalse(bool &out)
{
    if (const std::optional<QStringView> slot = take())
        out = *slot == u"1";
}

void TextReader::booleanOrFalse(std::optional<bool> &out)
{
    if (const std::optional<QStringView> slot = take())
        out = *slot == u"1";
}

void TextReader::integerOrDefault(int &out, QLatin1StringView name)
{
    const std::optional<QStringView> slot = take();
    if (slot && !slot->isEmpty() && !parseWireInt(*slot, out))
        failField(name, notANumber(*slot));
}

void TextReader::boolean(bool &out, QLatin1StringView name)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;
    if (*slot != u"0" && *slot != u"1")
        return failField(name, QLatin1StringView("expected 0 or 1, got '") + *slot + QLatin1Char('\''));
    out = *slot == u"1";
}

void TextReader::boolean(std::optional<bool> &out, QLatin1StringView name)
{
    bool value = false;
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;
    if (*slot != u"0" && *slot != u"1")
        return failField(name, QLatin1StringView("expected 0 or 1, got '") + *slot + QLatin1Char('\''));
    value = *slot == u"1";
    out = value;
}

bool TextReader::hasSlots(qsizetype count) const
{
    if (count <= 0)
        return true;
    if (!m_more)
        return false;
    // The slots are the separators plus one.
    qsizetype from = 0;
    for (qsizetype seen = 1; seen < count; ++seen) {
        const qsizetype at = m_text.indexOf(m_separator, from);
        if (at < 0)
            return false;
        from = at + 1;
    }
    return true;
}

void TextReader::numberWithSuffix(int &base, int &suffix, int suffixDefault, QLatin1StringView baseName,
                                  QLatin1StringView suffixName)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;

    const qsizetype caret = slot->indexOf(u'^');
    const QStringView first = caret < 0 ? *slot : slot->first(caret);
    const QStringView second = caret < 0 ? QStringView() : slot->sliced(caret + 1);
    if (!parseWireInt(first, base))
        return failField(baseName, notANumber(first));
    if (second.isEmpty())
        suffix = suffixDefault;
    else if (!parseWireInt(second, suffix))
        failField(suffixName, notANumber(second));
}

void TextReader::numberWithSuffixOr(int &base, int &suffix, int suffixDefault, int baseUnknown, int suffixUnknown)
{
    const std::optional<QStringView> slot = take();
    if (!slot)
        return;

    const qsizetype caret = slot->indexOf(u'^');
    const QStringView first = caret < 0 ? *slot : slot->first(caret);
    const QStringView second = caret < 0 ? QStringView() : slot->sliced(caret + 1);
    if (!parseWireInt(first, base))
        base = baseUnknown;
    if (second.isEmpty())
        suffix = suffixDefault;
    else if (!parseWireInt(second, suffix))
        suffix = suffixUnknown;
}

void TextReader::rest(QStringList &out)
{
    while (const std::optional<QStringView> slot = take())
        out.append(unescapeFanta(*slot));
}

void TextReader::rest(QList<int> &out, QLatin1StringView name)
{
    restWith(out, [&](QStringView slot, int &item) {
        if (parseWireInt(slot, item))
            return true;
        failField(name, notANumber(slot));
        return false;
    });
}

void TextReader::joined(QStringList &out, QChar separator)
{
    const std::optional<QStringView> slot = take();
    if (!slot || slot->isEmpty())
        return;
    TextReader parts(*slot, separator);
    parts.rest(out);
}

} // namespace ao2::detail
