#include "text_writer.h"

namespace ao2::detail {

namespace {

constexpr QChar slotSeparator = u'#';

} // namespace

TextWriter::TextWriter(QLatin1StringView header)
    : m_text(header)
    , m_separator(slotSeparator)
    , m_first(false)
{
}

TextWriter::TextWriter(QChar separator)
    : m_separator(separator)
    , m_first(true)
{
}

QString TextWriter::frame() const
{
    return m_text + QLatin1StringView("#%");
}

void TextWriter::beginSlot()
{
    if (!m_first)
        m_text += m_separator;
    m_first = false;
}

void TextWriter::appendText(QStringView text)
{
    beginSlot();
    appendEscaped(m_text, text);
}

void TextWriter::string(const QString &value)
{
    // A separator of an object or list must not appear in its text: escaping leaves it alone.
    if (m_separator != slotSeparator && m_separator != u'&' && value.contains(m_separator))
        return fail(QLatin1StringView("text contains the separator '") + QString(m_separator) + QLatin1Char('\''));
    appendText(value);
}

void TextWriter::string(const std::optional<QString> &value, bool laterSet)
{
    if (value)
        string(*value);
    else if (laterSet)
        string(QString());
}

void TextWriter::boolean(const std::optional<bool> &value)
{
    if (value)
        boolean(*value);
}

void TextWriter::constant(QLatin1StringView value)
{
    beginSlot();
    m_text += value;
}

void TextWriter::integer(int value)
{
    beginSlot();
    m_text += QString::number(value);
}

void TextWriter::boolean(bool value)
{
    constant(value ? QLatin1StringView("1") : QLatin1StringView("0"));
}

void TextWriter::numberWithSuffix(int base, int suffix, int baseDefault, int suffixDefault)
{
    integer(base);
    if (base != baseDefault && suffix != suffixDefault)
        m_text += QLatin1Char('^') + QString::number(suffix);
}

void TextWriter::rest(const QStringList &values)
{
    for (const QString &value : values)
        string(value);
}

void TextWriter::rest(const QList<int> &values)
{
    for (const int value : values)
        integer(value);
}

void TextWriter::joined(const QStringList &values, QChar separator, QLatin1StringView name)
{
    TextWriter parts(separator);
    parts.rest(values);
    absorb(parts, name);
    beginSlot();
    m_text += parts.text();
}

} // namespace ao2::detail
