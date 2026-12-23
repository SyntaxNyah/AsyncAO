#include "ui/theme.h"

#include "ui/background.h"
#include "ui/condition.h"

#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QImageReader>
#include <QRegularExpression>
#include <QStringDecoder>

#include <algorithm>
#include <optional>
#include <utility>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

bool isOpaque(const QImage &image)
{
    QImage opaque(image.size(), QImage::Format_Alpha8);
    opaque.fill(Qt::black);
    return !image.hasAlphaChannel() || image.convertToFormat(QImage::Format_Alpha8) == opaque;
}

// Without see-through pixels it needs no blending, and these formats are what the graphics card takes unchanged.
QImage readyToDraw(const QImage &image)
{
    return image.convertToFormat(isOpaque(image) ? QImage::Format_RGB32 : QImage::Format_ARGB32_Premultiplied);
}

// What elements look like before any theme says something.
constexpr QStringView baseStyles = u"mascot { display: none; }"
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
            const auto read = readPicture(path);
            if (!read) {
                return std::unexpected(read.error());
            }
            m_pictures.insert(path, *read);
        }
        const MovingPicture picture = m_pictures.value(path);
        theme.images.insert(name, picture.frames.constFirst());
        if (picture.frames.size() > 1) {
            theme.moving.insert(name, picture);
        }
        return {};
    }

    // All frames of an animated picture, and the one frame of any other.
    [[nodiscard]] static std::expected<MovingPicture, QString> readPicture(const QString &path)
    {
        // What delays this short stand for in browsers.
        constexpr int tooShortDelay = 10;
        constexpr int usualDelay = 100;
        constexpr qint64 bytesPerMegabyte = qint64{1024} * 1024;
        // An animation may take as much memory as the largest still picture.
        const qint64 mostBytes = qint64{QImageReader::allocationLimit()} * bytesPerMegabyte;
        QImageReader reader(path);
        const bool isAnimated = reader.supportsAnimation();
        MovingPicture picture;
        qint64 bytes = 0;
        ScreenTime end{0};
        do {
            const QImage frame = reader.read();
            if (frame.isNull()) {
                break;
            }
            picture.frames.append(readyToDraw(frame));
            const int delay = reader.nextImageDelay();
            end += std::chrono::milliseconds(delay > tooShortDelay ? delay : usualDelay);
            picture.ends.append(end);
            bytes += picture.frames.constLast().sizeInBytes();
            if (bytes > mostBytes) {
                return std::unexpected(u"is too large to animate"_s);
            }
        } while (isAnimated && reader.canRead());
        if (picture.frames.isEmpty()) {
            return std::unexpected(u"cannot be read"_s);
        }
        // Negative is for ever, and otherwise it says how often it starts again.
        picture.plays = reader.loopCount() < 0 ? 0 : reader.loopCount() + 1;
        return picture;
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
        const auto nothing = [](const QString & /*name*/) { return QString(); };
        if (const auto condition = evaluate(element.attributes.value(u"if"_s), nothing); !condition) {
            return errorAt(element, condition.error());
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
        for (const auto &[property, value] : declarations->asKeyValueRange()) {
            if (!value.contains(u'{') && !isReadable(property, value)) {
                return u"%1 cannot be %2"_s.arg(property, value);
            }
        }
        return std::nullopt;
    }

    QDir m_folder;
    // What has been read of the pictures, by the full name of the file.
    QHash<QString, MovingPicture> m_pictures;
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

private:
    const Model *m_model;
    const Values *m_around = nullptr;
    QString m_prefix;
    const Model::Entry *m_entry = nullptr;
};

QString withValues(const QString &text, const Values &values)
{
    // Most texts have none, and searching costs more than the rest of filling in a page.
    if (!text.contains(u'{')) {
        return text;
    }
    static const QRegularExpression value(u"\\{([a-z0-9_.]+)\\}"_s);
    QString result;
    qsizetype position = 0;
    for (const QRegularExpressionMatch &match : value.globalMatch(text)) {
        result += QStringView(text).sliced(position, match.capturedStart() - position);
        result += values.of(match.captured(1));
        position = match.capturedEnd();
    }
    return result + QStringView(text).sliced(position);
}

bool isShown(const Element &element, const Values &values)
{
    const auto condition = element.attributes.constFind(u"if"_s);
    // Loading has already refused what cannot be read.
    return condition == element.attributes.cend()
        || evaluate(*condition, [&values](const QString &name) { return values.of(name); }).value_or(false);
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
    copy->classes = element.classes;
    copy->text = withValues(element.text, values);
    for (const auto &[name, value] : element.attributes.asKeyValueRange()) {
        if (!name.startsWith(classPrefix)) {
            copy->attributes.insert(name, withValues(value, values));
        } else if (isTrue(withValues(value, values))) {
            copy->classes.append(name.sliced(classPrefix.size()));
        }
    }
    // The attributes have no order of their own.
    copy->classes.sort();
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

} // namespace ao::ui
