// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/userstyle.h"

#include "values/savefile.h"

#include <QFile>
#include <QLoggingCategory>
#include <QMap>
#include <QRegularExpression>

#include <utility>

namespace ao::app {

using namespace Qt::StringLiterals;

namespace {

Q_STATIC_LOGGING_CATEGORY(lcUserStyle, "ao.app.userstyle", QtInfoMsg)

constexpr QLatin1StringView blockStart{"/* Sizes that AsyncAO saves. It writes this part anew. */\n:root {\n"};
constexpr QLatin1StringView blockEnd{"}\n/* The end of what AsyncAO writes. */\n"};

void saveInto(const QString &path, const QHash<QString, QString> &changes)
{
    QString css;
    if (QFile file(path); file.exists()) {
        if (!file.open(QIODevice::ReadOnly)) {
            // What the player has written there must not be lost.
            qCWarning(lcUserStyle).noquote() << path << "cannot be read:" << file.errorString();
            return;
        }
        css = QString::fromUtf8(file.readAll());
    }
    const QByteArray text = withSavedVariables(css, changes).toUtf8();
    if (const auto saved = values::saveFile(path, text); !saved) {
        qCWarning(lcUserStyle).noquote() << path << "cannot be saved:" << saved.error();
    }
}

} // namespace

QString withSavedVariables(const QString &css, const QHash<QString, QString> &changes)
{
    // Whatever kind of line ends an editor has left there.
    QString text = css;
    text.replace(u"\r\n"_s, u"\n"_s);
    QMap<QString, QString> variables;
    const qsizetype start = text.indexOf(blockStart);
    const qsizetype end = start < 0 ? -1 : text.indexOf(blockEnd, start);
    if (end >= 0) {
        const qsizetype inside = start + blockStart.size();
        static const QRegularExpression declaration(uR"((--[\w-]+)\s*:\s*([^;{}]+);)"_s);
        for (const auto &match : declaration.globalMatch(text.sliced(inside, end - inside))) {
            variables.insert(match.captured(1), match.captured(2).trimmed());
        }
        text.remove(start, end + blockEnd.size() - start);
    }
    for (const auto &[name, value] : changes.asKeyValueRange()) {
        if (value.isEmpty()) {
            variables.remove(name);
        } else {
            variables.insert(name, value);
        }
    }
    if (variables.isEmpty()) {
        return text;
    }
    if (!text.isEmpty() && !text.endsWith(u'\n')) {
        text += u'\n';
    }
    text += blockStart;
    for (const auto &[name, value] : variables.asKeyValueRange()) {
        text += u"  %1: %2;\n"_s.arg(name, value);
    }
    return text + blockEnd;
}

UserStyle::UserStyle(QString file, QObject *parent)
    : QObject(parent), m_file(std::move(file)),
      m_saver([this] { return [file = m_file, changes = m_changes] { saveInto(file, changes); }; })
{
}

UserStyle::~UserStyle() = default;

void UserStyle::setVariable(const QString &name, const QString &value)
{
    if (const auto found = m_changes.constFind(name); found != m_changes.cend() && *found == value) {
        return;
    }
    m_changes.insert(name, value);
    m_saver.schedule();
    Q_EMIT changed();
}

} // namespace ao::app

#include "moc_userstyle.cpp"
