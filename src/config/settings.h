// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "network/proxy.h"
#include "values/check.h"
#include "values/delayedsaver.h"

#include <QHash>
#include <QObject>
#include <QSettings>
#include <QVariantMap>

#include <algorithm>
#include <array>
#include <concepts>
#include <type_traits>

namespace ao::config {

// What the player can change, kept in a JSON file. There is one of it, and only the GUI thread uses it; whatever runs
// on another thread is handed the values it needs.
class Settings : public QObject
{
    Q_OBJECT

public:
    // One setting, read by calling it.
    template<typename T> class Setting
    {
    public:
        Setting(Settings *owner, const QString &key, const T &defaultValue, const values::Check &check = {})
            : m_owner(owner), m_key(key)
        {
            owner->declare(key, {.defaultValue = QVariant::fromValue(defaultValue), .check = check});
        }

        [[nodiscard]] T operator()() const { return m_owner->value(m_key).template value<T>(); }

        // The type has to be exactly that of the setting.
        template<typename Value>
            requires std::same_as<T, std::remove_cvref_t<Value>>
        void set(const Value &value)
        {
            m_owner->setValue(m_key, QVariant::fromValue(value));
        }

        [[nodiscard]] const QString &key() const { return m_key; }

    private:
        Settings *m_owner;
        QString m_key;
    };

    // For the size of the interface, in percent.
    static constexpr int usualTextSize = 100;
    // The sides of a video, in pixels. More than the largest is not in H.264.
    static constexpr int smallestVideo = 64;
    static constexpr int largestVideo = 4096;
    // Those that films and players know. The sound of one picture is a whole number of samples with each of them.
    static constexpr std::array videoRates{15, 24, 30, 60};
    static constexpr int usualVideoRate = 30;

    // Reads the file at once, because the first window already depends on it.
    explicit Settings(const QString &file, QObject *parent = nullptr);
    Q_DISABLE_COPY_MOVE(Settings)
    // Waits until everything is saved.
    ~Settings() override;

    // By key, as in QSettings. The value is always usable: where the file has none, it is the default.
    [[nodiscard]] QVariant value(const QString &key) const;
    // Does nothing but warn when the setting cannot have the value.
    void setValue(const QString &key, const QVariant &value);

    [[nodiscard]] QStringList keys() const { return m_declarations.keys(); }

Q_SIGNALS:
    void valueChanged(const QString &key);

private:
    struct Declaration
    {
        // Also says which type the setting has.
        QVariant defaultValue;
        values::Check check;
    };

    // QSettings would write the file on the thread that changes a value.
    class Store : public QSettings
    {
    public:
        using QSettings::QSettings;

    protected:
        bool event(QEvent *event) override;
    };

    void declare(const QString &key, const Declaration &declaration);

    static constexpr int usualVolume = 50;
    static constexpr int fullVolume = 100;
    // As in AO2-Client.
    static constexpr int usualBackgroundVolume = 50;
    // Those of AO2-Client.
    static constexpr int usualLetterTime = 40;
    static constexpr int longestLetterTime = 500;
    static constexpr int usualLettersPerBlip = 2;
    static constexpr int mostLettersPerBlip = 100;
    static constexpr int usualTextStay = 200;
    static constexpr int longestTextStay = 10000;
    static constexpr int smallestText = 75;
    static constexpr int largestText = 200;
    static constexpr int usualLogLength = 200;
    static constexpr int usualVideoWidth = 1440;
    static constexpr int usualVideoHeight = 1080;
    static constexpr int shortestLog = 50;
    static constexpr int longestLog = 2000;

    Store m_store;
    QHash<QString, Declaration> m_declarations;
    values::DelayedSaver m_saver;

public:
    // Below the rest, because each of them registers itself in it.
    Setting<network::ProxyMode> proxyMode{this, QStringLiteral("network/proxy/mode"), network::ProxyMode::System};
    Setting<QString> proxyAddress{this, QStringLiteral("network/proxy/address"), QString()};
    Setting<QString> proxyUser{this, QStringLiteral("network/proxy/user"), QString()};
    Setting<QString> proxyBypass{this, QStringLiteral("network/proxy/bypass"), QString()};
    // Whether a lost connection is made again.
    Setting<bool> reconnects{this, QStringLiteral("network/reconnects"), true};
    // The name over the player's messages; empty for the character's own.
    Setting<QString> showname{this, QStringLiteral("chat/showname"), QString()};
    // How the player's character looks, and what the letters of their messages do, as the MEX packet says it.
    Setting<QString> look{this, QStringLiteral("chat/look"), QString()};
    Setting<QString> letterEffect{this, QStringLiteral("chat/letterEffect"), QString()};
    // Whether the styles of others show, which the MEX packet brings.
    Setting<bool> showsStyles{this, QStringLiteral("chat/styles"), true};
    // Shaking, flashes and pictures over the scene, what characters do on single frames, and slides between positions.
    Setting<bool> shakes{this, QStringLiteral("chat/shakes"), true};
    Setting<bool> effects{this, QStringLiteral("chat/effects"), true};
    Setting<bool> frameEffects{this, QStringLiteral("chat/frameEffects"), true};
    Setting<bool> slides{this, QStringLiteral("chat/slides"), true};
    // The chatboxes that characters bring.
    Setting<bool> ownChatboxes{this, QStringLiteral("chat/ownChatboxes"), true};
    // Members of a pair group who comment while another one speaks; and every group like that, whatever the server
    // says.
    Setting<bool> comments{this, QStringLiteral("chat/comments"), true};
    Setting<bool> showsGroupsAsCommentary{this, QStringLiteral("chat/groupsAsCommentary"), false};
    // Pictures over the chatbox for whoever speaks.
    Setting<bool> stickers{this, QStringLiteral("chat/stickers"), true};
    // "smooth" or "pixel", for pictures whose files do not say it; empty to go by their size.
    Setting<QString> usualScaling{this, QStringLiteral("chat/scaling"), QString()};
    // The player's own "Objection!" also ends the music.
    Setting<bool> objectionStopsMusic{this, QStringLiteral("chat/objectionStopsMusic"), false};
    // Lists of songs by the name of the server.
    Setting<QVariantMap> favoriteSongs{this, QStringLiteral("music/favorites"), QVariantMap()};
    // Whether the sound that the player chose for their messages is also heard without a preanimation, and whether it
    // stays for the messages after that.
    Setting<bool> soundWithoutPreanimation{this, QStringLiteral("chat/soundWithoutPreanimation"), false};
    Setting<bool> keepsSound{this, QStringLiteral("chat/keepsSound"), true};
    // Whether the emote under the mouse is shown large.
    Setting<bool> showsEmotePreview{this, QStringLiteral("chat/emotePreview"), true};
    // Help while the player writes a command, and the commands they have starred.
    Setting<bool> commandHints{this, QStringLiteral("chat/commandHints"), true};
    Setting<QStringList> favoriteCommands{this, QStringLiteral("commands/favorites"), QStringList()};
    // Of everything, in percent.
    Setting<int> interfaceSize{this, QStringLiteral("text/interfaceSize"), usualTextSize,
                               values::inRange(smallestText, largestText)};
    // Words that call the player when somebody says them, with commas between them.
    Setting<QString> callwords{this, QStringLiteral("alerts/words"), QString()};
    // Whether that shows on the desktop, while the player does something else.
    Setting<bool> showsNotifications{this, QStringLiteral("alerts/notifications"), true};
    Setting<bool> moderatorCalls{this, QStringLiteral("alerts/moderatorCalls"), true};
    // Sounds of the server.
    Setting<QString> callwordSound{this, QStringLiteral("alerts/wordSound"), QStringLiteral("sfx-gallery")};
    Setting<QString> moderatorCallSound{this, QStringLiteral("alerts/moderatorCallSound"),
                                        QStringLiteral("sfx-gallery")};
    // In milliseconds: for one letter, and before the next message, where 0 lets messages interrupt each other.
    Setting<int> letterTime{this, QStringLiteral("chat/letterTime"), usualLetterTime,
                            values::inRange(0, longestLetterTime)};
    Setting<int> textStay{this, QStringLiteral("chat/textStay"), usualTextStay, values::inRange(0, longestTextStay)};
    // 0 for a single one at the start of a message.
    Setting<int> lettersPerBlip{this, QStringLiteral("audio/lettersPerBlip"), usualLettersPerBlip,
                                values::inRange(0, mostLettersPerBlip)};
    Setting<bool> hasBlipsOnSpaces{this, QStringLiteral("audio/blipsOnSpaces"), false};
    // Whether others show the names they have chosen, or those of their characters.
    Setting<bool> showsShownames{this, QStringLiteral("chat/shownames"), true};
    // The main window: x, y, width and height, when it is not maximised.
    Setting<QVariantMap> windowPlace{this, QStringLiteral("window/place"), QVariantMap()};
    Setting<bool> windowIsMaximized{this, QStringLiteral("window/maximized"), false};
    // The logs of both chats: how many lines they keep, whether each has its time and in which format, whether the
    // newest line is at the top, and whether they are saved to files.
    Setting<int> logLength{this, QStringLiteral("log/length"), usualLogLength,
                           values::inRange(shortestLog, longestLog)};
    Setting<bool> logTimes{this, QStringLiteral("log/times"), false};
    Setting<QString> logTimeFormat{this, QStringLiteral("log/timeFormat"), QStringLiteral("HH:mm:ss")};
    Setting<bool> logNewestFirst{this, QStringLiteral("log/newestFirst"), false};
    Setting<bool> savesLogs{this, QStringLiteral("log/saves"), true};
    // Whether visits are recorded, so that they can be played again.
    Setting<bool> savesDemos{this, QStringLiteral("log/savesDemos"), true};
    // Whether a demo leaves out the time in which nothing happens.
    Setting<bool> demoSkipsPauses{this, QStringLiteral("demo/skipsPauses"), false};
    // Where the files of demos are that do not say it.
    Setting<QString> demoAssets{this, QStringLiteral("demo/assets"), QString()};
    // How large videos of demos are.
    Setting<int> videoWidth{this, QStringLiteral("demo/videoWidth"), usualVideoWidth,
                            values::inRange(smallestVideo, largestVideo)};
    Setting<int> videoHeight{this, QStringLiteral("demo/videoHeight"), usualVideoHeight,
                             values::inRange(smallestVideo, largestVideo)};
    // Pictures in a second.
    Setting<int> videoRate{this,
                           QStringLiteral("demo/videoRate"),
                           usualVideoRate,
                           {.smallest = {}, .largest = {}, .accepts = [](const QVariant &rate) {
                                return std::ranges::contains(videoRates, rate.toInt());
                            }}};
    Setting<bool> videoHasSound{this, QStringLiteral("demo/videoHasSound"), true};
    // The name in the out-of-character chat.
    Setting<QString> oocName{this, QStringLiteral("chat/oocName"), QString()};
    // In percent, as in AO2-Client. Shouts and ambience belong to the sounds.
    // Of everything; the others are parts of it.
    Setting<int> masterVolume{this, QStringLiteral("audio/master"), fullVolume, values::inRange(0, fullVolume)};
    // While the player does something else: how much of the volume is left.
    Setting<int> backgroundVolume{this, QStringLiteral("audio/background"), usualBackgroundVolume,
                                  values::inRange(0, fullVolume)};
    Setting<int> musicVolume{this, QStringLiteral("audio/music"), usualVolume, values::inRange(0, fullVolume)};
    Setting<int> soundVolume{this, QStringLiteral("audio/sounds"), usualVolume, values::inRange(0, fullVolume)};
    Setting<int> blipVolume{this, QStringLiteral("audio/blips"), usualVolume, values::inRange(0, fullVolume)};
    // The id that the system has for it; empty for the one the system uses.
    Setting<QString> audioDevice{this, QStringLiteral("audio/device"), QString()};
    // Off, because it tells others what the player does. The rest is what it tells.
    Setting<bool> discordPresence{this, QStringLiteral("discord/presence"), false};
    Setting<bool> discordServer{this, QStringLiteral("discord/server"), true};
    Setting<bool> discordCharacter{this, QStringLiteral("discord/character"), true};
    Setting<bool> discordShowname{this, QStringLiteral("discord/showname"), true};
    Setting<bool> discordArea{this, QStringLiteral("discord/area"), false};
    // Where pictures and sounds are searched for. The folders and zip packs are the player's own.
    // More addresses for the files of a server, by the address that it gives itself.
    Setting<QVariantMap> extraHosts{this, QStringLiteral("media/extraHosts"), QVariantMap()};
    Setting<QStringList> mediaFolders{this, QStringLiteral("media/folders"), QStringList()};
    Setting<bool> mediaUsesFolders{this, QStringLiteral("media/useFolders"), true};
    Setting<bool> mediaUsesPackages{this, QStringLiteral("media/usePackages"), true};
    Setting<bool> mediaUsesWeb{this, QStringLiteral("media/useWeb"), true};
    // The part of the settings that the player had open last. The theme names them.
    // Each with its keys and steps (app/hotkeys.cpp).
    Setting<QVariantList> hotkeys{this, QStringLiteral("hotkeys"), QVariantList()};
    Setting<QString> settingsTab{this, QStringLiteral("settings/tab"), QStringLiteral("general")};
    // Which theme, as app::Themes names them, and which of its subthemes; empty to leave that to the server.
    Setting<QString> themeName{this, QStringLiteral("theme/name"), QStringLiteral("default")};
    Setting<QString> themeSubtheme{this, QStringLiteral("theme/subtheme"), QString()};
    // The names of the themes in which the mouse gives nothing another size or place.
    Setting<QStringList> lockedLayouts{this, QStringLiteral("theme/lockedLayouts"), QStringList()};
    // Where the list of public servers comes from instead of the usual places; empty for those.
    Setting<QString> serverListAddress{this, QStringLiteral("servers/listAddress"), QString()};
    // The servers with a remembered login, without the login itself. Read and written by app::Accounts.
    Setting<QVariantList> accounts{this, QStringLiteral("accounts/servers"), QVariantList()};
    // Read and written by app::SavedServers.
    Setting<QVariantList> savedServers{this, QStringLiteral("servers/saved"), QVariantList()};
    Setting<QVariantList> serverVisits{this, QStringLiteral("servers/visits"), QVariantList()};
    Setting<bool> updatesCheck{this, QStringLiteral("updates/check"), true};
    Setting<bool> updatesPrereleases{this, QStringLiteral("updates/prereleases"), false};
    // The pre-release that turned updatesPrereleases on, so that it does so only once.
    Setting<QString> updatesTickedFor{this, QStringLiteral("updates/tickedFor"), QString()};
};

} // namespace ao::config
