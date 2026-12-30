// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/offscreenwindow.h"
#include "courtroomserver.h"
#include "guide.h"

#include <QPainter>
#include <QPainterPath>

#include <algorithm>
#include <utility>

using namespace ao::app::stubs;

namespace {

constexpr QSize sceneSize(960, 720);
constexpr QSize snippetSize(480, 400);
constexpr QSize narrowSize(600, 800);
// Room under the last thing in a snippet.
constexpr int snippetMargin = 12;
// The pictures of whole screens are this wide.
constexpr int screenWidth = 960;
constexpr double pixelRatio = 1.5;
constexpr int iconSize = 128;

QByteArray png(const QImage &image)
{
    QByteArray bytes;
    QBuffer buffer(&bytes);
    buffer.open(QIODevice::WriteOnly);
    image.save(&buffer, "PNG");
    return bytes;
}

QImage courtroomWall()
{
    QImage image(sceneSize, QImage::Format_ARGB32_Premultiplied);
    QPainter painter(&image);
    QLinearGradient wall(0, 0, 0, sceneSize.height());
    wall.setColorAt(0, QColor(0x8a, 0x5a, 0x38));
    wall.setColorAt(1, QColor(0x4e, 0x30, 0x20));
    painter.fillRect(image.rect(), wall);
    constexpr int panels = 6;
    constexpr int width = 960 / panels;
    for (int i = 0; i < panels; ++i) {
        const QRect panel(i * width + 14, 60, width - 28, 420);
        painter.fillRect(panel, QColor(0, 0, 0, 40));
        painter.setPen(QPen(QColor(0xc8, 0x92, 0x58, 120), 3));
        painter.drawRect(panel);
    }
    painter.fillRect(0, 0, sceneSize.width(), 34, QColor(0x38, 0x22, 0x18));
    return image;
}

QImage desk()
{
    QImage image(sceneSize, QImage::Format_ARGB32_Premultiplied);
    image.fill(Qt::transparent);
    QPainter painter(&image);
    painter.fillRect(0, 560, sceneSize.width(), 160, QColor(0x6e, 0x40, 0x24));
    painter.fillRect(0, 548, sceneSize.width(), 20, QColor(0xb0, 0x74, 0x40));
    return image;
}

// Somebody with a head, hair, shoulders and a tie.
QImage person(const QColor &clothes, const QColor &hair)
{
    QImage image(sceneSize, QImage::Format_ARGB32_Premultiplied);
    image.fill(Qt::transparent);
    QPainter painter(&image);
    painter.setRenderHint(QPainter::Antialiasing);
    painter.setPen(Qt::NoPen);
    QPainterPath body;
    body.moveTo(270, 720);
    body.cubicTo(270, 480, 330, 410, 480, 400);
    body.cubicTo(630, 410, 690, 480, 690, 720);
    painter.setBrush(clothes);
    painter.drawPath(body);
    painter.setBrush(QColor(0xf4, 0xf4, 0xf4));
    painter.drawPolygon(QPolygon({{430, 400}, {530, 400}, {480, 540}}));
    painter.setBrush(QColor(0xc0, 0x38, 0x48));
    painter.drawPolygon(QPolygon({{468, 420}, {492, 420}, {500, 510}, {480, 540}, {460, 510}}));
    painter.setBrush(QColor(0xe8, 0xb8, 0x94));
    painter.drawRoundedRect(QRect(448, 350, 64, 70), 20, 20);
    painter.setBrush(hair);
    painter.drawEllipse(QRect(376, 150, 208, 200));
    painter.setBrush(QColor(0xf4, 0xcb, 0xa8));
    painter.drawEllipse(QRect(396, 190, 168, 200));
    painter.setBrush(hair);
    painter.drawChord(QRect(386, 156, 188, 140), 0, 180 * 16);
    painter.setBrush(QColor(0x30, 0x28, 0x30));
    painter.drawEllipse(QRect(436, 280, 16, 22));
    painter.drawEllipse(QRect(508, 280, 16, 22));
    painter.setPen(QPen(QColor(0x90, 0x48, 0x40), 5, Qt::SolidLine, Qt::RoundCap));
    painter.drawArc(QRect(450, 310, 60, 34), 200 * 16, 140 * 16);
    return image;
}

QImage face(const QImage &person)
{
    return person.copy(350, 130, 260, 260).scaled(iconSize, iconSize, Qt::KeepAspectRatio, Qt::SmoothTransformation);
}

QString says(const QString &character, const QString &emote, const QString &text, const QString &name)
{
    return u"MS#1#-#%1#%2#%3#def#1#0#0#0#0#0#0#0#0#%4#-1#0#0#%"_s.arg(character, emote, text, name);
}

} // namespace

// Draws the pictures of the guide for those who make themes into the folder of the sources. It is no test: run it after
// a change of the guide or of how the themes look.
class GuidePictures : public CourtroomTest
{
    Q_OBJECT

public:
    static void initMain()
    {
        // The graphics card draws them, which Qt would not use without a screen.
        qputenv("QT_QUICK_BACKEND", "rhi");
    }

private Q_SLOTS:
    void initTestCase() { loadDefaultTheme(); }

    void snippets_data();
    void snippets();
    void examples_data();
    void examples();
    void theMapOfTheCourtroom();

private:
    void load(const QString &folder, const QString &subtheme = {});
    // Two players have spoken, a song plays, and the page shows it with the theme.
    void openScene();
    [[nodiscard]] static QImage draw(Screen &screen, double ratio);
    static void save(const QImage &image, const QString &file);
};

void GuidePictures::load(const QString &folder, const QString &subtheme)
{
    auto theme = ao::ui::loadTheme(folder, {.userStyle = {}, .subtheme = subtheme});
    QVERIFY2(theme.has_value(), theme.has_value() ? "" : qPrintable(theme.error().message));
    m_theme = std::move(theme);
}

QImage GuidePictures::draw(Screen &screen, double ratio)
{
    // Until everything has come in and has stopped moving.
    constexpr int frames = 60;
    constexpr int frameTime = 16;
    ao::app::OffscreenWindow window((screen.size() * ratio).toSize(), ratio);
    QQuickItem *home = screen.parentItem();
    screen.setParentItem(window.contentItem());
    QImage image;
    for (int i = 0; i < frames; ++i) {
        image = window.draw();
        QTest::qWait(frameTime);
    }
    screen.setParentItem(home);
    image.setDevicePixelRatio(1);
    return image.convertToFormat(QImage::Format_RGB888);
}

void GuidePictures::save(const QImage &image, const QString &file)
{
    QVERIFY(!image.isNull());
    QVERIFY2(image.save(QStringLiteral(GUIDE_FOLDER "/") + file, "PNG", 0), qPrintable(file));
}

void GuidePictures::snippets_data()
{
    QTest::addColumn<QString>("part");
    for (const QString &part : partsOfGuide(u"Layout"_s) + partsOfGuide(u"Ready-made parts"_s)) {
        QTest::newRow(qPrintable(part.section(u'\n', 0, 0))) << part;
    }
}

void GuidePictures::snippets()
{
    QFETCH(QString, part);
    const QTemporaryDir folder;
    makeSnippet(part, boxesOfLayout(), folder.path());
    load(folder.path());
    QQuickItem home;
    Screen screen(*m_theme, u"snippet"_s, {}, &home);
    screen.setSize(snippetSize);
    screen.ensurePolished();

    const QImage image = draw(screen, pixelRatio);

    // Without the empty rest below.
    const auto isEmpty = [&image](int y) {
        const QRgb background = image.pixel(0, image.height() - 1);
        for (int x = 0; x < image.width(); ++x) {
            if (image.pixel(x, y) != background) {
                return false;
            }
        }
        return true;
    };
    int height = image.height();
    while (height > 1 && isEmpty(height - 1)) {
        --height;
    }
    height = std::min(image.height(), height + qRound(snippetMargin * pixelRatio));
    save(image.copy(0, 0, image.width(), height), picturesIn(part).value(0));
}

void GuidePictures::openScene()
{
    enter();
    const QImage nick = person(QColor(0x2c, 0x4c, 0x9c), QColor(0x28, 0x24, 0x30));
    const QImage maya = person(QColor(0x8c, 0x5c, 0xb0), QColor(0x5a, 0x34, 0x28));
    m_web->serve(u"/base/background/court/defenseempty.png"_s, png(courtroomWall()));
    m_web->serve(u"/base/background/court/defensedesk.png"_s, png(desk()));
    m_web->serve(u"/base/characters/phoenix/(a)normal.png"_s, png(nick));
    m_web->serve(u"/base/characters/maya/(a)happy.png"_s, png(maya));
    m_web->serve(u"/base/characters/phoenix/char_icon.png"_s, png(face(nick)));
    m_web->serve(u"/base/characters/maya/char_icon.png"_s, png(face(maya)));
    for (const QString &button : {u"button1_off"_s, u"button1_on"_s, u"button2_off"_s}) {
        m_web->serve(u"/base/characters/phoenix/emotions/%1.png"_s.arg(button), png(face(nick)));
    }
    for (const QString &frame :
         {u"PV#1#CID#0#%"_s, u"PR#0#0#%"_s, u"PR#5#0#%"_s, u"PU#0#1#Phoenix#%"_s, u"PU#5#1#Maya#%"_s,
          u"PU#0#0#Nick#%"_s, u"PU#5#0#Maya#%"_s, u"MC#Objection.mp3#1#Nick#0#%"_s,
          says(u"Maya"_s, u"happy"_s, u"Good morning, everybody!"_s, u"Maya"_s)}) {
        send(frame);
    }
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
    send(says(u"Phoenix"_s, u"normal"_s, u"The defense is ready, Your Honor."_s, u"Nick"_s));
    QTRY_COMPARE(text(u"chat.name"_s), u"Nick"_s);
    QTRY_VERIFY(!text(u"chat.finished"_s).isEmpty());
}

void GuidePictures::examples_data()
{
    QTest::addColumn<QString>("example");
    QTest::addColumn<QString>("file");
    for (const QString &example : partsOfGuide(u"Examples"_s)) {
        for (const QString &file : picturesIn(example)) {
            QTest::newRow(qPrintable(file)) << example << file;
        }
    }
}

void GuidePictures::examples()
{
    QFETCH(QString, example);
    QFETCH(QString, file);
    const QTemporaryDir folder;
    makeExample(example, folder.path());
    load(folder.path(), file.contains(u"night"_s) ? u"night"_s : QString());
    QImage image;
    if (file.contains(u"servers"_s)) {
        ao::ui::Model model;
        for (const auto &[name, players] :
             {std::pair(u"Court of the week"_s, u"64"_s), std::pair(u"Court of a friend"_s, u"5"_s),
              std::pair(u"Casual cases"_s, u"12"_s)}) {
            model.lists.append(
                u"rows"_s,
                {{u"kind"_s, u"server"_s}, {u"name"_s, name}, {u"players"_s, players}, {u"label"_s, u"Join"_s}});
        }
        QQuickItem home;
        Screen screen(*m_theme, u"servers"_s, model, &home);
        constexpr int height = 260;
        screen.setSize(QSize(windowSize.width(), height));
        image = draw(screen, 1);
    } else {
        openScene();
        if (file.contains(u"menu"_s)) {
            m_places->show(u"more"_s);
        } else if (file.contains(u"dialog"_s)) {
            m_places->show(u"rules"_s);
        } else if (file.contains(u"narrow"_s)) {
            m_screen->setSize(narrowSize);
        }
        image = draw(*m_screen, 1);
        leave();
    }
    save(image.width() < screenWidth ? image : image.scaledToWidth(screenWidth, Qt::SmoothTransformation), file);
}

// The numbers are those of the table below the picture.
void GuidePictures::theMapOfTheCourtroom()
{
    constexpr int radius = 13;
    // The line to write in, where the numbers fit above and not beside.
    constexpr int bottomRow = 46;
    loadDefaultTheme();
    openScene();
    QImage image = draw(*m_screen, 1);
    QPainter painter(&image);
    painter.setRenderHint(QPainter::Antialiasing);
    QFont font(u"Inter"_s);
    font.setPixelSize(radius + 3);
    font.setBold(true);
    painter.setFont(font);
    int number = 0;
    for (const QString &id :
         {u"open-evidence"_s, u"viewport"_s, u"chat-name"_s, u"message"_s, u"emote-1"_s, u"preanimation"_s,
          u"panel-log"_s, u"log"_s, u"shout-holdit"_s, u"showname"_s, u"position"_s, u"say"_s}) {
        const QQuickItem *item = m_screen->item(id);
        QVERIFY2(item != nullptr, qPrintable(id));
        QPointF place = item->mapToItem(m_screen, QPointF(0, 0));
        if (id == u"viewport"_s || id == u"message"_s || id == u"log"_s) {
            place += QPointF(item->width() / 2, item->height() / 2);
        } else if (place.y() > image.height() - bottomRow) {
            place += QPointF(radius, -radius / 2.0);
        } else {
            place += QPointF(-radius, radius);
        }
        const QRectF circle(place.x() - radius, place.y() - radius, 2 * radius, 2 * radius);
        painter.setPen(QPen(Qt::white, 2));
        painter.setBrush(QColor(0xd0, 0x30, 0x58));
        painter.drawEllipse(circle);
        painter.drawText(circle, Qt::AlignCenter, QString::number(++number));
    }
    painter.end();
    leave();
    save(image, u"guide/courtroom.png"_s);
}

QTEST_MAIN(GuidePictures)

#include "guidepictures.moc"
