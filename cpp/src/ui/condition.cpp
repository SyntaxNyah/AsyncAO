#include "ui/condition.h"

#include <QRegularExpression>
#include <QStringList>

#include <optional>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

class ConditionReader
{
public:
    using ValueOf = std::function<QString(const QString &name)>;

    // Both have to outlive the reader.
    ConditionReader(const QStringList &pieces, const ValueOf &valueOf) : m_valueOf(valueOf), m_pieces(pieces) { }
    ~ConditionReader() = default;
    Q_DISABLE_COPY_MOVE(ConditionReader)

    // Nothing when the pieces make no condition.
    std::optional<bool> read()
    {
        const bool result = m_pieces.isEmpty() || readEither();
        return m_isBroken || m_position != m_pieces.size() ? std::nullopt : std::optional(result);
    }

private:
    bool take(QStringView piece)
    {
        const bool isNext = m_position < m_pieces.size() && m_pieces.at(m_position) == piece;
        m_position += isNext ? 1 : 0;
        return isNext;
    }

    // Both sides are always read, so that a mistake on the second one shows as well.
    bool readEither()
    {
        bool result = readBoth();
        while (take(u"||")) {
            const bool next = readBoth();
            result = result || next;
        }
        return result;
    }

    bool readBoth()
    {
        bool result = readOne();
        while (take(u"&&")) {
            const bool next = readOne();
            result = result && next;
        }
        return result;
    }

    bool readOne()
    {
        // Every "!" and "(" is read by a call inside the one before it, and the stack has an end.
        constexpr int deepestNesting = 100;
        if (m_nesting == deepestNesting) {
            m_isBroken = true;
            return false;
        }
        ++m_nesting;
        bool result = false;
        if (take(u"!")) {
            result = !readOne();
        } else if (take(u"(")) {
            result = readEither();
            m_isBroken = m_isBroken || !take(u")");
        } else {
            result = readComparison();
        }
        --m_nesting;
        return result;
    }

    bool readComparison()
    {
        const QString value = m_valueOf(readPiece(false));
        if (take(u"==")) {
            return value == readPiece(true);
        }
        if (take(u"!=")) {
            return value != readPiece(true);
        }
        return isTrue(value);
    }

    // A name, or a text or number to compare with.
    QString readPiece(bool isLiteral)
    {
        const QString piece = m_position < m_pieces.size() ? m_pieces.at(m_position) : QString();
        const bool isText = piece.startsWith(u'\'');
        const bool isNumber = !piece.isEmpty() && (piece.front().isDigit() || piece.front() == u'-');
        const bool isName = !piece.isEmpty() && (piece.front().isLetter() || piece.front() == u'_');
        if (isLiteral ? !(isText || isNumber) : !isName) {
            m_isBroken = true;
            return {};
        }
        ++m_position;
        return isText ? piece.sliced(1, piece.size() - 2) : piece;
    }

    const ValueOf &m_valueOf;
    const QStringList &m_pieces;
    qsizetype m_position = 0;
    int m_nesting = 0;
    bool m_isBroken = false;
};

} // namespace

bool isTrue(const QString &value)
{
    return !value.isEmpty() && value != u"false";
}

QString flag(bool isOn)
{
    return isOn ? u"true"_s : QString();
}

std::expected<Condition, QString> Condition::read(const QString &text)
{
    static const QRegularExpression piece(u"\\s*('[^']*'|&&|\\|\\||==|!=|!|\\(|\\)|-?[0-9]+(?![A-Za-z0-9_.])"
                                          "|[A-Za-z_][A-Za-z0-9_.]*)"_s);
    Condition condition;
    qsizetype end = 0;
    for (const QRegularExpressionMatch &match : piece.globalMatch(text)) {
        if (match.capturedStart() != end) {
            break;
        }
        condition.m_pieces.append(match.captured(1));
        end = match.capturedEnd();
    }
    const ConditionReader::ValueOf nothing = [](const QString & /*name*/) { return QString(); };
    const bool isWhole = QStringView(text).sliced(end).trimmed().isEmpty();
    if (!isWhole || !ConditionReader(condition.m_pieces, nothing).read()) {
        return std::unexpected(u"the condition %1 cannot be read"_s.arg(text));
    }
    return condition;
}

bool Condition::holds(const std::function<QString(const QString &name)> &valueOf) const
{
    return ConditionReader(m_pieces, valueOf).read().value_or(false);
}

} // namespace ao::ui
