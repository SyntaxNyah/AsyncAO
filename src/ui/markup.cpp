// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/markup.h"

#include <QHash>
#include <QSet>

#include <iterator>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

bool isVoidTag(const QString &tag)
{
    static const QSet<QString> tags{u"img"_s, u"input"_s, u"link"_s, u"meta"_s};
    return tags.contains(tag);
}

QString withoutEntities(QString text)
{
    text.replace(u"&lt;"_s, u"<"_s);
    text.replace(u"&gt;"_s, u">"_s);
    text.replace(u"&quot;"_s, u"\""_s);
    text.replace(u"&nbsp;"_s, QString(QChar::Nbsp));
    text.replace(u"&amp;"_s, u"&"_s);
    return text;
}

class Parser
{
public:
    Parser(QString file, QString source) : m_file(std::move(file)), m_source(std::move(source)) { }

    std::expected<std::unique_ptr<Element>, LoadError> parse()
    {
        auto root = std::make_unique<Element>();
        m_current = root.get();
        while (m_position < m_source.size()) {
            const bool read = m_source.at(m_position) == u'<' ? readTag() : readText();
            if (!read) {
                return std::unexpected(LoadError{.file = m_file, .line = line(), .message = m_error});
            }
        }
        if (m_current != root.get()) {
            const QString message = u"<%1> is never closed"_s.arg(m_current->tag);
            return std::unexpected(LoadError{.file = m_file, .line = line(), .message = message});
        }
        return root;
    }

private:
    [[nodiscard]] int line() const
    {
        return 1 + static_cast<int>(QStringView(m_source).first(m_position).count(u'\n'));
    }

    bool fail(const QString &message)
    {
        m_error = message;
        return false;
    }

    [[nodiscard]] bool isAt(QStringView text) const
    {
        return QStringView(m_source).sliced(m_position).startsWith(text);
    }

    bool skipPast(const QString &end)
    {
        const auto found = m_source.indexOf(end, m_position);
        if (found < 0) {
            return fail(u"missing %1"_s.arg(end));
        }
        m_position = found + end.size();
        return true;
    }

    void skipSpace()
    {
        while (m_position < m_source.size() && m_source.at(m_position).isSpace()) {
            ++m_position;
        }
    }

    // Attributes can have a dot, as in class.taken=.
    QString readName(bool canHaveDot = false)
    {
        const auto start = m_position;
        while (m_position < m_source.size()) {
            const QChar c = m_source.at(m_position);
            const bool isDot = canHaveDot && c == u'.';
            if (!c.isLetterOrNumber() && c != u'-' && c != u'_' && !isDot) {
                break;
            }
            ++m_position;
        }
        return m_source.sliced(start, m_position - start);
    }

    bool readText()
    {
        const auto end = m_source.indexOf(u'<', m_position);
        const auto stop = end < 0 ? m_source.size() : end;
        const QString written = m_source.sliced(m_position, stop - m_position);
        const QString text = written.simplified();
        m_position = stop;
        if (text.isEmpty()) {
            m_isAfterSpace = m_isAfterSpace || !written.isEmpty();
        } else {
            addText(withoutEntities(text), withoutEntities(written));
        }
        return true;
    }

    // A <br> is part of the text, so that a text with one is still a single text.
    void addText(const QString &text, const QString &written)
    {
        Element *before = m_current->children.empty() ? nullptr : m_current->children.back().get();
        const bool isAfterSpace = std::exchange(m_isAfterSpace, false);
        if (before != nullptr && before->isText()) {
            before->text += text;
            before->asWritten += written;
            return;
        }
        auto element = std::make_unique<Element>();
        element->text = text;
        element->asWritten = written;
        element->followsSpace = isAfterSpace;
        m_current->append(std::move(element));
    }

    bool readTag()
    {
        if (isAt(u"<!--")) {
            return skipPast(u"-->"_s);
        }
        if (isAt(u"<!")) {
            return skipPast(u">"_s);
        }
        if (isAt(u"</")) {
            return readClosingTag();
        }

        auto element = std::make_unique<Element>();
        element->line = line();
        ++m_position;
        element->tag = readName();
        if (element->tag.isEmpty()) {
            return fail(u"a tag has no name"_s);
        }
        if (!readAttributes(*element)) {
            return false;
        }
        if (element->tag == u"br") {
            const QString lineBreak(QChar::LineSeparator);
            addText(lineBreak, lineBreak);
            return true;
        }
        element->followsSpace = std::exchange(m_isAfterSpace, false);
        Element &added = m_current->append(std::move(element));
        if (!isVoidTag(added.tag)) {
            m_current = &added;
            ++m_depth;
        }
        if (m_depth > deepestElement) {
            return fail(u"elements are nested more than %1 deep"_s.arg(deepestElement));
        }
        return true;
    }

    bool readClosingTag()
    {
        m_position += QStringView(u"</").size();
        const QString tag = readName();
        if (m_current->parent == nullptr || tag != m_current->tag) {
            return fail(u"</%1> closes nothing"_s.arg(tag));
        }
        m_current->endsInSpace = std::exchange(m_isAfterSpace, false) && !m_current->children.empty();
        m_current = m_current->parent;
        --m_depth;
        return skipPast(u">"_s);
    }

    bool readAttributes(Element &element)
    {
        while (true) {
            skipSpace();
            if (isAt(u">")) {
                ++m_position;
                return true;
            }
            const QString name = readName(true);
            if (name.isEmpty() || !isAt(u"=\"")) {
                return fail(u"<%1> has an attribute that cannot be read"_s.arg(element.tag));
            }
            m_position += QStringView(u"=\"").size();
            const auto start = m_position;
            if (!skipPast(u"\""_s)) {
                return false;
            }
            const QString value = withoutEntities(m_source.sliced(start, m_position - start - 1));
            if (name == u"id") {
                element.id = value;
            } else if (name == u"class") {
                element.classes = value.split(u' ', Qt::SkipEmptyParts);
            } else {
                element.attributes.insert(name, value);
            }
        }
    }

    QString m_file;
    QString m_source;
    qsizetype m_position = 0;
    Element *m_current = nullptr;
    int m_depth = 0;
    // Nothing but spaces came since the last tag.
    bool m_isAfterSpace = false;
    QString m_error;
};

} // namespace

QString optionValue(const Element &option)
{
    return option.attributes.value(u"value"_s, option.children.empty() ? QString() : option.children.front()->text);
}

Element &Element::append(std::unique_ptr<Element> child)
{
    return insert(children.size(), std::move(child));
}

Element &Element::insert(std::size_t index, std::unique_ptr<Element> child)
{
    child->parent = this;
    child->m_positionRevision = 0;
    ++m_childrenRevision;
    return **children.insert(children.begin() + static_cast<std::ptrdiff_t>(index), std::move(child));
}

void Element::insert(std::size_t index, std::vector<std::unique_ptr<Element>> added)
{
    ++m_childrenRevision;
    for (const auto &child : added) {
        child->parent = this;
        child->m_positionRevision = 0;
    }
    children.insert(children.begin() + static_cast<std::ptrdiff_t>(index), std::make_move_iterator(added.begin()),
                    std::make_move_iterator(added.end()));
}

std::vector<std::unique_ptr<Element>> Element::takeChildren(const std::vector<std::size_t> &indexes)
{
    ++m_childrenRevision;
    std::vector<std::unique_ptr<Element>> taken;
    taken.reserve(indexes.size());
    for (const std::size_t index : indexes) {
        taken.push_back(std::move(children.at(index)));
    }
    std::erase(children, nullptr);
    return taken;
}

const SiblingPosition &Element::siblingPosition() const
{
    if (m_positionRevision != parent->m_childrenRevision) {
        QHash<QString, int> typeCounts;
        int count = 0;
        const Element *previous = nullptr;
        for (const auto &sibling : parent->children) {
            if (!sibling->isText()) {
                sibling->m_position.index = ++count;
                sibling->m_position.ofType = ++typeCounts[sibling->tag];
                sibling->m_position.previous = std::exchange(previous, sibling.get());
            }
        }
        for (const auto &sibling : parent->children) {
            if (!sibling->isText()) {
                sibling->m_position.fromEnd = count - sibling->m_position.index + 1;
                sibling->m_position.ofTypeFromEnd = typeCounts.value(sibling->tag) - sibling->m_position.ofType + 1;
                sibling->m_positionRevision = parent->m_childrenRevision;
            }
        }
    }
    return m_position;
}

std::expected<std::unique_ptr<Element>, LoadError> parseMarkup(const QString &file, const QString &source)
{
    return Parser(file, source).parse();
}

} // namespace ao::ui
