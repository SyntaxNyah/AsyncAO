#pragma once

#include <QString>

namespace ao::ui {

struct LoadError
{
    QString file;
    int line = 0;
    QString message;
};

} // namespace ao::ui
