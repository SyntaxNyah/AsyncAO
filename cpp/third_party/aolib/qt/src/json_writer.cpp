#include "json_writer.h"

#include <QJsonArray>

#include <algorithm>
#include <cmath>

namespace ao2::detail {

namespace {

constexpr int controlLimit = 0x20;
constexpr int hexBase = 16;
constexpr int hexWidth = 4;
// Doubles up to here print as whole numbers; every int and the whole numbers a double holds exactly.
constexpr double exactWholeLimit = 9007199254740992.0;

void appendString(QString &out, QStringView text)
{
    out += u'"';
    for (const QChar c : text) {
        switch (c.unicode()) {
        case u'"': out += QLatin1StringView("\\\""); break;
        case u'\\': out += QLatin1StringView("\\\\"); break;
        case u'\b': out += QLatin1StringView("\\b"); break;
        case u'\f': out += QLatin1StringView("\\f"); break;
        case u'\n': out += QLatin1StringView("\\n"); break;
        case u'\r': out += QLatin1StringView("\\r"); break;
        case u'\t': out += QLatin1StringView("\\t"); break;
        default:
            if (c.unicode() < controlLimit)
                out += QLatin1StringView("\\u") + QString::number(c.unicode(), hexBase).rightJustified(hexWidth, u'0');
            else
                out += c;
        }
    }
    out += u'"';
}

void appendString(QString &out, QLatin1StringView text)
{
    appendString(out, QString(text));
}

// Keys of a JSON object sorted like std::map<std::string> sorts them: by their UTF-8 bytes.
QList<QString> sortedKeys(const QJsonObject &object)
{
    QList<QString> keys = object.keys();
    std::ranges::sort(keys, [](const QString &a, const QString &b) { return a.toUtf8() < b.toUtf8(); });
    return keys;
}

} // namespace

JsonWriter::JsonWriter(QLatin1StringView header)
{
    m_keys.append(QLatin1StringView("$header"));
    m_text += QLatin1StringView("\"$header\":");
    appendString(m_text, header);
    m_first = false;
}

void JsonWriter::beginKey(QLatin1StringView key)
{
    m_keys.append(key);
    if (!m_first)
        m_text += u',';
    m_first = false;
    appendString(m_text, key);
    m_text += u':';
}

void JsonWriter::constant(QLatin1StringView key, QLatin1StringView value)
{
    beginKey(key);
    appendString(m_text, value);
}

QString JsonWriter::frame(const QJsonObject &extras)
{
    for (const QString &key : sortedKeys(extras)) {
        if (key.startsWith(u'$') || std::ranges::find(m_keys, key) != m_keys.end()) {
            fail(QLatin1StringView("extras key '") + key + QLatin1StringView("' collides with a field or a reserved name"));
            return {};
        }
        if (!m_first)
            m_text += u',';
        appendString(m_text, key);
        m_text += u':';
        put(extras.value(key));
    }
    return object();
}

void JsonWriter::put(const QString &value)
{
    appendString(m_text, value);
}

void JsonWriter::put(int value)
{
    m_text += QString::number(value);
}

void JsonWriter::put(bool value)
{
    m_text += value ? QLatin1StringView("true") : QLatin1StringView("false");
}

void JsonWriter::put(const QJsonValue &value)
{
    // The containers still open, so that nesting costs memory and not stack.
    struct Level
    {
        QJsonArray array;
        QJsonObject object;
        QList<QString> keys;
        qsizetype next = 0;
        bool isObject = false;
    };
    QList<Level> levels;

    const auto begin = [&](const QJsonValue &item) {
        switch (item.type()) {
        case QJsonValue::Null:
        case QJsonValue::Undefined:
            m_text += QLatin1StringView("null");
            break;
        case QJsonValue::Bool:
            put(item.toBool());
            break;
        case QJsonValue::Double: {
            const double number = item.toDouble();
            if (std::trunc(number) == number && std::fabs(number) < exactWholeLimit)
                m_text += QString::number(static_cast<qint64>(number));
            else
                m_text += QString::number(number, 'g', QLocale::FloatingPointShortest);
            break;
        }
        case QJsonValue::String:
            put(item.toString());
            break;
        case QJsonValue::Array:
            m_text += u'[';
            levels.append(Level{});
            levels.back().array = item.toArray();
            break;
        case QJsonValue::Object: {
            m_text += u'{';
            levels.append(Level{});
            Level &level = levels.back();
            level.object = item.toObject();
            level.keys = sortedKeys(level.object);
            level.isObject = true;
            break;
        }
        }
    };

    begin(value);
    while (!levels.isEmpty()) {
        Level &level = levels.back();
        const qsizetype count = level.isObject ? level.keys.size() : level.array.size();
        if (level.next == count) {
            m_text += level.isObject ? u'}' : u']';
            levels.removeLast();
            continue;
        }
        if (level.next > 0)
            m_text += u',';
        QJsonValue item;
        if (level.isObject) {
            const QString &key = level.keys[level.next];
            appendString(m_text, key);
            m_text += u':';
            item = level.object.value(key);
        } else {
            item = level.array.at(level.next);
        }
        ++level.next;
        begin(item);
    }
}

} // namespace ao2::detail
