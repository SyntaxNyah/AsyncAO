#pragma once

#include <QStringView>
#include <QUrl>

namespace ao::values {

// Whether a text begins like a web address: "http://" or "https://".
[[nodiscard]] bool isWebAddress(QStringView text);

// Whether it leads to something on the web, and not to a file or a program.
[[nodiscard]] bool isWebPage(const QUrl &address);

} // namespace ao::values
