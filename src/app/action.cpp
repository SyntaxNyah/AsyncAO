#include "app/action.h"

namespace ao::app {

Action parseAction(const QString &text)
{
    const qsizetype open = text.indexOf(u'(');
    if (open < 0 || !text.endsWith(u')')) {
        return {.name = text, .argument = {}};
    }
    return {.name = text.first(open), .argument = text.sliced(open + 1, text.size() - open - 2)};
}

} // namespace ao::app
