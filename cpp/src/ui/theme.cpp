#include "ui/theme.h"

#include "images/decoder.h"
#include "ui/background.h"
#include "ui/condition.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QStringDecoder>

#include <algorithm>
#include <optional>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

// What elements look like before any theme says something.
constexpr QStringView baseStyles = u"screen { --caret-width: 1px; }"
                                   "mascot { display: none; }"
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
                                   "options { display: none; position: absolute; z-index: 1000; min-width: 100%;"
                                   "  overflow: scroll;"
                                   "  border: 1px solid gray; background-color: white; color: black; }"
                                   "select:open options { display: block; }"
                                   "option { padding: 2px 6px; }"
                                   "option:hover, option:checked { background-color: #d0d0d0; }";

// The text of a file, or what is wrong with it.
std::expected<QString, QString> readFile(const QString &path)
{
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    QStringDecoder decoder(QStringDecoder::Utf8);
    QString text = decoder(file.readAll());
    if (decoder.hasError()) {
        return std::unexpected(u"it is not valid UTF-8"_s);
    }
    return text;
}

std::expected<QByteArray, QString> readBytes(const QString &path)
{
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(file.errorString());
    }
    return file.readAll();
}

class Loader
{
public:
    explicit Loader(const QString &folder) : m_folder(folder) { }

    LoadedTheme load()
    {
        auto theme = std::make_shared<Theme>();
        const QString layoutPath = m_folder.filePath(u"layout.html"_s);
        const auto source = readFile(layoutPath);
        if (!source) {
            return std::unexpected(LoadError{.file = layoutPath, .line = 0, .message = source.error()});
        }
        auto layout = parseMarkup(layoutPath, *source);
        if (!layout) {
            return std::unexpected(layout.error());
        }
        theme->layout = std::move(*layout);

        m_files.append(layoutPath);
        const auto loaded = theme->styles.add(u"base styles"_s, baseStyles.toString()).and_then([this, &theme] {
            theme->styles.useAsBase();
            return loadParts(*theme->layout, *theme, 0);
        });
        if (!loaded) {
            return std::unexpected(loaded.error());
        }
        theme->styles.sortBySpecificity();
        if (!m_faces.isEmpty()) {
            theme->faces = std::make_shared<const QList<FontFace>>(m_faces);
        }
        return theme;
    }

private:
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
        const QString realFile = QFileInfo(file).canonicalFilePath();
        const bool isInside = realFile.isEmpty() || realFile.startsWith(m_folder.canonicalPath() + u'/');
        return isInside ? std::optional(file) : std::nullopt;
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

    // Reads the picture once, however many times themes name it, and keeps it in the theme under the given name.
    // The text says what is wrong with it.
    [[nodiscard]] std::expected<void, QString> addPicture(const QString &path, const QString &name, Theme &theme)
    {
        if (!m_pictures.contains(path)) {
            const auto file = readBytes(path);
            const auto picture = file ? images::decodeNow(*file) : std::unexpected(u"cannot be read"_s);
            if (!picture) {
                return std::unexpected(picture.error());
            }
            m_pictures.insert(path, *picture);
        }
        const images::Animation picture = m_pictures.value(path);
        theme.images.insert(name, picture.image(0));
        if (picture.size() > 1) {
            theme.moving.insert(name, picture);
        }
        return {};
    }

    // Loads the pictures that a style sheet or a style attribute names, and puts the full name of each file in its
    // place.
    std::expected<QString, LoadError> loadBackgrounds(const QString &file, const QString &text, int firstLine,
                                                      Theme &theme)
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
            if (const auto added = addPicture(*path, *path, theme); !added) {
                failure = LoadError{
                    .file = file, .line = line, .message = u"the image %1 %2"_s.arg(name.name, added.error())};
            }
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
            m_faces.append(*face);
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
            const auto data = path ? readBytes(*path) : std::unexpected(u"is not a file in the theme's folder"_s);
            auto face = data ? FontFace::add(*data, name, weight, style != u"normal") : std::unexpected(data.error());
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
            const auto named = loadBackgrounds(m_files.last(), *style, element.line, theme);
            if (!named) {
                return std::unexpected(named.error());
            }
            *style = *named;
        }
        if (const auto problem = problemIn(element.attributes.value(u"style"_s))) {
            return errorAt(element, *problem);
        }
        if (!sources.contains(element.tag)) {
            return loadChildren(element, theme, depth);
        }

        const QString source = element.attributes.value(sources.value(element.tag));
        if (element.tag == u"img" && element.attributes.contains(u"asset"_s)) {
            return source.isEmpty() ? std::expected<void, LoadError>()
                                    : errorAt(element, u"a picture has either src= or asset="_s);
        }
        const auto path = pathOf(source);
        if (!path) {
            return errorAt(element, u"'%1' is not a file in the theme's folder"_s.arg(source));
        }
        if (element.tag == u"img") {
            if (const auto added = addPicture(*path, source, theme); !added) {
                return errorAt(element, u"the image %1 %2"_s.arg(source, added.error()));
            }
            return {};
        }
        const auto text = readFile(*path);
        if (!text) {
            return errorAt(element, u"%1 cannot be read: %2"_s.arg(source, text.error()));
        }
        if (element.tag == u"link") {
            const auto faces = theme.styles.fontFaces().size();
            const auto named = loadBackgrounds(*path, *text, 1, theme);
            const auto added = named ? theme.styles.add(*path, *named) : std::unexpected(named.error());
            return added.and_then([&] { return loadFaces(*path, theme.styles.fontFaces().sliced(faces)); });
        }
        return addModule(element, *path, *text).and_then([&] { return loadModule(element, theme, *path, depth); });
    }

    std::expected<void, LoadError> loadChildren(const Element &element, Theme &theme, int depth)
    {
        for (const auto &child : element.children) {
            if (const auto loaded = loadParts(*child, theme, depth + 1); !loaded) {
                return loaded;
            }
        }
        return {};
    }

    [[nodiscard]] std::expected<void, LoadError> addModule(Element &element, const QString &path,
                                                           const QString &text) const
    {
        if (m_files.contains(path)) {
            return errorAt(element, u"this module contains itself"_s);
        }
        return parseMarkup(path, text).transform([&element](const std::unique_ptr<Element> &content) {
            for (auto &child : content->children) {
                element.append(std::move(child));
            }
        });
    }

    std::expected<void, LoadError> loadModule(const Element &element, Theme &theme, const QString &path, int depth)
    {
        m_files.append(path);
        const auto loaded = loadChildren(element, theme, depth);
        m_files.removeLast();
        return loaded;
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
    // What has been read of the pictures, by the full name of the file.
    QHash<QString, images::Animation> m_pictures;
    QList<FontFace> m_faces;
    // The files that are being read right now: the layout, and modules inside each other.
    QStringList m_files;
};

// The values an element can use: those of the model, and inside a <repeat> also those of its entry.
class Values
{
public:
    explicit Values(const Model &model) : m_model(&model) { }
    // It is only used while the values around it and the entry exist.
    Values(const Values &around, const QString &entryName, const Model::Entry &entry)
        : m_model(around.m_model), m_around(&around), m_prefix(entryName + u'.'), m_entry(&entry)
    {
    }

    [[nodiscard]] const Model &model() const { return *m_model; }
    [[nodiscard]] QString of(const QString &name) const
    {
        if (m_around == nullptr || m_entry == nullptr) {
            return m_model->texts.value(name);
        }
        if (name.startsWith(m_prefix)) {
            if (const auto found = m_entry->constFind(name.sliced(m_prefix.size())); found != m_entry->cend()) {
                return *found;
            }
        }
        return m_around->of(name);
    }
    [[nodiscard]] RepeatEntries entries() const
    {
        RepeatEntries entries;
        for (const Values *values = this; values->m_entry != nullptr; values = values->m_around) {
            entries.emplace(entries.begin(), values->m_prefix.chopped(1), *values->m_entry);
        }
        return entries;
    }

private:
    const Model *m_model;
    const Values *m_around = nullptr;
    QString m_prefix;
    const Model::Entry *m_entry = nullptr;
};

QString withValues(const QString &text, const Values &values)
{
    // A regular expression would cost more here than the rest of filling in a page.
    const auto isInName = [](QChar letter) {
        return (letter >= u'a' && letter <= u'z') || (letter >= u'0' && letter <= u'9') || letter == u'_'
            || letter == u'.';
    };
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

bool isShown(const Element &element, const Values &values)
{
    return !element.condition || element.condition->holds([&values](const QString &name) { return values.of(name); });
}

std::unique_ptr<Element> fillInElement(const Element &element, const Values &values);
void fillInChildren(const Element &from, const Values &values, Element &to);

void fillInChild(const Element &child, const Values &values, Element &to)
{
    if (child.tag == u"module") {
        fillInChildren(child, values, to);
        return;
    }
    if (child.tag == u"repeat") {
        const QString name = child.attributes.value(u"as"_s);
        const auto entries = values.model().lists.value(child.attributes.value(u"model"_s));
        for (const Model::Entry &entry : entries) {
            fillInChildren(child, Values(values, name, entry), to);
        }
        return;
    }
    if (isShown(child, values)) {
        to.append(fillInElement(child, values));
    }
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
        copy->lazyEntries = std::make_shared<const RepeatEntries>(values.entries());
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

LoadedTheme loadTheme(const QString &folder)
{
    return Loader(folder).load();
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
    // Each points to the one before it, so none may move.
    std::vector<Values> values;
    values.reserve(element.lazyEntries->size() + 1);
    values.emplace_back(model);
    for (const auto &[name, entry] : *element.lazyEntries) {
        values.emplace_back(values.back(), name, entry);
    }
    fillInChildren(*element.source, values.back(), element);
}

} // namespace ao::ui
