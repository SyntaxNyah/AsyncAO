#include "ui/condition.h"

#include <QRegularExpression>
#include <QStringList>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

class ConditionReader
{
public:
    ConditionReader(const QString &text, std::function<QString(const QString &name)> valueOf)
        : m_valueOf(std::move(valueOf))
    {
        static const QRegularExpression piece(u"\\s*('[^']*'|&&|\\|\\||==|!=|!|\\(|\\)|-?[0-9]+(?![a-z0-9_.])"
                                              "|[a-z_][a-z0-9_.]*)"_s);
        qsizetype read = 0;
        auto matchs = piece.globalMatch(text);
        while (matchs.hasNext()) {
            const QRegularExpressionMatch match = matchs.next();
            if (match.capturedStart() != read) {
                break;
            }
            m_pieces.append(match.captured(1));
            read = match.capturedEnd();
        }
        m_isBroken = !QStringView(text).sliced(read).trimmed().isEmpty();
    }

    std::expected<bool, QString> read(const QString &text)
    {
        const bool result = m_pieces.isEmpty() || readEither();
        if (m_isBroken || m_position != m_pieces.size()) {
            return std::unexpected(u"the condition %1 cannot be read"_s.arg(text));
        }
        return result;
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
        const QString piece = m_pieces.value(m_position);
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

    std::function<QString(const QString &name)> m_valueOf;
    QStringList m_pieces;
    qsizetype m_position = 0;
    int m_nesting = 0;
    bool m_isBroken = false;
};

} // namespace

bool isTrue(const QString &value)
{
    return !value.isEmpty() && value != u"false";
}

std::expected<bool, QString> evaluate(const QString &condition,
                                      const std::function<QString(const QString &name)> &valueOf)
{
    return ConditionReader(condition, valueOf).read(condition);
}

} // namespace ao::ui
