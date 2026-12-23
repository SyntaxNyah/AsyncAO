#pragma once

#include "ui/condition.h"
#include "ui/loaderror.h"
#include "ui/state.h"

#include <QHash>
#include <QString>
#include <QStringList>

#include <expected>
#include <memory>
#include <optional>
#include <vector>

namespace ao::ui {

// One element of a theme's markup, or a piece of text when the tag is empty.
struct Element
{
    QString tag;
    QString id;
    QStringList classes;
    QHash<QString, QString> attributes;
    // The if= attribute, read once the theme is loaded.
    std::optional<Condition> condition;
    QString text;
    int line = 0;
    // Changes while the element is on screen.
    States states;
    // What it was filled in from, to find it again when the values have changed.
    const Element *source = nullptr;
    Element *parent = nullptr;
    std::vector<std::unique_ptr<Element>> children;

    [[nodiscard]] bool isText() const { return tag.isEmpty(); }
    Element &append(std::unique_ptr<Element> child);
    Element &insert(std::size_t index, std::unique_ptr<Element> child);
};

// Everything that works through elements calls itself for those inside, and the stack has an end.
constexpr int deepestElement = 100;

// The result is an element without a tag name that holds everything in the file.
[[nodiscard]] std::expected<std::unique_ptr<Element>, LoadError> parseMarkup(const QString &file,
                                                                             const QString &source);

} // namespace ao::ui
