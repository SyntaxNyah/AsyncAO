#include "courtroom/serverfeatures.h"

#include <QByteArray>

namespace ao::courtroom {

ServerFeatures::ServerFeatures(const std::vector<std::string> &names)
{
    // Servers differ in how they write them.
    for (const std::string &name : names) {
        m_names.insert(QByteArray::fromStdString(name).trimmed().toLower().toStdString());
    }
}

} // namespace ao::courtroom
