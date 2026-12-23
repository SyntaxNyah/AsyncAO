#include "app/aboutmodel.h"
#include "ui/screen.h"

#include <QElapsedTimer>
#include <QQuickWindow>
#include <QSignalSpy>
#include <QTest>

#include <algorithm>
#include <atomic>
#include <cmath>
#include <functional>
#include <memory>

using ao::ui::ElementItem;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(1280, 720);
// The Go benchmark's window of 2582 by 1390 pixels at 135 %.
constexpr QSize speedWindowSize(1912, 1030);
// Longer than every animation, transition and scroll on the screen.
constexpr int settleMilliseconds = 700;

double median(const QList<double> &values)
{
    QList<double> sorted = values;
    std::ranges::sort(sorted);
    return sorted.at(sorted.size() / 2);
}

} // namespace

// The About screen of the Go client's benchmark, drawn from the same theme files.
class AboutScreenTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void initTestCase();
    void init();
    void cleanup();

    void elementsAreWhereABrowserPutsThem_data();
    void elementsAreWhereABrowserPutsThem();
    void aNarrowWindowUsesItsOwnRules();
    void resizingLeavesNothingBehind();
    void scrollingMovesTheContent();
    void scrollingShowsEverythingInView_data();
    void scrollingShowsEverythingInView();
    void stickyTitlesStayInView();
    void hoveringLiftsACard();
    void clickingALinkAsksForIt();
    void nothingIsDrawnWhileNothingMoves();
    void speed();

private:
    void nextFrame();
    void settle();

    ao::ui::LoadedTheme m_theme;
    std::unique_ptr<QQuickWindow> m_window;
    Screen *m_screen = nullptr;
    // Counted on the render thread, which can still draw one after a test has ended.
    std::atomic<int> m_frames = 0;
};

void AboutScreenTest::initTestCase()
{
    m_theme = ao::ui::loadTheme(QStringLiteral(":/themes/about"));
    QVERIFY(m_theme.has_value());
}

void AboutScreenTest::init()
{
    m_window = std::make_unique<QQuickWindow>();
    m_window->resize(windowSize);
    m_screen = new Screen(*m_theme, QStringLiteral("about"), ao::app::aboutModel(), m_window->contentItem());
    m_screen->setSize(windowSize);
    settle();
}

void AboutScreenTest::cleanup()
{
    m_window.reset();
}

// The window stays hidden, so the test runs its frames itself.
void AboutScreenTest::nextFrame()
{
    Q_EMIT m_window->afterAnimating();
    m_screen->ensurePolished();
}

void AboutScreenTest::settle()
{
    nextFrame();
    QTest::qWait(settleMilliseconds);
    nextFrame();
}

void AboutScreenTest::elementsAreWhereABrowserPutsThem_data()
{
    QTest::addColumn<QString>("id");
    QTest::addColumn<QRectF>("expected");

    // Measured with getBoundingClientRect() in Edge 143, in a window of the same size.
    QTest::newRow("back button") << QStringLiteral("back") << QRectF(1168, 16.5, 88, 38);
    QTest::newRow("hero") << QStringLiteral("about-hero") << QRectF(24, 104, 1232, 229.2);
    QTest::newRow("portrait") << QStringLiteral("mayo") << QRectF(49, 129, 179.2, 179.2);
    QTest::newRow("whole page") << QStringLiteral("reading-column") << QRectF(24, 104, 1232, 2726.19);
}

void AboutScreenTest::elementsAreWhereABrowserPutsThem()
{
    QFETCH(QString, id);
    QFETCH(QRectF, expected);
    constexpr double tolerance = 0.05;

    const ElementItem *item = m_screen->item(id);
    QVERIFY(item != nullptr);

    const QRectF actual(item->mapToScene({0, 0}), item->size());
    const QMarginsF difference(actual.left() - expected.left(), actual.top() - expected.top(),
                               actual.right() - expected.right(), actual.bottom() - expected.bottom());
    for (const double side : {difference.left(), difference.top(), difference.right(), difference.bottom()}) {
        QVERIFY2(std::abs(side) <= tolerance, QTest::toString(actual));
    }
}

void AboutScreenTest::aNarrowWindowUsesItsOwnRules()
{
    constexpr QSizeF narrow(600, 720);
    constexpr double narrowPortrait = 120;

    m_screen->setSize(narrow);
    nextFrame();

    QCOMPARE(m_screen->item(QStringLiteral("mayo"))->width(), narrowPortrait);
}

// What is kept from other sizes must not show: every element ends up where a new screen puts it.
void AboutScreenTest::resizingLeavesNothingBehind()
{
    constexpr double height = 720;
    for (const double width : {600.0, 1280.0, 420.0, 705.0, 695.0, 1000.0}) {
        m_screen->setSize({width, height});
        nextFrame();
    }
    settle();
    Screen fresh(*m_theme, QStringLiteral("about"), ao::app::aboutModel(), m_window->contentItem());
    fresh.setSize(m_screen->size());
    fresh.ensurePolished();
    QTest::qWait(settleMilliseconds);
    Q_EMIT m_window->afterAnimating();

    const QList<ElementItem *> resized = m_screen->findChildren<ElementItem *>();
    const QList<ElementItem *> expected = fresh.findChildren<ElementItem *>();
    QCOMPARE(resized.size(), expected.size());
    QVERIFY(!resized.isEmpty());
    for (qsizetype i = 0; i < resized.size(); ++i) {
        QCOMPARE(resized.at(i)->mapToScene({0, 0}), expected.at(i)->mapToScene({0, 0}));
        QCOMPARE(resized.at(i)->size(), expected.at(i)->size());
    }
}

void AboutScreenTest::scrollingMovesTheContent()
{
    const ElementItem *content = m_screen->item(QStringLiteral("reading-column"));
    const double before = content->mapToScene({0, 0}).y();
    constexpr double distance = 900;

    m_screen->scrollBy(distance);
    settle();
    QCOMPARE(content->mapToScene({0, 0}).y(), before - distance);

    constexpr double farUp = -100'000;
    m_screen->scrollBy(farUp);
    settle();
    QCOMPARE(content->mapToScene({0, 0}).y(), before);
}

void AboutScreenTest::scrollingShowsEverythingInView_data()
{
    QTest::addColumn<QList<double>>("steps");
    QTest::newRow("a little") << QList<double>{150};
    QTest::newRow("far at once") << QList<double>{900};
    QTest::newRow("there and back") << QList<double>{2000, -1400};
}

// Elements out of view are skipped. A window high enough for the whole page skips none, so both must look the same.
void AboutScreenTest::scrollingShowsEverythingInView()
{
    QFETCH(QList<double>, steps);
    constexpr int wholePage = 3400;
    constexpr int thumbWidth = 8;
    const int top = static_cast<int>(m_screen->item(QStringLiteral("back"))->parentItem()->height()) + 1;

    QQuickWindow tall;
    tall.resize(windowSize.width(), wholePage);
    Screen whole(*m_theme, QStringLiteral("about"), ao::app::aboutModel(), tall.contentItem());
    whole.setSize(tall.size());
    whole.ensurePolished();
    double position = 0;
    for (const double step : steps) {
        m_screen->scrollBy(step);
        settle();
        position += step;
    }
    Q_EMIT tall.afterAnimating();

    const QImage scrolled = m_window->grabWindow();
    const QImage expected = tall.grabWindow();
    QVERIFY(!scrolled.isNull());
    QVERIFY(!expected.isNull());
    const double ratio = scrolled.devicePixelRatio();
    const auto part = [ratio](int y) {
        const QRectF area(0, y, windowSize.width() - thumbWidth, windowSize.height() - y);
        return QRectF(area.topLeft() * ratio, area.size() * ratio).toRect();
    };
    const QRect shown = part(top);
    const QRect same = shown.translated(0, qRound(position * ratio));
    // Edges of rounded corners can round differently at another place; anything missing is far more pixels than this.
    constexpr int rounding = 2;
    constexpr int fewPixels = 40;
    int different = 0;
    for (int y = 0; y < shown.height(); ++y) {
        for (int x = 0; x < shown.width(); ++x) {
            const QColor actual = scrolled.pixelColor(shown.topLeft() + QPoint(x, y));
            const QColor wanted = expected.pixelColor(same.topLeft() + QPoint(x, y));
            const bool isSame = std::abs(actual.red() - wanted.red()) <= rounding
                && std::abs(actual.green() - wanted.green()) <= rounding
                && std::abs(actual.blue() - wanted.blue()) <= rounding;
            different += isSame ? 0 : 1;
        }
    }
    QVERIFY2(different <= fewPixels, qPrintable(QStringLiteral("%1 pixels differ").arg(different)));
}

void AboutScreenTest::stickyTitlesStayInView()
{
    constexpr double distance = 2600;
    const double listTop = m_screen->item(QStringLiteral("back"))->parentItem()->height();

    m_screen->scrollBy(distance);
    settle();

    const auto isTitleAtTop = [listTop](const QQuickItem *item) {
        return item->objectName() == u"span|card-title|" && qFuzzyCompare(item->mapToScene({0, 0}).y(), listTop);
    };
    const std::function<bool(const QQuickItem *)> anyIn = [&](const QQuickItem *item) {
        const auto children = item->childItems();
        return isTitleAtTop(item) || std::ranges::any_of(children, anyIn);
    };
    QVERIFY(anyIn(m_screen));
}

void AboutScreenTest::hoveringLiftsACard()
{
    ElementItem *back = m_screen->item(QStringLiteral("link-asyncao"));
    const double before = back->mapToScene({0, 0}).y();
    constexpr double lift = 2;

    QHoverEvent enter(QEvent::HoverEnter, {1, 1}, {1, 1}, {-1, -1});
    QCoreApplication::sendEvent(back, &enter);
    nextFrame();
    QVERIFY(back->mapToScene({0, 0}).y() > before - lift);
    settle();
    constexpr double tolerance = 0.01;
    QVERIFY(std::abs(back->mapToScene({0, 0}).y() - (before - lift)) < tolerance);
}

void AboutScreenTest::clickingALinkAsksForIt()
{
    const QSignalSpy actions(m_screen, &Screen::actionRequested);
    ElementItem *link = m_screen->item(QStringLiteral("link-asyncao"));

    Q_EMIT link->clicked();

    QCOMPARE(actions.count(), 1);
    QCOMPARE(actions.constFirst().constFirst().toString(),
             QStringLiteral("about.open(https://github.com/SyntaxNyah/AsyncAO)"));
}

void AboutScreenTest::nothingIsDrawnWhileNothingMoves()
{
    connect(m_window.get(), &QQuickWindow::frameSwapped, this, [this] { ++m_frames; }, Qt::DirectConnection);
    // Someone working on the same computer must not scroll it by accident.
    m_window->setFlags(Qt::Window | Qt::WindowTransparentForInput | Qt::WindowDoesNotAcceptFocus);
    m_window->show();
    if (!QTest::qWaitForWindowExposed(m_window.get())) {
        QSKIP("this session cannot show windows, for example over SSH");
    }
    QTest::qWait(settleMilliseconds);

    m_frames = 0;
    constexpr double distance = 300;
    m_screen->scrollBy(distance);
    QTest::qWait(settleMilliseconds);
    if (m_frames == 0) {
        QSKIP("this desktop shows no frames, for example because it is locked");
    }
    m_frames = 0;
    QTest::qWait(settleMilliseconds);

    QCOMPARE(m_frames.load(), 0);
}

// Prints the GUI thread's time for what the plan sets targets for.
void AboutScreenTest::speed()
{
    constexpr int rounds = 101;
    constexpr double nanosecondsPerMillisecond = 1'000'000;
    const auto measure = [](const std::function<void()> &work) {
        QList<double> times;
        for (int i = 0; i < rounds; ++i) {
            QElapsedTimer timer;
            timer.start();
            work();
            times.append(static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond);
        }
        return median(times);
    };

    const double load = measure([this] { m_theme = ao::ui::loadTheme(QStringLiteral(":/themes/about")); });
    m_window->resize(speedWindowSize);
    m_screen->setVisible(false);
    // Handing over is when the render thread takes the text, shapes and pictures while the GUI thread waits.
    QElapsedTimer opening;
    QList<double> buildTimes;
    QElapsedTimer handingOver;
    QList<double> handOverTimes;
    connect(
        m_window.get(), &QQuickWindow::beforeSynchronizing, m_window.get(), [&handingOver] { handingOver.start(); },
        Qt::DirectConnection);
    connect(
        m_window.get(), &QQuickWindow::afterSynchronizing, m_window.get(),
        [&] { handOverTimes.append(static_cast<double>(handingOver.nsecsElapsed()) / nanosecondsPerMillisecond); },
        Qt::DirectConnection);
    constexpr int openRounds = 21;
    for (int i = 0; i < openRounds; ++i) {
        opening.start();
        Screen screen(*m_theme, QStringLiteral("about"), ao::app::aboutModel(), m_window->contentItem());
        screen.setSize(speedWindowSize);
        screen.ensurePolished();
        buildTimes.append(static_cast<double>(opening.nsecsElapsed()) / nanosecondsPerMillisecond);
        (void)m_window->grabWindow();
    }
    const double open = median(buildTimes);
    const double handOver = median(handOverTimes);
    m_screen->setVisible(true);
    double width = speedWindowSize.width();
    const double resize = measure([this, &width] {
        m_screen->setSize({++width, static_cast<double>(speedWindowSize.height())});
        m_screen->ensurePolished();
    });
    // The theme's @media rules switch at 700 pixels, so everything gets new styles and most text new lines.
    bool isNarrow = false;
    const double switchRules = measure([this, &isNarrow] {
        isNarrow = !isNarrow;
        constexpr double narrow = 690;
        constexpr double wide = 710;
        m_screen->setSize({isNarrow ? narrow : wide, static_cast<double>(speedWindowSize.height())});
        m_screen->ensurePolished();
    });
    m_screen->setSize(speedWindowSize);
    settle();
    // Far enough into the movement that every step really moves something.
    constexpr int stepMilliseconds = 10;
    QList<double> steps;
    double direction = 1;
    for (int i = 0; i < rounds; ++i) {
        constexpr double distance = 500;
        m_screen->scrollBy(direction * distance);
        direction = -direction;
        QTest::qWait(stepMilliseconds);
        QElapsedTimer timer;
        timer.start();
        Q_EMIT m_window->afterAnimating();
        steps.append(static_cast<double>(timer.nsecsElapsed()) / nanosecondsPerMillisecond);
    }
    const double scroll = median(steps);
    ElementItem *link = m_screen->item(QStringLiteral("link-asyncao"));
    bool isInside = false;
    const double hover = measure([&] {
        isInside = !isInside;
        QHoverEvent event(isInside ? QEvent::HoverEnter : QEvent::HoverLeave, {1, 1}, {1, 1}, {-1, -1});
        QCoreApplication::sendEvent(link, &event);
        Q_EMIT m_window->afterAnimating();
    });
    int count = 0;
    m_screen->setValue(QStringLiteral("about.has_graphics"), QStringLiteral("true"));
    m_screen->ensurePolished();
    const double newText = measure([this, &count] {
        m_screen->setValue(QStringLiteral("about.graphics"), QString::number(++count));
        m_screen->ensurePolished();
    });
    const double showAndHide = measure([this, &count] {
        const bool isShown = ++count % 2 == 0;
        m_screen->setValue(QStringLiteral("about.has_graphics"), isShown ? QStringLiteral("true") : QString());
        m_screen->ensurePolished();
    });

    qInfo().nospace() << "load theme " << load << " ms, build screen " << open << " ms, hand it over " << handOver
                      << " ms, resize " << resize << " ms, switch rules " << switchRules << " ms, scroll step "
                      << scroll << " ms, hover step " << hover << " ms, new text " << newText << " ms, show or hide "
                      << showAndHide << " ms";
}

QTEST_MAIN(AboutScreenTest)
#include "tst_aboutscreen.moc"
