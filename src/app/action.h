#pragma once

#include <QString>

namespace ao::app {

// What a page asks for with on-click or on-submit, such as "open(settings)": the name and what stands in the brackets.
struct Action
{
    QString name;
    QString argument;
};

[[nodiscard]] Action parseAction(const QString &text);

} // namespace ao::app
