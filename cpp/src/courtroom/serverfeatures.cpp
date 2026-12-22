#include "courtroom/serverfeatures.h"

#include <QByteArray>

namespace ao::courtroom {

ServerFeatures::ServerFeatures(const std::vector<std::string> &names)
{
    // Servers differ in how they write them.
    m_names.reserve(names.size());
    for (const std::string &name : names) {
        m_names.push_back(QByteArray::fromStdString(name).trimmed().toLower().toStdString());
    }
}

} // namespace ao::courtroom
