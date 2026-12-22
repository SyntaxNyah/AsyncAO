#include "ui/theme.h"

#include <QDir>
#include <QFile>
#include <QRegularExpression>

#include <algorithm>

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
constexpr QStringView baseStyles = u"mascot { display: none; }";

std::expected<QString, LoadError> readFile(const QString &path)
{
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly)) {
        return std::unexpected(LoadError{.file = path, .line = 0, .message = file.errorString()});
    }
    return QString::fromUtf8(file.readAll());
}

class Loader
{
public:
    explicit Loader(const QString &folder) : m_folder(folder) { }

    LoadedTheme load()
    {
        auto theme = std::make_shared<Theme>();
        const QString layoutPath = m_folder.filePath(u"layout.html"_s);
        auto layout = readFile(layoutPath).and_then([&layoutPath](const QString &source) {
            return parseMarkup(layoutPath, source);
        });
        if (!layout) {
            return std::unexpected(layout.error());
        }
        theme->layout = std::move(*layout);

        const auto loaded = theme->styles.add(u"base styles"_s, baseStyles.toString()).and_then([this, &theme] {
            return loadParts(*theme->layout, *theme);
        });
        if (!loaded) {
            return std::unexpected(loaded.error());
        }
        theme->styles.sortBySpecificity();
        return theme;
    }

private:
    std::expected<void, LoadError> loadParts(Element &element, Theme &theme)
    {
        if (element.tag == u"link") {
            const QString path = m_folder.filePath(element.attributes.value(u"href"_s));
            return readFile(path).and_then(
                [&theme, &path](const QString &source) { return theme.styles.add(path, source); });
        }
        if (element.tag == u"img") {
            return loadImage(element.attributes.value(u"src"_s), theme);
        }
        if (element.tag == u"module") {
            const QString path = m_folder.filePath(element.attributes.value(u"src"_s));
            auto content
                = readFile(path).and_then([&path](const QString &source) { return parseMarkup(path, source); });
            if (!content) {
                return std::unexpected(content.error());
            }
            for (auto &child : (*content)->children) {
                element.append(std::move(child));
            }
        }
        for (const auto &child : element.children) {
            if (const auto loaded = loadParts(*child, theme); !loaded) {
                return loaded;
            }
        }
        return {};
    }

    std::expected<void, LoadError> loadImage(const QString &source, Theme &theme)
    {
        const QString path = m_folder.filePath(source);
        const QImage image(path);
        if (image.isNull()) {
            return std::unexpected(LoadError{.file = path, .line = 0, .message = u"the image cannot be read"_s});
        }
        theme.images.insert(source, readyToDraw(image));
        return {};
    }

    QDir m_folder;
};

QString withValues(QString text, const Model &model)
{
    static const QRegularExpression value(u"\\{([a-z0-9_.]+)\\}"_s);
    qsizetype position = 0;
    for (auto match = value.match(text); match.hasMatch(); match = value.match(text, position)) {
        const QString replacement = model.texts.value(match.captured(1));
        text.replace(match.capturedStart(), match.capturedLength(), replacement);
        position = match.capturedStart() + replacement.size();
    }
    return text;
}

bool isShown(const Element &element, const Model &model)
{
    const QString condition = element.attributes.value(u"if"_s);
    const QStringList names = condition.split(u"&&"_s, Qt::SkipEmptyParts);
    return std::ranges::all_of(names,
                               [&model](const QString &name) { return !model.texts.value(name.trimmed()).isEmpty(); });
}

void fillInChildren(const Element &from, const Model &model, Element &to);

void fillInChild(const Element &child, const Model &model, Element &to)
{
    if (child.tag == u"module") {
        fillInChildren(child, model, to);
        return;
    }
    if (child.tag == u"repeat") {
        const QString name = child.attributes.value(u"as"_s);
        const auto entries = model.lists.value(child.attributes.value(u"model"_s));
        for (const Model::Entry &entry : entries) {
            Model entryModel = model;
            for (const auto &[key, text] : entry.asKeyValueRange()) {
                entryModel.texts.insert(name + u'.' + key, text);
            }
            fillInChildren(child, entryModel, to);
        }
        return;
    }
    if (isShown(child, model)) {
        to.append(fillIn(child, model));
    }
}

void fillInChildren(const Element &from, const Model &model, Element &to)
{
    for (const auto &child : from.children) {
        fillInChild(*child, model, to);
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

LoadedTheme loadTheme(const QString &folder)
{
    return Loader(folder).load();
}

std::unique_ptr<Element> fillIn(const Element &element, const Model &model)
{
    auto copy = std::make_unique<Element>();
    copy->tag = element.tag;
    copy->id = element.id;
    copy->classes = element.classes;
    copy->text = withValues(element.text, model);
    for (const auto &[name, value] : element.attributes.asKeyValueRange()) {
        copy->attributes.insert(name, withValues(value, model));
    }
    fillInChildren(element, model, *copy);
    return copy;
}

} // namespace ao::ui
