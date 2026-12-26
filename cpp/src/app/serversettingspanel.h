#pragma once

#include "app/courtroom.h"
#include "app/handlers.h"
#include "courtroom/serversettings.h"
#include "ui/screen.h"

#include <QHash>
#include <QList>
#include <QObject>
#include <QString>

#include <optional>

namespace ao::app {

// The settings of the server and of the area the player is in. A switch or a choice counts at once, anything that is
// written waits to be saved. Every change is a slash command, and it is done once the server sends the new value.
class ServerSettingsPanel : public QObject
{
    Q_OBJECT

public:
    ServerSettingsPanel(ui::Screen &screen, Courtroom &courtroom, QObject *page);
    Q_DISABLE_COPY_MOVE(ServerSettingsPanel)
    ~ServerSettingsPanel() override;

    // Adds what this part of the page shows.
    void addTo(ui::Model &model) const;

Q_SIGNALS:
    void changed();

private:
    // A setting and the page it is on. Both are only good until the server sends them again.
    struct Item
    {
        const courtroom::SettingPage *page = nullptr;
        const courtroom::ServerSetting *setting = nullptr;
        // For the theme: the places of the page and the setting.
        QString id;

        // Stays the same when the server sends its settings again.
        [[nodiscard]] QString key() const { return page->id + u'\n' + setting->name; }
        [[nodiscard]] QString section() const { return page->id + u'\n' + setting->group; }
    };
    // A change that was sent.
    struct Sent
    {
        enum class State {
            Waiting,
            Saved,
            // The server has not done it. What it said since is the reason.
            Refused,
        };
        int number = 0;
        QString before;
        QString written;
        // The last OOC line before it.
        int lineBefore = 0;
        State state = State::Waiting;
    };

    void handleInput();
    void onSettings();
    // What was written for an area does not count in the next one.
    void onArea();
    void update();
    void write(const QString &id, const QString &written);
    // False when the player cannot do that now.
    bool send(const Item &item, const QString &written);
    void save();
    void expire(const QString &key, int number, Sent::State from);

    [[nodiscard]] QList<Item> items() const;
    [[nodiscard]] std::optional<Item> itemOf(const QString &id) const;
    [[nodiscard]] QString writtenIn(const Item &item) const;
    [[nodiscard]] QString answerTo(const Sent &sent, const QString &name) const;
    // By their name; the first setting of each shows the same.
    using Sections = QHash<QString, ui::Model::Entry>;
    [[nodiscard]] static Sections sectionsOf(const QList<Item> &items);
    void listSections(const QList<Item> &items, const Sections &sections);
    void listItems(const QList<Item> &items, const Sections &sections);
    [[nodiscard]] ui::Model::Entry entryOf(const Item &item);

    ui::Screen &m_screen;
    Courtroom &m_courtroom;
    Handlers m_handlers{m_screen, this};
    QString m_search;
    QString m_section;
    QString m_area;
    // Written, but not saved.
    QHash<QString, QString> m_drafts;
    QHash<QString, Sent> m_sent;
    int m_lastSent = 0;
    // What addTo() adds.
    ui::Model m_shown;
};

} // namespace ao::app
