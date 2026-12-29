// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/theme.h"

#include "images/decoder.h"
#include "ui/background.h"
#include "ui/condition.h"
#include "ui/flag.h"
#include "ui/request.h"

#include <QDir>
#include <QDirListing>
#include <QFile>
#include <QFileInfo>
#include <QRegularExpression>
#include <QSet>
#include <QStringDecoder>
#include <QThreadPool>
#include <QtConcurrentMap>

#include <algorithm>
#include <optional>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// What elements look like before any theme says something.
constexpr QStringView baseStyles
    = u"screen { --caret-width: 1px; }"
      "link { display: none; }"
      "span, a, label, abbr, cite, q, time, b, strong, i, em, u, ins, s, del, small, sub,"
      "  sup, code, kbd, samp, mark { display: inline; }"
      "b, strong { font-weight: bold; }"
      "i, em, cite { font-style: italic; }"
      "u, ins { text-decoration: underline; }"
      "s, del { text-decoration: line-through; }"
      "small, sub, sup { font-size: 0.83em; }"
      "sub { vertical-align: sub; }"
      "sup { vertical-align: super; }"
      "code, kbd, samp { font-family: monospace; }"
      "mark { background-color: yellow; color: black; }"
      "[on-click], [on-double-click], label, option, select, input[type=checkbox], input[type=range]"
      "  { cursor: pointer; }"
      "[resize] { cursor: col-resize; }"
      "[resize][edge=top], [resize][edge=bottom] { cursor: row-resize; }"
      ":disabled { cursor: default; }"
      "input, select, textarea { border: 1px solid currentcolor; padding: 2px 6px; }"
      "input[type=checkbox] { width: 1em; height: 1em; padding: 0; }"
      "input[type=checkbox]:checked { background-color: currentcolor; }"
      "input[type=range] { width: 129px; height: 4px; margin: 6px 2px; padding: 0;"
      "  border: none; border-radius: 2px; background-color: #c0c0c0; }"
      "input[type=range]::thumb { position: absolute; width: 16px; height: 16px;"
      "  border-radius: 8px; background-color: currentcolor; }"
      "input::placeholder, textarea::placeholder { display: none; position: absolute;"
      "  width: 100%; opacity: 0.5; white-space: nowrap; text-overflow: ellipsis; }"
      "textarea::placeholder { white-space: normal; text-overflow: clip; }"
      "input:placeholder-shown::placeholder, textarea:placeholder-shown::placeholder"
      "  { display: block; }"
      "::scrollbar { position: absolute; top: 0; right: 0; bottom: 0; width: 14px;"
      "  cursor: default; }"
      "::scrollbar-thumb { position: absolute; top: 0; right: 0; width: 8px;"
      "  min-height: 32px; border-radius: 4px; background-color: currentcolor;"
      "  opacity: 0.25; cursor: default; }"
      "::scrollbar-thumb:hover, ::scrollbar-thumb:active { opacity: 0.5; }"
      "::scrollbar-x { position: absolute; left: 0; right: 0; bottom: 0; height: 14px;"
      "  cursor: default; }"
      "::scrollbar-x-thumb { position: absolute; left: 0; bottom: 0; height: 8px;"
      "  min-width: 32px; border-radius: 4px; background-color: currentcolor;"
      "  opacity: 0.25; cursor: default; }"
      "::scrollbar-x-thumb:hover, ::scrollbar-x-thumb:active { opacity: 0.5; }"
      "options { display: none; position: absolute; z-index: 1000; min-width: 100%;"
      "  overflow: scroll;"
      "  border: 1px solid gray; background-color: white; color: black; }"
      "select:open options { display: block; }"
      "[next-to] { position: fixed; z-index: 900; }"
      "option { padding: 2px 6px; }"
      "option:hover, option:checked { background-color: #d0d0d0; }";

std::expected<QByteArray, QString> readBytes(const QString &path)
{
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    return file.readAll();
}

// The text of a file, or what is wrong with it.
std::expected<QString, QString> readFile(const QString &path)
{
    return readBytes(path).and_then([](const QByteArray &bytes) -> std::expected<QString, QString> {
        QStringDecoder decoder(QStringDecoder::Utf8);
        const QString text = decoder(bytes);
        return decoder.hasError() ? std::unexpected(u"it is not valid UTF-8"_s) : std::expected<QString, QString>(text);
    });
}

// The version of what src/app/themes/guide/README.md describes. Themes that ask for a newer one are refused.
constexpr int themeFormat = 3;

constexpr QLatin1StringView subthemeStyleName{"subtheme.css"};

QString textIn(const Element &element)
{
    QString text = element.text;
    for (const auto &child : element.children) {
        text += textIn(*child);
    }
    return text.simplified();
}

// The text says what is wrong.
std::expected<PanelInfo, QString> panelIn(const Element &element)
{
    static const QHash<QString, PanelPlace> places{{u"tab"_s, PanelPlace::Tab},
                                                   {u"window"_s, PanelPlace::Window},
                                                   {u"over"_s, PanelPlace::Over},
                                                   {u"closed"_s, PanelPlace::Closed}};
    const auto attribute = [&element](const QString &name) { return element.attributes.value(name); };
    PanelInfo panel{.name = attribute(u"content"_s),
                    .title = attribute(u"title"_s),
                    .shownBy = attribute(u"shown-by"_s).split(u' ', Qt::SkipEmptyParts)};
    if (panel.name.isEmpty()) {
        return std::unexpected(u"a panel needs its name in content="_s);
    }
    if (const QString start = attribute(u"start"_s); !start.isEmpty()) {
        if (!places.contains(start)) {
            return std::unexpected(u"start= can be tab, window, over or closed"_s);
        }
        panel.start = places.value(start);
    }
    if (const QString opens = attribute(u"opens"_s); !opens.isEmpty()) {
        if (opens != u"window" && opens != u"over") {
            return std::unexpected(u"opens= can be window or over"_s);
        }
        panel.opens = places.value(opens);
    }
    if (const QStringList size = attribute(u"size"_s).split(u' ', Qt::SkipEmptyParts); !size.isEmpty()) {
        panel.size = QSize(size.value(0).toInt(), size.value(1).toInt());
        if (size.size() != 2 || panel.size.isEmpty()) {
            return std::unexpected(u"size= needs a width and a height, as in 360 560"_s);
        }
    }
    return panel;
}

std::expected<void, LoadError> addInfo(const Element &element, const QString &file, ThemeInfo &info)
{
    const auto attribute = [&element](const QString &name) { return element.attributes.value(name); };
    const auto problem = [&element, &file](const QString &message) {
        return std::unexpected(LoadError{.file = file, .line = element.line, .message = message});
    };
    if (element.tag == u"title") {
        info.title = textIn(element);
        return {};
    }
    if (element.tag == u"meta") {
        const QHash<QString, QString *> places{{u"author"_s, &info.author},
                                               {u"version"_s, &info.version},
                                               {u"license"_s, &info.license},
                                               {u"description"_s, &info.description}};
        const QString name = attribute(u"name"_s);
        const QString content = attribute(u"content"_s);
        if (name == u"panel") {
            const auto panel = panelIn(element);
            if (!panel) {
                return problem(panel.error());
            }
            if (std::ranges::contains(info.panels, panel->name, &PanelInfo::name)) {
                return problem(u"there are two panels with the name "_s + panel->name);
            }
            info.panels.append(*panel);
        } else if (QString *place = places.value(name)) {
            *place = content;
        } else if (name == u"format" && content.section(u'.', 0, 0).toInt() > themeFormat) {
            return problem(u"this theme is for a newer AsyncAO (format %1)"_s.arg(content));
        }
        return {};
    }
    if (element.tag == u"link" && attribute(u"rel"_s) == u"subtheme") {
        const QString folder = QDir::cleanPath(attribute(u"href"_s));
        const QString name = folder.section(u'/', -1);
        if (name.isEmpty() || name.startsWith(u'.')) {
            return problem(u"a subtheme needs the name of its folder in href="_s);
        }
        const QString title = attribute(u"title"_s);
        info.subthemes.append({.name = name, .title = title.isEmpty() ? name : title, .folder = folder});
        return {};
    }
    for (const auto &child : element.children) {
        if (const auto added = addInfo(*child, file, info); !added) {
            return added;
        }
    }
    return {};
}

// What a page gives a module: <module src="…" label="Save"> puts "Save" where the module says {module.label}. The text
// can itself be the name of a value, or have one in braces.
class ModuleValues
{
public:
    struct Missing
    {
        int line = 0;
        QString message;
    };

    explicit ModuleValues(QHash<QString, QString> attributes) : m_values(std::move(attributes))
    {
        m_values.remove(u"src"_s);
        m_values.remove(u"if"_s);
    }

    void putInto(Element &element)
    {
        put(element.id, element.line);
        QString classes = element.classes.join(u' ');
        put(classes, element.line);
        element.classes = classes.split(u' ', Qt::SkipEmptyParts);
        for (QString &value : element.attributes) {
            put(value, element.line);
        }
        for (const auto &child : element.children) {
            // A text knows no line of its own.
            put(child->text, element.line);
            put(child->asWritten, element.line);
            putInto(*child);
        }
    }

    // The first that the module asks for and the page does not give.
    [[nodiscard]] const std::optional<Missing> &missing() const { return m_missing; }

    [[nodiscard]] QStringList unused() const
    {
        QStringList names = m_values.keys();
        names.removeIf([this](const QString &name) { return m_used.contains(name); });
        names.sort();
        return names;
    }

private:
    void put(QString &text, int line)
    {
        static const QRegularExpression pattern(u"\\{module\\.([a-z0-9_-]+)\\}"_s);
        QString result;
        qsizetype end = 0;
        for (const QRegularExpressionMatch &match : pattern.globalMatch(text)) {
            const QString name = match.captured(1);
            m_used.insert(name);
            if (!m_values.contains(name) && !m_missing) {
                m_missing = Missing{.line = line, .message = u"the page gives this module no %1="_s.arg(name)};
            }
            result += QStringView(text).sliced(end, match.capturedStart() - end);
            result += m_values.value(name);
            end = match.capturedEnd();
        }
        if (end > 0) {
            text = result + QStringView(text).sliced(end);
        }
    }

    QHash<QString, QString> m_values;
    QSet<QString> m_used;
    std::optional<Missing> m_missing;
};

class Loader
{
public:
    Loader(const QString &folder, ThemeOptions options) : m_folder(folder), m_options(std::move(options)) { }

    ReadTheme load()
    {
        auto theme = loadFiles();
        if (!theme) {
            // The subtheme can have a file of its own in that place.
            theme.error().file = onDisk(theme.error().file);
        }
        return theme;
    }

private:
    ReadTheme loadFiles()
    {
        auto theme = std::make_shared<Theme>();
        const QString layoutPath = m_folder.filePath(layoutName);
        const auto source = readFile(layoutPath);
        if (!source) {
            return std::unexpected(LoadError{.file = layoutPath, .line = 0, .message = source.error()});
        }
        auto layout = parseMarkup(layoutPath, *source);
        if (!layout) {
            return std::unexpected(layout.error());
        }
        theme->layout = std::move(*layout);
        if (const auto added = addInfo(*theme->layout, layoutPath, theme->info); !added) {
            return std::unexpected(added.error());
        }

        m_files.append(layoutPath);
        if (const auto chosen = chooseSubtheme(*theme); !chosen) {
            return std::unexpected(chosen.error());
        }
        const auto loaded = theme->styles.add(u"base styles"_s, baseStyles.toString())
                                .and_then([this, &theme] {
                                    theme->styles.useAsBase();
                                    return loadParts(*theme->layout, *theme, 0);
                                })
                                .and_then([this, &theme] { return loadSubthemeStyle(*theme); })
                                .and_then([this, &theme] { return loadPictures(*theme); });
        if (!loaded) {
            return std::unexpected(loaded.error());
        }
        addUserStyle(*theme);
        theme->styles.sortBySpecificity();
        return UnfinishedTheme{.theme = std::move(theme), .faces = m_faces};
    }

    // A subtheme changes how things look, never which there are.
    std::expected<void, LoadError> chooseSubtheme(Theme &theme)
    {
        const Subtheme *subtheme = theme.info.subtheme(m_options.subtheme);
        if (subtheme == nullptr) {
            return {};
        }
        const auto folder = pathOf(subtheme->folder);
        if (!folder || !QFileInfo(*folder).isDir()) {
            return std::unexpected(
                LoadError{.file = m_files.last(),
                          .line = 0,
                          .message = u"the subtheme '%1' is not a folder of the theme"_s.arg(subtheme->folder)});
        }
        using enum QDirListing::IteratorFlag;
        const QDirListing pages(*folder, QStringList{u"*.html"_s}, FilesOnly | Recursive | ResolveSymlinks);
        if (const auto page = pages.begin(); page != pages.end()) {
            return std::unexpected(LoadError{
                .file = page->filePath(), .line = 0, .message = u"a subtheme cannot have pages of its own"_s});
        }
        m_subthemeFolder = *folder;
        theme.subtheme = subtheme->name;
        markScreens(*theme.layout, subtheme->name);
        return {};
    }

    // For styles such as screen[subtheme=night].
    static void markScreens(Element &element, const QString &subtheme)
    {
        if (element.tag == u"screen") {
            element.attributes.insert(u"subtheme"_s, subtheme);
        }
        for (const auto &child : element.children) {
            markScreens(*child, subtheme);
        }
    }

    // Where the file really is: the subtheme's, if it has one in the place of the theme's.
    [[nodiscard]] QString onDisk(const QString &path) const
    {
        const QString inFolder = m_folder.relativeFilePath(path);
        if (m_subthemeFolder.isEmpty() || inFolder.startsWith(u"..") || QDir::isAbsolutePath(inFolder)) {
            return path;
        }
        const QString replaced = m_subthemeFolder + u'/' + inFolder;
        return QFileInfo(replaced).isFile() && isInside(replaced) ? replaced : path;
    }

    std::expected<void, LoadError> loadSubthemeStyle(Theme &theme)
    {
        const QString path = m_folder.filePath(subthemeStyleName);
        return onDisk(path) == path ? std::expected<void, LoadError>() : loadStyles(theme, path);
    }

    std::expected<void, LoadError> loadStyles(Theme &theme, const QString &path)
    {
        const auto text = readFile(onDisk(path));
        if (!text) {
            return std::unexpected(LoadError{.file = path, .line = 0, .message = text.error()});
        }
        const auto faces = theme.styles.fontFaces().size();
        const auto named = findBackgrounds(path, *text, 1);
        const auto added = named ? theme.styles.add(path, *named) : std::unexpected(named.error());
        return added.and_then([&] { return loadFaces(path, theme.styles.fontFaces().sliced(faces)); });
    }

    // A mistake there is no reason to go without the theme.
    void addUserStyle(Theme &theme) const
    {
        const QString &path = m_options.userStyle;
        if (path.isEmpty() || !QFile::exists(path)) {
            return;
        }
        const auto source = readFile(path);
        const auto tried = source ? StyleSheet().add(path, *source)
                                  : std::unexpected(LoadError{.file = path, .line = 0, .message = source.error()});
        const auto added = tried ? theme.styles.add(path, *source) : tried;
        if (!added) {
            theme.userStyleError = added.error();
        }
    }

    [[nodiscard]] std::unexpected<LoadError> errorAt(const Element &element, const QString &message) const
    {
        return std::unexpected(LoadError{.file = m_files.last(), .line = element.line, .message = message});
    }

    // Themes come from other players, so they only get to files of their own.
    [[nodiscard]] std::optional<QString> pathOf(const QString &source) const
    {
        const QString path = QDir::cleanPath(source);
        const bool leavesFolder = path == u".." || path.startsWith(u"../") || QDir::isAbsolutePath(path);
        if (source.isEmpty() || leavesFolder || path.contains(u':') || path.contains(u'\\')) {
            return std::nullopt;
        }
        // A link in the folder can still lead out of it.
        const QString file = m_folder.filePath(path);
        return isInside(file) ? std::optional(file) : std::nullopt;
    }

    [[nodiscard]] bool isInside(const QString &file) const
    {
        const QString realFile = QFileInfo(file).canonicalFilePath();
        return realFile.isEmpty() || realFile.startsWith(m_folder.canonicalPath() + u'/');
    }

    // A picture named inside a file is found next to that file.
    [[nodiscard]] std::optional<QString> pathNextTo(const QString &file, const QString &name) const
    {
        if (name.isEmpty() || QDir::isAbsolutePath(name) || name.contains(u':') || name.contains(u'\\')) {
            return std::nullopt;
        }
        const QString path = QDir::cleanPath(QFileInfo(file).path() + u'/' + name);
        return pathOf(m_folder.relativeFilePath(path));
    }

    // Where the theme names a picture, and what the theme calls it from then on.
    struct Picture
    {
        QString path;
        QString name;
        // For the message when something is wrong with it.
        QString asWritten;
        QString file;
        int line = 0;
        // The one for characters without a picture.
        bool isForMissing = false;
    };

    // Reads and decodes everything in m_pictures at the same time, each file once however often it is named.
    [[nodiscard]] std::expected<void, LoadError> loadPictures(Theme &theme) const
    {
        using Read = std::expected<images::Animation, QString>;
        QStringList paths;
        for (const Picture &picture : m_pictures) {
            paths.append(picture.path);
        }
        paths.removeDuplicates();
        // Its own pool: this thread is one of the global pool, which could be full of loaders that wait.
        QThreadPool decoders;
        const auto read
            = QtConcurrent::blockingMapped<QList<Read>>(&decoders, paths, [this](const QString &path) -> Read {
                  const auto file = readBytes(onDisk(path));
                  return file ? images::decodeNow(*file) : std::unexpected(u"cannot be read"_s);
              });
        QHash<QString, Read> readByPath;
        for (qsizetype i = 0; i < paths.size(); ++i) {
            readByPath.insert(paths.at(i), read.at(i));
        }
        for (const Picture &picture : m_pictures) {
            const Read &animation = *readByPath.constFind(picture.path);
            if (!animation) {
                return std::unexpected(
                    LoadError{.file = picture.file,
                              .line = picture.line,
                              .message = u"the image %1 %2"_s.arg(picture.asWritten, animation.error())});
            }
            if (picture.isForMissing) {
                theme.missingPicture = *animation;
                continue;
            }
            theme.images.insert(picture.name, animation->image(0));
            if (animation->size() > 1) {
                theme.moving.insert(picture.name, *animation);
            }
        }
        return {};
    }

    // Notes the pictures that a style sheet or a style attribute names, and puts the full name of each file in its
    // place.
    std::expected<QString, LoadError> findBackgrounds(const QString &file, const QString &text, int firstLine)
    {
        std::optional<LoadError> failure;
        QString named = withPictureNames(text, [&](const PictureName &name) {
            const int line = firstLine + static_cast<int>(QStringView(text).first(name.start).count(u'\n'));
            const auto path = pathNextTo(file, name.name);
            if (failure || !path) {
                failure = failure.value_or(
                    LoadError{.file = file,
                              .line = line,
                              .message = u"'%1' is not a file in the theme's folder"_s.arg(name.name)});
                return name.name;
            }
            m_pictures.append({.path = *path, .name = *path, .asWritten = name.name, .file = file, .line = line});
            return *path;
        });
        if (failure) {
            return std::unexpected(*failure);
        }
        return named;
    }

    std::expected<void, LoadError> loadFaces(const QString &file, const QList<FontFaceRule> &rules)
    {
        for (const FontFaceRule &rule : rules) {
            const auto face = loadFace(file, rule.descriptors);
            if (!face) {
                return std::unexpected(LoadError{.file = file, .line = rule.line, .message = face.error()});
            }
            m_faces.append({.face = *face, .file = file, .line = rule.line});
        }
        return {};
    }

    [[nodiscard]] std::expected<FontFace, QString> loadFace(const QString &file, const Declarations &descriptors) const
    {
        const QString name = descriptors.value(u"font-family"_s).remove(u'"').remove(u'\'').trimmed();
        const QList<PictureName> sources = pictureNamesIn(descriptors.value(u"src"_s));
        if (name.isEmpty() || sources.isEmpty()) {
            return std::unexpected(u"@font-face needs a font-family and a src with url()"_s);
        }
        const QString weightText = descriptors.value(u"font-weight"_s, u"normal"_s);
        bool isNumber = false;
        const int number = weightText.toInt(&isNumber);
        const bool isWord = weightText == u"normal" || weightText == u"bold";
        if (!isWord && !(isNumber && number >= 1 && number <= QFont::Black)) {
            return std::unexpected(u"font-weight cannot be %1"_s.arg(weightText));
        }
        const int weight = isNumber ? number : weightText == u"bold" ? QFont::Bold : QFont::Normal;
        const QString style = descriptors.value(u"font-style"_s, u"normal"_s);
        if (style != u"normal" && style != u"italic" && style != u"oblique") {
            return std::unexpected(u"font-style cannot be %1"_s.arg(style));
        }
        // As in browsers, the first of the sources that can be read counts.
        QString problem;
        for (const PictureName &source : sources) {
            const auto path = pathNextTo(file, source.name);
            const auto data
                = path ? readBytes(onDisk(*path)) : std::unexpected(u"is not a file in the theme's folder"_s);
            auto face = data ? FontFace::read(*data, name, weight, style != u"normal") : std::unexpected(data.error());
            if (face) {
                return face;
            }
            problem = u"the font %1 %2"_s.arg(source.name, face.error());
        }
        return std::unexpected(problem);
    }

    std::expected<void, LoadError> loadParts(Element &element, Theme &theme, int depth)
    {
        static const QHash<QString, QString> sources{
            {u"link"_s, u"href"_s},
            {u"img"_s, u"src"_s},
            {u"module"_s, u"src"_s},
        };
        if (depth > deepestElement) {
            return errorAt(element, u"elements are nested more than %1 deep"_s.arg(deepestElement));
        }
        static const QStringList inputTypes{u"text"_s, u"password"_s, u"checkbox"_s, u"range"_s};
        if (const QString type = element.attributes.value(u"type"_s, u"text"_s);
            element.tag == u"input" && !inputTypes.contains(type)) {
            return errorAt(element, u"<input type=%1> is not supported"_s.arg(type));
        }
        if (const auto text = element.attributes.constFind(u"if"_s); text != element.attributes.cend()) {
            const auto condition = Condition::read(*text);
            if (!condition) {
                return errorAt(element, condition.error());
            }
            element.condition = *condition;
        }
        if (const auto style = element.attributes.find(u"style"_s);
            style != element.attributes.end() && style->contains(u"url("_s)) {
            const auto named = findBackgrounds(m_files.last(), *style, element.line);
            if (!named) {
                return std::unexpected(named.error());
            }
            *style = *named;
        }
        if (const auto problem = problemIn(element.attributes.value(u"style"_s))) {
            return errorAt(element, *problem);
        }
        if (const auto problem = forbiddenIn(element)) {
            return errorAt(element, *problem);
        }
        if (element.tag == u"link") {
            const QString kind = element.attributes.value(u"rel"_s, u"stylesheet"_s);
            if (kind == u"subtheme") {
                return m_files.size() == 1 ? std::expected<void, LoadError>()
                                           : errorAt(element, u"only layout.html can name subthemes"_s);
            }
            if (kind != u"stylesheet") {
                return errorAt(element, u"<link rel=%1> is not supported"_s.arg(kind));
            }
        }
        // The other ones have been read by addInfo().
        if (element.tag == u"meta" && element.attributes.value(u"name"_s) == u"missing-picture") {
            return noteMissingPicture(element);
        }
        if (!sources.contains(element.tag)) {
            return loadChildren(element, theme, depth);
        }

        const QString source = element.attributes.value(sources.value(element.tag));
        if (element.tag == u"img" && element.attributes.contains(u"asset"_s)) {
            if (!source.isEmpty()) {
                return errorAt(element, u"a picture has either src= or asset="_s);
            }
            // Anything put together could send what the player writes to whoever made the theme.
            const QString asset = element.attributes.value(u"asset"_s);
            const bool isOneValue = asset.startsWith(u'{') && asset.indexOf(u'}') == asset.size() - 1;
            return !asset.contains(u'{') || isOneValue
                ? std::expected<void, LoadError>()
                : errorAt(element, u"asset= is a single {value}, with nothing around it"_s);
        }
        const auto path = pathOf(source);
        if (!path) {
            return errorAt(element, u"'%1' is not a file in the theme's folder"_s.arg(source));
        }
        if (element.tag == u"img") {
            m_pictures.append(
                {.path = *path, .name = source, .asWritten = source, .file = m_files.last(), .line = element.line});
            return {};
        }
        if (const QFile file(onDisk(*path)); !file.exists()) {
            return errorAt(element, u"there is no file %1"_s.arg(source));
        }
        if (element.tag == u"link") {
            return loadStyles(theme, *path);
        }
        const auto text = readFile(*path);
        if (!text) {
            return errorAt(element, u"%1 cannot be read: %2"_s.arg(source, text.error()));
        }
        return addModule(element, *path, *text).and_then([&] { return loadModule(element, theme, *path, depth); });
    }

    std::expected<void, LoadError> loadChildren(const Element &element, Theme &theme, int depth)
    {
        const bool isRepeat = element.tag == u"repeat";
        if (isRepeat) {
            m_repeats.append(element.attributes.value(u"as"_s));
        }
        std::expected<void, LoadError> loaded;
        for (const auto &child : element.children) {
            loaded = loadParts(*child, theme, depth + 1);
            if (!loaded) {
                break;
            }
        }
        if (isRepeat) {
            m_repeats.removeLast();
        }
        return loaded;
    }

    std::expected<void, LoadError> noteMissingPicture(const Element &element)
    {
        if (m_files.size() > 1) {
            return errorAt(element, u"only layout.html can name the missing-picture"_s);
        }
        const QString source = element.attributes.value(u"content"_s);
        const auto path = pathOf(source);
        if (!path) {
            return errorAt(element, u"'%1' is not a file in the theme's folder"_s.arg(source));
        }
        m_pictures.append({.path = *path,
                           .name = source,
                           .asWritten = source,
                           .file = m_files.last(),
                           .line = element.line,
                           .isForMissing = true});
        return {};
    }

    [[nodiscard]] std::expected<void, LoadError> addModule(Element &element, const QString &path,
                                                           const QString &text) const
    {
        if (m_files.contains(path)) {
            return errorAt(element, u"this module contains itself"_s);
        }
        const auto content = parseMarkup(path, text);
        if (!content) {
            return std::unexpected(content.error());
        }
        ModuleValues values(element.attributes);
        values.putInto(**content);
        if (const auto &missing = values.missing()) {
            return std::unexpected(LoadError{.file = path, .line = missing->line, .message = missing->message});
        }
        if (const QStringList unused = values.unused(); !unused.isEmpty()) {
            return errorAt(element, u"this module has no use for %1="_s.arg(unused.constFirst()));
        }
        for (auto &child : (*content)->children) {
            element.append(std::move(child));
        }
        return {};
    }

    std::expected<void, LoadError> loadModule(const Element &element, Theme &theme, const QString &path, int depth)
    {
        m_files.append(path);
        const auto loaded = loadChildren(element, theme, depth);
        m_files.removeLast();
        return loaded;
    }

    // Nothing that the theme puts together from values gets to the program, because the theme could choose one that
    // nobody else may see. Request and Argument do not let it through either; this says so when the theme is loaded.
    [[nodiscard]] std::optional<QString> forbiddenIn(const Element &element) const
    {
        const auto isAllowed = [this](const QString &written) { return Argument::isAllowed(written, m_repeats); };
        for (const QString &attribute :
             {u"sound"_s, u"click-sound"_s, u"resize"_s, u"drag"_s, u"next-to"_s, u"avoid"_s, u"scroll-through"_s}) {
            if (element.attributes.value(attribute).contains(u'{')) {
                return u"%1= is a name, without a {value}"_s.arg(attribute);
            }
        }
        for (const QString &attribute : {u"on-click"_s, u"on-double-click"_s, u"on-right-click"_s, u"on-submit"_s}) {
            const ActionText action = parseAction(element.attributes.value(attribute));
            if (action.name.contains(u'{')) {
                return u"the action in %1= has a {value} in its name"_s.arg(attribute);
            }
            if (!isAllowed(action.argument)) {
                return u"%1= has words of the theme in its brackets, or a single {value} of a <repeat> around it"_s.arg(
                    attribute);
            }
        }
        for (const QString &attribute : {u"on-enter"_s, u"on-leave"_s}) {
            if (element.attributes.contains(attribute)) {
                return u"%1= is not supported, only a click runs an action; preview= shows what is under the mouse"_s
                    .arg(attribute);
            }
        }
        for (const QString &attribute : {u"preview"_s, u"move"_s}) {
            if (!isAllowed(element.attributes.value(attribute))) {
                return u"%1= is a single {value} of a <repeat> around it"_s.arg(attribute);
            }
        }
        if (element.tag == u"option" && !isAllowed(optionValue(element))) {
            return u"the value of an <option> is written out, or a single {value} of a <repeat> around it"_s;
        }
        return std::nullopt;
    }

    // Values that are only filled in later cannot be checked here.
    static std::optional<QString> problemIn(const QString &style)
    {
        const auto declarations = parseDeclarations(style);
        if (!declarations) {
            return u"%1 is not a property with a value"_s.arg(declarations.error());
        }
        for (const Declarations *map : {&declarations->normal, &declarations->important}) {
            for (const auto &[property, value] : map->asKeyValueRange()) {
                if (!value.contains(u'{') && !isReadable(property, value)) {
                    return u"%1 cannot be %2"_s.arg(property, value);
                }
            }
        }
        return std::nullopt;
    }

    QDir m_folder;
    ThemeOptions m_options;
    // Empty without one.
    QString m_subthemeFolder;
    // In the order in which the theme names them, so that the first one with a mistake is always the same.
    QList<Picture> m_pictures;
    QList<UnfinishedTheme::Face> m_faces;
    // The files that are being read right now: the layout, and modules inside each other.
    QStringList m_files;
    // The as= of every <repeat> around the element that is being read.
    QStringList m_repeats;
};

// The values an element can use: those of the model, and inside a <repeat> also those of its entry.
class Values
{
public:
    explicit Values(const Model &model, std::shared_ptr<RepeatEntry> entry = {}, bool outlinesRepeats = false)
        : m_model(&model), m_entry(std::move(entry)), m_outlinesRepeats(outlinesRepeats)
    {
    }

    [[nodiscard]] const Model &model() const { return *m_model; }
    [[nodiscard]] const std::shared_ptr<RepeatEntry> &entry() const { return m_entry; }
    [[nodiscard]] bool outlinesRepeats() const { return m_outlinesRepeats; }
    [[nodiscard]] QString of(const QString &name) const
    {
        for (const RepeatEntry *entry = m_entry.get(); entry != nullptr; entry = entry->around.get()) {
            if (name.startsWith(entry->prefix)) {
                if (const auto found = entry->values.constFind(name.sliced(entry->prefix.size()));
                    found != entry->values.cend()) {
                    return *found;
                }
            }
        }
        return m_model->texts.value(name);
    }

private:
    const Model *m_model;
    std::shared_ptr<RepeatEntry> m_entry;
    bool m_outlinesRepeats;
};

constexpr bool isInName(QChar letter)
{
    return (letter >= u'a' && letter <= u'z') || (letter >= u'A' && letter <= u'Z')
        || (letter >= u'0' && letter <= u'9') || letter == u'_' || letter == u'.';
}

// As a whole: "c.selected" does not mention "selected".
bool mentions(QStringView text, QStringView name)
{
    for (qsizetype at = text.indexOf(name); at >= 0; at = text.indexOf(name, at + 1)) {
        const qsizetype end = at + name.size();
        if ((at == 0 || !isInName(text.at(at - 1))) && (end == text.size() || !isInName(text.at(end)))) {
            return true;
        }
    }
    return false;
}

QString withValues(const QString &text, const Values &values)
{
    // A regular expression would cost more here than the rest of filling in a page.
    QString result;
    qsizetype position = 0;
    qsizetype open = text.indexOf(u'{');
    while (open >= 0) {
        const auto name = QStringView(text).sliced(open + 1);
        const auto end = std::ranges::find_if_not(name, isInName);
        const qsizetype length = end - name.begin();
        if (length > 0 && end != name.end() && *end == u'}') {
            result += QStringView(text).sliced(position, open - position);
            result += values.of(name.first(length).toString());
            position = open + length + 2;
        }
        open = text.indexOf(u'{', open + 1);
    }
    return position == 0 ? text : result + QStringView(text).sliced(position);
}

// The {values} of found-by=, which can also be what the player searches for.
QString searchIn(const QString &text, const Values &values)
{
    const QStringView name = QStringView(text).trimmed();
    if (name.startsWith(u'{') && name.endsWith(u'}')) {
        const auto search = values.model().searches.constFind(name.sliced(1, name.size() - 2).toString());
        if (search != values.model().searches.cend()) {
            return *search;
        }
    }
    return withValues(text, values);
}

bool isShown(const Element &element, const Values &values)
{
    return !element.condition || element.condition->isMet([&values](const QString &name) { return values.of(name); });
}

std::unique_ptr<Element> fillInElement(const Element &element, const Values &values);
void fillInChildren(const Element &from, const Values &values, Element &to);

std::shared_ptr<RepeatEntry> entryOf(const Element &repeat, const QString &list, const Model::Entry &entry,
                                     const std::shared_ptr<RepeatEntry> &around)
{
    return std::make_shared<RepeatEntry>(RepeatEntry{.repeat = &repeat,
                                                     .prefix = repeat.attributes.value(u"as"_s) + u'.',
                                                     .list = list,
                                                     .values = entry,
                                                     .around = around});
}

// What the theme itself says in it, no matter which conditions hold.
void addWords(const Element &element, QString &words)
{
    words += element.text + u' ' + element.attributes.value(u"placeholder"_s) + u' ';
    for (const auto &child : element.children) {
        addWords(*child, words);
    }
}

// Every word of the search has to be somewhere in an element with found-by=.
bool isFound(const Element &element, const Values &values)
{
    const auto search = element.attributes.constFind(u"found-by"_s);
    if (search == element.attributes.cend()) {
        return true;
    }
    const QStringList wanted = searchIn(*search, values).split(u' ', Qt::SkipEmptyParts);
    if (wanted.isEmpty()) {
        return true;
    }
    QString words;
    addWords(element, words);
    return std::ranges::all_of(wanted,
                               [&words](const QString &word) { return words.contains(word, Qt::CaseInsensitive); });
}

void fillInChild(const Element &child, const Values &values, Element &to)
{
    if (!isShown(child, values) || !isFound(child, values)) {
        return;
    }
    if (child.tag == u"module") {
        fillInChildren(child, values, to);
        return;
    }
    if (child.tag == u"repeat") {
        if (values.outlinesRepeats()) {
            auto outline = std::make_unique<Element>();
            outline->source = &child;
            outline->isOutline = true;
            to.append(std::move(outline));
            return;
        }
        const QString list = withValues(child.attributes.value(u"model"_s), values);
        const auto entries = values.model().lists.value(list);
        for (const Model::Entry &entry : entries) {
            fillInChildren(child, Values(values.model(), entryOf(child, list, entry, values.entry())), to);
        }
        return;
    }
    to.append(fillInElement(child, values));
}

void fillInChildren(const Element &from, const Values &values, Element &to)
{
    for (const auto &child : from.children) {
        fillInChild(*child, values, to);
    }
}

std::unique_ptr<Element> fillInElement(const Element &element, const Values &values)
{
    constexpr QStringView classPrefix = u"class.";
    auto copy = std::make_unique<Element>();
    copy->source = &element;
    copy->entry = values.entry();
    copy->tag = element.tag;
    copy->id = withValues(element.id, values);
    for (const QString &name : element.classes) {
        if (name.contains(u'{')) {
            copy->classes += withValues(name, values).split(u' ', Qt::SkipEmptyParts);
        } else {
            copy->classes.append(name);
        }
    }
    copy->text = withValues(element.text, values);
    copy->followsSpace = element.followsSpace;
    copy->endsInSpace = element.endsInSpace;
    copy->asWritten = withValues(element.asWritten, values);
    for (const auto &[name, value] : element.attributes.asKeyValueRange()) {
        if (!name.startsWith(classPrefix)) {
            copy->attributes.insert(name, withValues(value, values));
        } else if (isTrue(withValues(value, values))) {
            copy->classes.append(name.sliced(classPrefix.size()));
        }
    }
    // The attributes have no order of their own.
    copy->classes.sort();
    if (element.attributes.contains(u"lazy"_s)) {
        copy->isUnfilled = true;
        return copy;
    }
    fillInChildren(element, values, *copy);
    if (copy->tag == u"select") {
        // They only show in a list of their own, which themes can style as "options".
        auto options = std::make_unique<Element>();
        options->tag = u"options"_s;
        for (auto &option : std::exchange(copy->children, {})) {
            options->append(std::move(option));
        }
        copy->append(std::move(options));
    }
    return copy;
}

// Of every <repeat> inside this one.
void addListsWithValues(const Element &element, QStringList &names)
{
    for (const auto &child : element.children) {
        if (const QString name = child->attributes.value(u"model"_s); child->tag == u"repeat" && name.contains(u'{')) {
            names.append(name);
        }
        addListsWithValues(*child, names);
    }
}

const Element *findScreen(const Element &element, const QString &name)
{
    if (element.tag == u"screen" && element.attributes.value(u"name"_s) == name) {
        return &element;
    }
    for (const auto &child : element.children) {
        if (const Element *found = findScreen(*child, name)) {
            return found;
        }
    }
    return nullptr;
}

} // namespace

const Element *Theme::screen(const QString &name) const
{
    return findScreen(*layout, name);
}

const Subtheme *ThemeInfo::subtheme(const QString &name) const
{
    const auto found = std::ranges::find_if(
        subthemes, [&name](const Subtheme &each) { return each.name.compare(name, Qt::CaseInsensitive) == 0; });
    return found != subthemes.end() ? &*found : nullptr;
}

ReadTheme readTheme(const QString &folder, const ThemeOptions &options)
{
    return Loader(folder, options).load();
}

LoadedTheme finishTheme(const ReadTheme &read)
{
    if (!read) {
        return std::unexpected(read.error());
    }
    QList<FontFace> faces;
    for (UnfinishedTheme::Face found : read->faces) {
        if (!found.face.registerFont()) {
            return std::unexpected(
                LoadError{.file = found.file, .line = found.line, .message = u"the font cannot be read"_s});
        }
        faces.append(found.face);
    }
    if (!faces.isEmpty()) {
        read->theme->faces = std::make_shared<const QList<FontFace>>(faces);
    }
    return read->theme;
}

LoadedTheme loadTheme(const QString &folder, const ThemeOptions &options)
{
    return finishTheme(readTheme(folder, options));
}

std::expected<ThemeInfo, LoadError> readThemeInfo(const QString &folder)
{
    const QString path = QDir(folder).filePath(layoutName);
    const auto source = readFile(path);
    if (!source) {
        return std::unexpected(LoadError{.file = path, .line = 0, .message = source.error()});
    }
    const auto layout = parseMarkup(path, *source);
    if (!layout) {
        return std::unexpected(layout.error());
    }
    ThemeInfo info;
    const auto added = addInfo(**layout, path, info);
    return added ? std::expected<ThemeInfo, LoadError>(std::move(info)) : std::unexpected(added.error());
}

std::unique_ptr<Element> fillIn(const Element &element, const Model &model)
{
    return fillInElement(element, Values(model));
}

void fillInLazy(Element &element, const Model &model)
{
    if (!element.isUnfilled) {
        return;
    }
    element.isUnfilled = false;
    fillInChildren(*element.source, Values(model, element.entry), element);
}

std::unique_ptr<Element> outline(const Element &element, const Model &model)
{
    return fillInElement(element, Values(model, {}, true));
}

std::unique_ptr<Element> fillInEntry(const Element &repeat, const Model::Entry &entry, const Model &model)
{
    auto filled = std::make_unique<Element>();
    fillInChildren(repeat, Values(model, entryOf(repeat, repeat.attributes.value(u"model"_s), entry, {})), *filled);
    return filled;
}

ModelChanges::ModelChanges(const Model &before, const Model &after) : m_before(&before), m_after(&after)
{
    const auto addChanged = [this](const Model::Entry &old, const Model::Entry &fresh) {
        for (const auto &[name, value] : fresh.asKeyValueRange()) {
            if (const auto found = old.constFind(name); found == old.cend() || *found != value) {
                m_texts.append(name);
            }
        }
        for (const auto &[name, value] : old.asKeyValueRange()) {
            if (!fresh.contains(name)) {
                m_texts.append(name);
            }
        }
    };
    addChanged(before.texts, after.texts);
    addChanged(before.searches, after.searches);
}

bool ModelChanges::reach(const Element &repeat)
{
    if (const auto found = m_known.constFind(&repeat); found != m_known.cend()) {
        return *found;
    }
    const bool isReached = std::ranges::any_of(repeat.children, [this](const auto &child) { return isUsedIn(*child); });
    m_known.insert(&repeat, isReached);
    return isReached;
}

bool ModelChanges::reach(const Element &repeat, const RepeatEntry &entry)
{
    const QStringList lists = ownLists(repeat);
    if (reach(repeat) || lists.isEmpty()) {
        return reach(repeat);
    }
    const auto shared = std::make_shared<RepeatEntry>(entry);
    const Values before(*m_before, shared);
    const Values after(*m_after, shared);
    return std::ranges::any_of(lists, [&](const QString &name) {
        return m_before->lists.value(withValues(name, before)) != m_after->lists.value(withValues(name, after));
    });
}

QStringList ModelChanges::ownLists(const Element &repeat)
{
    const auto found = m_ownLists.constFind(&repeat);
    if (found != m_ownLists.cend()) {
        return *found;
    }
    QStringList lists;
    addListsWithValues(repeat, lists);
    m_ownLists.insert(&repeat, lists);
    return lists;
}

bool ModelChanges::isUsedIn(const Element &source) const
{
    const auto isIn = [this](const QString &text) {
        return std::ranges::any_of(m_texts, [&text](const QString &name) { return mentions(text, name); });
    };
    if (source.tag == u"repeat") {
        const QString list = source.attributes.value(u"model"_s);
        if (m_before->lists.value(list) != m_after->lists.value(list)) {
            return true;
        }
    }
    return isIn(source.id) || isIn(source.text) || std::ranges::any_of(source.classes, isIn)
        || std::ranges::any_of(source.attributes, isIn)
        || std::ranges::any_of(source.children, [this](const auto &child) { return isUsedIn(*child); });
}

} // namespace ao::ui
