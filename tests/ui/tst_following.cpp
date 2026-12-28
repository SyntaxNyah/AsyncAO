// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/screen.h"
#include "ui/theme.h"

#include <QDir>
#include <QFile>
#include <QFontDatabase>
#include <QGuiApplication>
#include <QImage>
#include <QQuickWindow>
#include <QRandomGenerator>
#include <QStyleHints>
#include <QTemporaryDir>
#include <QTest>

#include <algorithm>
#include <initializer_list>

using namespace Qt::StringLiterals;
using ao::ui::loadTheme;
using ao::ui::Model;
using ao::ui::Screen;

namespace {

constexpr QSize windowSize(400, 300);

const auto styles = [] {
    return u"screen { display: block; font-size: 15px; background: #123; color: #fff; }"
           u".list { display: flex; flex-wrap: wrap; gap: 4px; } .list.grid { display: grid; grid-template-columns: "
           u"1fr "
           u"1fr; }"
           ".p { padding: 3px; background: #238; border-radius: 6px; } .p:first-child { width: 90px; } .p + .p { "
           "margin-left: 5px; } .muted { opacity: 0.5; background: #c33; }"
           ".muted::before { content: \"m\"; } .line { width: 7px; height: 3px; background: #3c3; margin-top: -8px; } "
           ".p:last-child { height: 40px; }"
           ".head { position: sticky; top: 0px; } input:disabled { height: 33px; } .grid .muted { filter: blur(2px); }"
           "textarea { width: 120px; height: 50px; } input[type=range]::thumb { background: #f80; }"_s;
};

const auto page = [] {
    return u"<div class=\"head\" if=\"head\">{head}<div if=\"extra\">!</div></div>"
           "<div class=\"list\" class.grid=\"{mode}\"><repeat model=\"players\" as=\"p\">"
           "<div class=\"p\" class.muted=\"{p.muted}\"><div>{p.name}</div><div if=\"!p.muted && wide\">ok</div></div>"
           "<div class=\"line\" if=\"extra\"></div></repeat></div>"
           "<select bind=\"pick\" if=\"wide || mode == 'grid'\"><option value=\"one\">One</option>"
           "<option value=\"two\" if=\"extra\">Two</option></select><input bind=\"pick\" disabled=\"{extra}\">"
           "<input bind=\"hint\" placeholder=\"{head} here\"><textarea bind=\"note\" placeholder=\"{mode}\"></textarea>"
           "<input type=\"range\" bind=\"slide\" min=\"0\" max=\"10\" step=\"2\" if=\"!extra\">"_s;
};

} // namespace

namespace {

// Everything visible, in the order in which it is drawn, with its place and size.
void describe(const QQuickItem &item, const QQuickItem &screen, QStringList &result)
{
    QList<QQuickItem *> children = item.childItems();
    std::ranges::stable_sort(children, {}, &QQuickItem::z);
    for (const QQuickItem *child : std::as_const(children)) {
        if (!child->isVisible()) {
            continue;
        }
        if (!child->objectName().isEmpty()) {
            const QRectF rect = child->mapRectToItem(&screen, QRectF({0, 0}, child->size()));
            result.append(u"%1 %2 %3 %4 %5"_s.arg(child->objectName())
                              .arg(rect.x())
                              .arg(rect.y())
                              .arg(rect.width())
                              .arg(rect.height()));
        }
        describe(*child, screen, result);
    }
}

// Where the fields of the page are, in the pixels of a picture of it.
void findFields(const QQuickItem &item, double scale, QList<QRectF> &result)
{
    for (const QQuickItem *child : item.childItems()) {
        if (child->inherits("QQuickTextInput") || child->inherits("QQuickTextEdit")) {
            const QRectF place = child->mapRectToScene(QRectF({0, 0}, child->size()));
            result.append({place.topLeft() * scale, place.size() * scale});
        }
        findFields(*child, scale, result);
    }
}

// Qt draws the edge of a letter in a field in one of two ways, from one run or one text item to the next, although the
// page and every position on it are the same. Allowed is just that: a few pixels in one column inside one field.
bool isSamePicture(const QImage &picture, const QImage &expected, const Screen &screen)
{
    constexpr qsizetype mostEdgePixels = 4;
    if (picture.size() != expected.size()) {
        return false;
    }
    QList<QPoint> others;
    for (int y = 0; y < expected.height(); ++y) {
        for (int x = 0; x < expected.width(); ++x) {
            if (picture.pixel(x, y) != expected.pixel(x, y)) {
                others.append({x, y});
            }
        }
    }
    if (others.isEmpty()) {
        return true;
    }
    QList<QRectF> fields;
    findFields(screen, expected.devicePixelRatio(), fields);
    const bool isOneColumn
        = std::ranges::all_of(others, [&others](QPoint pixel) { return pixel.x() == others.constFirst().x(); });
    const bool isInOneField = std::ranges::any_of(fields, [&others](const QRectF &field) {
        return std::ranges::all_of(others, [&field](QPoint pixel) { return field.contains(pixel); });
    });
    return others.size() <= mostEdgePixels && isOneColumn && isInOneField;
}

QStringList describe(const Screen &screen)
{
    QStringList result;
    describe(screen, screen, result);
    return result;
}

Model randomModel(QRandomGenerator &random)
{
    const auto maybe = [&random](const QString &value) { return random.bounded(2) == 0 ? value : QString(); };
    Model model;
    model.texts = {{u"head"_s, maybe(u"Lobby"_s)},
                   {u"mode"_s, maybe(u"grid"_s)},
                   {u"wide"_s, maybe(u"true"_s)},
                   {u"extra"_s, maybe(u"true"_s)},
                   {u"pick"_s, maybe(u"two"_s)},
                   {u"hint"_s, maybe(u"typed"_s)},
                   {u"note"_s, maybe(u"two lines\nof text that wrap around"_s)},
                   {u"slide"_s, maybe(u"7"_s)}};
    constexpr int mostPlayers = 6;
    const int players = random.bounded(mostPlayers);
    for (int i = 0; i < players; ++i) {
        model.lists.append(
            u"players"_s,
            Model::Entry{{u"name"_s, u"player "_s.repeated(random.bounded(1, 4))}, {u"muted"_s, maybe(u"true"_s)}});
    }
    return model;
}

} // namespace

static ao::ui::LoadedTheme themeOf(const QString &css, const QString &html)
{
    const QTemporaryDir folder;
    const auto write = [&folder](const QString &name, const QString &text) {
        QFile file(folder.filePath(name));
        if (!file.open(QIODevice::WriteOnly) || file.write(text.toUtf8()) <= 0) {
            qFatal("cannot write the theme of the test");
        }
    };
    write(u"style.css"_s, css);
    write(u"layout.html"_s,
          u"<html><head><link href=\"style.css\"></head><body><screen name=\"test\">"_s + html
              + u"</screen></body></html>"_s);
    return loadTheme(folder.path());
}

// A page that follows its values has to look the same as one opened with them.
class FollowingTest : public QObject
{
    Q_OBJECT

public:
    // Otherwise Qt draws without the graphics card where there is no desktop.
    static void initMain() { qputenv("QT_QUICK_BACKEND", "rhi"); }

private Q_SLOTS:
    void aChangedPageIsLikeAFreshOne();
    void aShortenedTextGetsItsLettersBack();
    void anotherFontHasItsOwnLetters();
};

void FollowingTest::aShortenedTextGetsItsLettersBack()
{
    const auto theme = themeOf(u".row { display: flex } #label { white-space: nowrap }"
                               "@media (max-width: 300px) { #label { width: 60px; overflow: hidden; "
                               "text-overflow: ellipsis } }"_s,
                               u"<div class=\"row\"><div id=\"label\">Share saved servers</div></div>"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    constexpr QSize wide(600, 200);
    constexpr QSize narrow(200, 200);
    Screen screen(*theme, u"test"_s, {});
    screen.setSize(wide);
    screen.ensurePolished();
    const auto before = screen.areaOf(u"label"_s);
    QVERIFY(before.has_value());

    screen.setSize(narrow);
    screen.ensurePolished();
    QCOMPARE_NE(screen.areaOf(u"label"_s), before);

    screen.setSize(wide);
    screen.ensurePolished();
    QCOMPARE(screen.areaOf(u"label"_s), before);
}

void FollowingTest::anotherFontHasItsOwnLetters()
{
    // A computer without a screen can have no fonts of its own.
    const auto familyIn = [](const QString &file) {
        return QFontDatabase::applicationFontFamilies(QFontDatabase::addApplicationFont(file)).value(0);
    };
    const QString one = familyIn(QStringLiteral(OTHER_FONT));
    const QString other = familyIn(QStringLiteral(TEST_FONT));
    QVERIFY(!one.isEmpty() && !other.isEmpty());
    // The row leaves the text as much room as before, so its lines would still fit.
    const auto theme = themeOf(u"screen { font-size: 20px; background: #fff; color: #000; }"
                               "#label { width: 300px; font-family: var(--font); }"_s,
                               u"<div id=\"label\">Settings</div>"_s);
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    const QHash<QString, QString> before{{u"--font"_s, u'"' + one + u'"'}};
    const QHash<QString, QString> after{{u"--font"_s, u'"' + other + u'"'}};

    const auto pictureOf = [&theme](std::initializer_list<QHash<QString, QString>> steps) {
        QQuickWindow window;
        window.resize(windowSize);
        Screen screen(*theme, u"test"_s, {}, window.contentItem());
        screen.setSize(windowSize);
        QImage picture;
        for (const auto &variables : steps) {
            screen.setVariables(variables);
            picture = window.grabWindow();
        }
        return picture;
    };
    const QImage expected = pictureOf({after});
    QVERIFY(expected != pictureOf({before}));
    QCOMPARE(pictureOf({before, after}), expected);
}

void FollowingTest::aChangedPageIsLikeAFreshOne()
{
    const auto theme = themeOf(styles(), page());
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));

    // A blinking cursor would make pictures of the same page differ.
    QGuiApplication::styleHints()->setCursorFlashTime(0);

    // Never shown; pictures of it can be taken all the same.
    QQuickWindow window;
    window.resize(windowSize);
    Screen following(*theme, u"test"_s, {}, window.contentItem());
    following.setSize(windowSize);
    constexpr int seed = 7;
    QRandomGenerator random(seed);
    constexpr int rounds = 25;

    for (int i = 0; i < rounds; ++i) {
        const Model model = randomModel(random);
        following.setModel(model);
        const QImage changed = window.grabWindow();
        const QStringList changedPlaces = describe(following);

        following.setVisible(false);
        QImage expected;
        QStringList expectedPlaces;
        {
            Screen fresh(*theme, u"test"_s, model, window.contentItem());
            fresh.setSize(windowSize);
            expected = window.grabWindow();
            expectedPlaces = describe(fresh);
        }
        following.setVisible(true);

        QCOMPARE(changedPlaces, expectedPlaces);
        QVERIFY(!changed.isNull());
        if (!isSamePicture(changed, expected, following)) {
            const QString place = QDir::tempPath() + u"/asyncao-following-"_s;
            changed.save(place + u"changed.png"_s);
            expected.save(place + u"expected.png"_s);
            QFAIL(qPrintable(u"round %1 looks different, see %2*.png"_s.arg(i).arg(place)));
        }
    }
}

QTEST_MAIN(FollowingTest)
#include "tst_following.moc"
