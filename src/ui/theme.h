// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include "images/animation.h"
#include "ui/fonts.h"
#include "ui/loaderror.h"
#include "ui/markup.h"
#include "ui/stylesheet.h"

#include <QHash>
#include <QImage>
#include <QList>
#include <QSize>
#include <QString>
#include <QStringList>

#include <expected>
#include <memory>
#include <optional>

namespace ao::ui {

// Another look that a theme brings along. The name is that of its folder.
struct Subtheme
{
    QString name;
    QString title;
    // Inside the theme's folder.
    QString folder;
};

// Where a panel of the courtroom is.
enum class PanelPlace {
    Tab,
    Window,
    // Over the stage.
    Over,
    Closed,
};

// A panel that the theme has. What is in it is up to its screens.
struct PanelInfo
{
    QString name;
    // The title of the panel's window and of its hotkey.
    QString title = {};
    // The size of the panel's window; empty for the usual one.
    QSize size = {};
    PanelPlace start = PanelPlace::Tab;
    // Where it goes when it is shown while it is closed: into a window or over the stage.
    PanelPlace opens = PanelPlace::Window;
    // The actions that also show it.
    QStringList shownBy{}; // NOLINT(readability-redundant-member-init)
    bool operator==(const PanelInfo &) const = default;
};

// What the <head> of a theme says about it.
struct ThemeInfo
{
    QString title;
    QString author;
    QString version;
    QString license;
    QString description;
    QList<Subtheme> subthemes;
    // In the order of their tabs.
    QList<PanelInfo> panels;

    // Whether it is written with capital letters does not count, as in AO2 on Windows.
    [[nodiscard]] const Subtheme *subtheme(const QString &name) const;
};

// A theme as it was loaded. It never changes afterwards, so threads can share it.
struct Theme
{
    ThemeInfo info;
    // The one it was loaded with; empty for none.
    QString subtheme;
    std::unique_ptr<Element> layout;
    StyleSheet styles;
    // The first frame for moving pictures.
    QHash<QString, QImage> images;
    QHash<QString, images::Animation> moving;
    // For characters whose picture is missing; empty when the theme has none.
    images::Animation missingPicture;
    std::shared_ptr<const QList<FontFace>> faces;
    // Why the player's own style sheet is not used.
    std::optional<LoadError> userStyleError;

    [[nodiscard]] const Element *screen(const QString &name) const;
};

using LoadedTheme = std::expected<std::shared_ptr<const Theme>, LoadError>;

// A theme whose fonts are not registered yet.
struct UnfinishedTheme
{
    // One @font-face, and where it is written.
    struct Face
    {
        FontFace face;
        QString file;
        int line = 0;
    };

    std::shared_ptr<Theme> theme;
    QList<Face> faces;
};

using ReadTheme = std::expected<UnfinishedTheme, LoadError>;

struct ThemeOptions
{
    // The player's own style sheet, which comes after those of the theme. There need not be one.
    QString userStyle = {};
    // A subtheme that the theme does not have is ignored.
    QString subtheme = {};
};

// The file that makes a folder a theme.
inline constexpr QLatin1StringView layoutName{"layout.html"};

// Reads layout.html and everything it names. It reads files, so it runs on the thread pool.
[[nodiscard]] ReadTheme readTheme(const QString &folder, const ThemeOptions &options = {});

// Registers its fonts, which only the GUI thread can do.
[[nodiscard]] LoadedTheme finishTheme(const ReadTheme &read);

// Reads and finishes the theme in one call.
[[nodiscard]] LoadedTheme loadTheme(const QString &folder, const ThemeOptions &options = {});

// Only what the <head> of its layout.html says.
[[nodiscard]] std::expected<ThemeInfo, LoadError> readThemeInfo(const QString &folder);

// The values a theme can show: "{about.version}" is the text of that name, and <repeat> goes through a list.
struct Model
{
    using Entry = QHash<QString, QString>;
    // There is no [], because the next list that comes in can leave a reference to one inside hanging.
    class Lists : private QHash<QString, QList<Entry>>
    {
    public:
        using QHash::cbegin;
        using QHash::cend;
        using QHash::clear;
        using QHash::constFind;
        using QHash::contains;
        using QHash::insert;
        using QHash::QHash;
        using QHash::removeIf;
        using QHash::take;
        using QHash::value;
        void insert(const Lists &others) { QHash::insert(others); }
        void append(const QString &name, const Entry &entry) { QHash::operator[](name).append(entry); }
    };

    Entry texts;
    Lists lists;
    // Both have a value, so that a model can be written without them.
    // NOLINTBEGIN(readability-redundant-member-init)
    // What the player types. Only the text field with the name in bind= shows it, in a size that does not depend on it:
    // from anything else the theme could tell what is written there.
    Entry fields = {};
    // The same for what the player searches for, which the theme can also search with, in found-by=.
    Entry searches = {};
    // NOLINTEND(readability-redundant-member-init)

    [[nodiscard]] bool isTyped(const QString &name) const { return fields.contains(name) || searches.contains(name); }
    // Whether there is a value of any kind with this name.
    [[nodiscard]] bool has(const QString &name) const { return isTyped(name) || texts.contains(name); }
    [[nodiscard]] QString valueOf(const QString &name) const
    {
        return fields.value(name, searches.value(name, texts.value(name)));
    }
};

// A copy of the markup with its values filled in, its lists repeated, and its if= conditions applied.
// Elements with the attribute "lazy" are left without children.
[[nodiscard]] std::unique_ptr<Element> fillIn(const Element &element, const Model &model);
// Gives such an element its children.
void fillInLazy(Element &element, const Model &model);
// The same as fillIn(), except that each <repeat> is only an outline.
[[nodiscard]] std::unique_ptr<Element> outline(const Element &element, const Model &model);
// What an entry of such a <repeat> shows, in an element without a tag.
[[nodiscard]] std::unique_ptr<Element> fillInEntry(const Element &repeat, const Model::Entry &entry,
                                                   const Model &model);

// What is different between two models, apart from the entries of a <repeat>.
class ModelChanges
{
public:
    // Both models have to outlive this object.
    ModelChanges(const Model &before, const Model &after);

    // Whether something inside this <repeat> can use what changed. Its own entries do not count.
    [[nodiscard]] bool reach(const Element &repeat);
    // The same for one of its entries, which can have lists of its own, as in model="log.{l.id}".
    [[nodiscard]] bool reach(const Element &repeat, const RepeatEntry &entry);

private:
    [[nodiscard]] bool isUsedIn(const Element &source) const;
    [[nodiscard]] QStringList ownLists(const Element &repeat);

    const Model *m_before;
    const Model *m_after;
    QStringList m_texts;
    QHash<const Element *, bool> m_known;
    // Their names as the theme writes them.
    QHash<const Element *, QStringList> m_ownLists;
};

} // namespace ao::ui
