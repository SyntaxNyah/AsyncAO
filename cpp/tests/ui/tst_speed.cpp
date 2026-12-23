#include "ui/screen.h"
#include "ui/theme.h"

#include <QElapsedTimer>
#include <QFile>
#include <QMouseEvent>
#include <QQuickRenderControl>
#include <QQuickRenderTarget>
#include <QQuickWindow>
#include <QTemporaryDir>
#include <QTest>

#include <algorithm>
#include <memory>
#include <rhi/qrhi.h>
#include <utility>

using namespace Qt::StringLiterals;
using ao::ui::ElementItem;
using ao::ui::loadTheme;
using ao::ui::Model;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(1280, 800);

// How many entries each list has. Enough to run every step; for times, set ASYNCAO_SPEED_ENTRIES, such as to 15000.
int entryCount()
{
    constexpr int enough = 60;
    const int wanted = qEnvironmentVariableIntValue("ASYNCAO_SPEED_ENTRIES");
    return wanted > 0 ? wanted : enough;
}

} // namespace

// How long a page with very many elements takes for everything that happens to it, for each kind of element.
class SpeedTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();

    void lists_data();
    void lists();
    void longTexts_data();
    void longTexts();
    void longSelect();
    void manyRules();

private:
    void show(const QString &content, const QString &css, const Model &model);
    // Everything that happens for one frame, until the graphics card has it.
    void frame();
    void movePointer(QPointF position);
    template<typename Step> void time(const char *what, Step step);

    std::unique_ptr<QTemporaryDir> m_folder;
    ao::ui::LoadedTheme m_theme;
    std::unique_ptr<QQuickRenderControl> m_control;
    std::unique_ptr<QQuickWindow> m_window;
    std::unique_ptr<QRhiTexture> m_texture;
    std::unique_ptr<QRhiRenderBuffer> m_depth;
    std::unique_ptr<QRhiRenderPassDescriptor> m_pass;
    std::unique_ptr<QRhiTextureRenderTarget> m_target;
    QImage m_image;
    // Belongs to the window.
    Screen *m_screen = nullptr;
};

void SpeedTest::init()
{
    m_control = std::make_unique<QQuickRenderControl>();
    m_window = std::make_unique<QQuickWindow>(m_control.get());
    m_window->setGeometry(QRect({0, 0}, windowSize));
    m_window->contentItem()->setSize(windowSize);
    if (!m_control->initialize()) {
        m_image = QImage(windowSize, QImage::Format_ARGB32_Premultiplied);
        m_window->setRenderTarget(QQuickRenderTarget::fromPaintDevice(&m_image));
        return;
    }
    QRhi *rhi = m_control->rhi();
    m_texture.reset(rhi->newTexture(QRhiTexture::RGBA8, windowSize, 1, QRhiTexture::RenderTarget));
    m_depth.reset(rhi->newRenderBuffer(QRhiRenderBuffer::DepthStencil, windowSize));
    QVERIFY(m_texture->create() && m_depth->create());
    m_target.reset(rhi->newTextureRenderTarget({QRhiColorAttachment(m_texture.get()), m_depth.get()}));
    m_pass.reset(m_target->newCompatibleRenderPassDescriptor());
    m_target->setRenderPassDescriptor(m_pass.get());
    QVERIFY(m_target->create());
    m_window->setRenderTarget(QQuickRenderTarget::fromRhiRenderTarget(m_target.get()));
}

void SpeedTest::cleanup()
{
    m_target.reset();
    m_pass.reset();
    m_depth.reset();
    m_texture.reset();
    m_window.reset();
    m_control.reset();
    m_screen = nullptr;
}

void SpeedTest::frame()
{
    Q_EMIT m_window->afterAnimating();
    m_control->polishItems();
    m_control->beginFrame();
    m_control->sync();
    m_control->render();
    m_control->endFrame();
}

void SpeedTest::movePointer(QPointF position)
{
    QMouseEvent event(QEvent::MouseMove, position, position, Qt::NoButton, Qt::NoButton, Qt::NoModifier);
    QCoreApplication::sendEvent(m_window.get(), &event);
}

template<typename Step> void SpeedTest::time(const char *what, Step step)
{
    constexpr double nanosecondsPerMillisecond = 1'000'000;
    QElapsedTimer timer;
    timer.start();
    step();
    const char *kind = QTest::currentDataTag() != nullptr ? QTest::currentDataTag() : QTest::currentTestFunction();
    qInfo().noquote().nospace() << "SPEED|" << kind << '|' << what << '|'
                                << static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond;
}

void SpeedTest::show(const QString &content, const QString &css, const Model &model)
{
    m_folder = std::make_unique<QTemporaryDir>();
    const auto write = [this](const QString &name, const QString &text) {
        QFile file(m_folder->filePath(name));
        return file.open(QIODevice::WriteOnly) && file.write(text.toUtf8()) >= 0;
    };
    QVERIFY(write(u"style.css"_s, u"screen { display: block; font-size: 15px; } "_s + css));
    QVERIFY(write(u"layout.html"_s,
                  u"<html><head><link href=\"style.css\"></head><body><screen name=\"test\">"_s + content
                      + u"</screen></body></html>"_s));
    time("load", [this] { m_theme = loadTheme(m_folder->path()); });
    QVERIFY2(m_theme.has_value(), m_theme.has_value() ? "" : qPrintable(m_theme.error().message));
    time("open", [this, &model] {
        m_screen = new Screen(*m_theme, u"test"_s, model, m_window->contentItem());
        m_screen->setSize(windowSize);
        m_screen->ensurePolished();
    });
    time("first frame", [this] { frame(); });
    frame();
    time("idle frame", [this] { frame(); });
}

void SpeedTest::lists_data()
{
    QTest::addColumn<QString>("entry");
    QTest::addColumn<QString>("css");

    const QString row = u".e { height: 24px } .e.on { color: #ff0000 } "_s;
    QTest::newRow("text") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s << row;
    const QString card
        = u"<div class=\"e\" class.on=\"{e.on}\"%1><div class=\"i\"></div><div class=\"n\">{e.name}</div>"
          "<div class=\"m\">{e.on}</div></div>"_s;
    const QString cards = u".e { display: flex; gap: 6px; height: 40px; padding: 4px; border: 1px solid #888888; "
                          "border-radius: 6px; background: #222222 } .e:hover { background: #444444 } .e.on { "
                          "background: #663333 } .i { width: 30px; background: #888888 } .n { flex: 1 } "_s;
    QTest::newRow("card") << card.arg(QString()) << cards;
    QTest::newRow("lazy card") << card.arg(u" lazy=\"yes\""_s) << cards;
    QTest::newRow("card grid") << card.arg(QString())
                               << cards
            + u"#list { display: grid; gap: 8px; "
              "grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)) }"_s;
    QTest::newRow("card wrap") << card.arg(QString())
                               << cards + u"#list { display: flex; flex-wrap: wrap; gap: 8px } .e { width: 150px }"_s;
    QTest::newRow("height by content")
        << u"<div class=\"e\" class.on=\"{e.on}\"><div>{e.name}</div><div>second</div></div>"_s
        << u".e { padding: 4px } .e.on { color: #ff0000 }"_s;
    QTest::newRow("mixed text")
        << u"<div class=\"e\" class.on=\"{e.on}\">The <b>{e.name}</b> says <i>something</i></div>"_s << row;
    QTest::newRow("button") << u"<button class=\"e\" class.on=\"{e.on}\" on-click=\"a\">{e.name}</button>"_s
                            << u".e { display: block; padding: 6px 10px; border-radius: 6px; background: #334455; "
                               "box-shadow: 0 2px 6px #000000; transition: background-color 0.1s } .e:hover { "
                               "background-color: #556677 } .e.on { background-color: #775566 }"_s;
    QTest::newRow("text field") << u"<input class=\"e\" class.on=\"{e.on}\" bind=\"{e.key}\">"_s << row;
    QTest::newRow("text area") << u"<textarea class=\"e\" class.on=\"{e.on}\" bind=\"{e.key}\"></textarea>"_s << row;
    QTest::newRow("checkbox") << u"<input type=\"checkbox\" class=\"e\" class.on=\"{e.on}\" bind=\"{e.key}\">"_s << row;
    QTest::newRow("slider") << u"<input type=\"range\" class=\"e\" class.on=\"{e.on}\" bind=\"{e.key}\">"_s << row;
    QTest::newRow("select")
        << u"<select class=\"e\" class.on=\"{e.on}\" bind=\"{e.key}\"><option value=\"a\">One</option>"
           "<option value=\"b\">Two</option></select>"_s
        << row;
    QTest::newRow("picture") << u"<img class=\"e\" class.on=\"{e.on}\" asset=\"{e.key}\">"_s
                             << row + u".e { width: 24px }"_s;
    QTest::newRow("gradient") << u"<div class=\"e\" class.on=\"{e.on}\"></div>"_s
                              << row + u".e { background: linear-gradient(#ff0000, #0000ff) } .e.on { opacity: 0.5 }"_s;
    QTest::newRow("filter") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                            << row + u".e { filter: blur(1px) }"_s;
    QTest::newRow("clip-path") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                               << row + u".e { clip-path: circle(40px) }"_s;
    QTest::newRow("transform") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                               << row + u".e { transform: rotate(1deg) }"_s;
    QTest::newRow("animation") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                               << row + u".e { animation: a 1s infinite } @keyframes a { to { opacity: 0.5 } }"_s;
    QTest::newRow("z-index") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                             << row + u".e { position: relative; z-index: 1 } .e.on { z-index: 2 }"_s;
    QTest::newRow("absolute") << u"<div class=\"e\" class.on=\"{e.on}\"><div class=\"a\">{e.name}</div></div>"_s
                              << row + u".e { position: relative } .a { position: absolute; left: 20px; top: 2px }"_s;
    QTest::newRow("overflow") << u"<div class=\"e\" class.on=\"{e.on}\"><div class=\"a\">{e.name}</div></div>"_s
                              << row + u".e { overflow: auto } .a { height: 60px }"_s;
    QTest::newRow("sticky") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                            << row + u".e { position: sticky; top: 0 }"_s;
    QTest::newRow("has") << u"<div class=\"e\"><div class=\"n\" class.on=\"{e.on}\">{e.name}</div></div>"_s
                         << u".e { height: 24px } .e:has(.on) { color: #ff0000 } #list:has(.on) { color: #00ff00 }"_s;
    QTest::newRow("neighbours") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                                << row
            + u".e:nth-child(2n) { background: #222222 } .e.on ~ .e { color: #00ff00 } "
              ".e:last-child { color: #0000ff }"_s;
    QTest::newRow("container") << u"<div class=\"e\" class.on=\"{e.on}\"><div class=\"n\">{e.name}</div></div>"_s
                               << row
            + u".e { container-type: inline-size } @container (min-width: 1300px) { .n { "
              "color: #00ff00 } }"_s;
    QTest::newRow("generated") << u"<div class=\"e\" class.on=\"{e.on}\">{e.name}</div>"_s
                               << row
            + u".e::before { content: '- ' } .e::after { content: ''; display: block; "
              "position: absolute; width: 4px; height: 4px; background: #ff0000 }"_s;
}

void SpeedTest::lists()
{
    QFETCH(QString, entry);
    QFETCH(QString, css);

    const int count = entryCount();
    Model model;
    QList<Model::Entry> &entries = model.lists[u"entries"_s];
    for (int i = 0; i < count; ++i) {
        const QString number = QString::number(i);
        entries.append({{u"key"_s, u"k"_s + number}, {u"name"_s, u"Entry "_s + number}, {u"on"_s, {}}});
    }
    show(u"<div id=\"list\" class.wide=\"{wide}\"><repeat model=\"entries\" as=\"e\">"_s + entry + u"</repeat></div>"_s,
         u"#list { height: 800px; overflow-y: auto } #list.wide { letter-spacing: 1px } "_s + css, model);
    const auto follow = [this, &model] {
        m_screen->setModel(model);
        frame();
    };

    movePointer(QPointF(20, 20));
    frame();
    time("pointer to another entry", [this] {
        movePointer(QPointF(20, 100));
        frame();
    });
    // As far as a page has to go for the last entry.
    time("twenty frames of scrolling", [this] {
        constexpr int frames = 20;
        constexpr double step = 120;
        for (int i = 0; i < frames; ++i) {
            m_screen->scrollBy(step);
            frame();
        }
    });
    time("jump to the middle", [this, count] {
        constexpr double entryHeight = 12;
        m_screen->scrollBy(count * entryHeight);
        constexpr int longerThanScrolling = 250;
        QTest::qWait(longerThanScrolling);
        frame();
    });
    frame();
    entries[1].insert(u"name"_s, u"Another"_s);
    time("another text", follow);
    entries[2].insert(u"on"_s, u"true"_s);
    time("a class on one", follow);
    entries.prepend(Model::Entry{{u"key"_s, u"new"_s}, {u"name"_s, u"New"_s}, {u"on"_s, {}}});
    time("one more in front", follow);
    entries.removeFirst();
    time("the first one goes", follow);
    for (Model::Entry &one : entries) {
        one.insert(u"on"_s, u"true"_s);
    }
    time("a class on all", follow);
    model.texts.insert(u"wide"_s, u"true"_s);
    time("a class on the list", follow);
    std::ranges::reverse(entries);
    time("the other way round", follow);
    time("another width", [this] {
        m_screen->setSize(windowSize - QSize(100, 0));
        frame();
    });
    entries.remove(count / 2, count - (count / 2));
    time("half of them go", follow);
    const QList<Model::Entry> half = std::exchange(entries, {});
    time("all go", follow);
    entries = half;
    time("half come back", follow);
    time("close", [this] {
        delete m_screen;
        m_screen = nullptr;
        frame();
    });
}

void SpeedTest::longTexts_data()
{
    QTest::addColumn<QString>("content");
    QTest::addColumn<QString>("unit");

    QTest::newRow("long paragraph") << u"<div>%1</div>"_s << u"word "_s;
    QTest::newRow("long mixed paragraph") << u"<div>%1</div>"_s << u"word <b>two</b> "_s;
    QTest::newRow("long balanced paragraph") << u"<div style=\"text-wrap: balance\">%1</div>"_s << u"word "_s;
    QTest::newRow("many lines") << u"<div style=\"white-space: pre\">%1</div>"_s << u"a line\n"_s;
    QTest::newRow("long clamped paragraph")
        << u"<div style=\"-webkit-line-clamp: 3; overflow: hidden\">%1</div>"_s << u"word "_s;
    QTest::newRow("paragraph with a shadow") << u"<div style=\"text-shadow: 0 0 4px #ff0000\">%1</div>"_s << u"word "_s;
}

void SpeedTest::longTexts()
{
    QFETCH(QString, content);
    QFETCH(QString, unit);

    show(u"<div id=\"list\" class.wide=\"{wide}\">"_s + content.arg(unit.repeated(entryCount())) + u"</div>"_s,
         u"#list { height: 800px; overflow-y: auto } #list.wide { color: #ff0000 }"_s, {});
    time("twenty frames of scrolling", [this] {
        constexpr int frames = 20;
        constexpr double step = 120;
        for (int i = 0; i < frames; ++i) {
            m_screen->scrollBy(step);
            frame();
        }
    });
    time("another colour", [this] {
        m_screen->setModel({.texts = {{u"wide"_s, u"true"_s}}, .lists = {}});
        frame();
    });
    time("another width", [this] {
        m_screen->setSize(windowSize - QSize(100, 0));
        frame();
    });
}

void SpeedTest::longSelect()
{
    Model model;
    for (int i = 0; i < entryCount(); ++i) {
        const QString number = QString::number(i);
        model.lists[u"entries"_s].append({{u"key"_s, u"k"_s + number}, {u"name"_s, u"Entry "_s + number}});
    }
    model.texts.insert(u"picked"_s, u"k3"_s);
    show(u"<select id=\"s\" bind=\"picked\"><repeat model=\"entries\" as=\"e\"><option "
         u"value=\"{e.key}\">{e.name}</option>"
         "</repeat></select>"_s,
         u"select { width: 300px; height: 30px } options { max-height: 300px; overflow-y: auto }"_s, model);
    const auto click = [this](QPointF place) {
        for (const auto type : {QEvent::MouseButtonPress, QEvent::MouseButtonRelease}) {
            const auto held = type == QEvent::MouseButtonPress ? Qt::LeftButton : Qt::NoButton;
            QMouseEvent event(type, place, place, Qt::LeftButton, held, Qt::NoModifier);
            QCoreApplication::sendEvent(m_window.get(), &event);
        }
        frame();
    };
    time("list opens", [&click] { click(QPointF(20, 15)); });
    time("pointer to another entry", [this] {
        movePointer(QPointF(20, 100));
        frame();
    });
    time("picking", [&click] { click(QPointF(20, 100)); });
    time("list opens again", [&click] { click(QPointF(20, 15)); });
    model.texts.insert(u"picked"_s, u"k%1"_s.arg(entryCount() - 1));
    time("another value", [this, &model] {
        m_screen->setModel(model);
        frame();
    });
}

void SpeedTest::manyRules()
{
    QString css;
    QString content;
    constexpr int elements = 200;
    for (int i = 0; i < entryCount(); ++i) {
        css += u".r%1 { color: #ff0000 } .p .r%1:hover { color: #00ff00 } "_s.arg(i);
    }
    for (int i = 0; i < elements; ++i) {
        content += u"<div class=\"r%1\">Text</div>"_s.arg(i);
    }
    show(u"<div class=\"p\" class.wide=\"{wide}\">"_s + content + u"</div>"_s, css, {});
    time("a class on the list", [this] {
        m_screen->setModel({.texts = {{u"wide"_s, u"true"_s}}, .lists = {}});
        frame();
    });
}

QTEST_MAIN(SpeedTest)

#include "tst_speed.moc"
