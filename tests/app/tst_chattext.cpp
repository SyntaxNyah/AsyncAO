// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/chattext.h"
#include "app/lettermotion.h"
#include "courtroom/messagetext.h"

#include <QFontDatabase>
#include <QImage>
#include <QQuickWindow>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using namespace ao::app;
using ao::look::LetterEffect;

namespace {

constexpr QSize size(200, 60);

QRect areaOf(const QImage &picture)
{
    QRect area;
    for (int y = 0; y < picture.height(); ++y) {
        for (int x = 0; x < picture.width(); ++x) {
            area |= picture.pixelColor(x, y) != QColor(Qt::black) ? QRect(x, y, 1, 1) : QRect();
        }
    }
    return area;
}

} // namespace

class ChatTextTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void cleanup();
    void lettersMoveByThemselves_data();
    void lettersMoveByThemselves();
    void movingLettersKeepTheirPlace();
    void lettersKeepTheirColors();
    void theTextCanChangeWhileItMoves();
    void wordsStartOnTheirLine();
    void lettersAreHiddenUntilTheyAppear_data();
    void lettersAreHiddenUntilTheyAppear();
    void onlyLinesWithLettersMoveTheText();

private:
    void show(const QString &message, const QList<ao::look::EffectRange> &effects);
    void showPart(const QString &message, qsizetype shown);
    [[nodiscard]] QImage picture() { return m_window->grabWindow(); }

    std::unique_ptr<QQuickWindow> m_window;
    std::unique_ptr<ChatText> m_text;
};

void ChatTextTest::init()
{
    m_window = std::make_unique<QQuickWindow>();
    m_window->setColor(Qt::black);
    m_window->resize(size);
    m_text = std::make_unique<ChatText>(m_window->contentItem());
    m_text->setSize(size);
    const int font = QFontDatabase::addApplicationFont(u":/themes/default/fonts/Inter-Regular.ttf"_s);
    QVERIFY(font >= 0);
    ao::ui::ComputedStyle style;
    style.font.setFamilies(QFontDatabase::applicationFontFamilies(font));
    style.font.setPixelSize(20);
    style.color = Qt::darkCyan;
    style.lineHeight = 60;
    m_text->applyStyle(style);
    m_window->show();
    QVERIFY(QTest::qWaitForWindowExposed(m_window.get()));
}

void ChatTextTest::cleanup()
{
    m_text.reset();
    m_window.reset();
}

void ChatTextTest::show(const QString &message, const QList<ao::look::EffectRange> &effects)
{
    const auto text = ao::courtroom::readMessageText(message, ao2::TextColor::white, {}, effects);
    m_text->show({.isVisible = true, .showname = {}, .before = {}, .text = text, .shown = text.text.size()});
}

void ChatTextTest::showPart(const QString &message, qsizetype shown)
{
    m_text->show({.isVisible = true,
                  .showname = {},
                  .before = {},
                  .text = ao::courtroom::readMessageText(message, ao2::TextColor::white, {}, {}),
                  .shown = shown});
}

void ChatTextTest::lettersMoveByThemselves_data()
{
    QTest::addColumn<LetterEffect>("effect");
    QTest::addColumn<bool>("moves");
    QTest::newRow("none") << LetterEffect::None << false;
    QTest::newRow("gradient") << LetterEffect::Gradient << false;
    for (const LetterEffect effect :
         {LetterEffect::Shake, LetterEffect::Wave, LetterEffect::Rainbow, LetterEffect::Bounce, LetterEffect::Sway,
          LetterEffect::Shiver, LetterEffect::Wobble, LetterEffect::Tremble, LetterEffect::Float, LetterEffect::Pulse,
          LetterEffect::Blink, LetterEffect::Sparkle}) {
        QTest::newRow(qPrintable(ao::look::nameOf(effect))) << effect << true;
    }
}

void ChatTextTest::lettersMoveByThemselves()
{
    QFETCH(const LetterEffect, effect);
    QFETCH(const bool, moves);
    show(u"HHH"_s, {{.start = 0, .length = 3, .effect = effect}});
    const QImage first = picture();
    QVERIFY(!areaOf(first).isEmpty());
    if (moves) {
        QTRY_VERIFY(picture() != first);
    } else {
        QVERIFY(!QTest::qWaitFor([&] { return picture() != first; }, 200));
    }
}

void ChatTextTest::movingLettersKeepTheirPlace()
{
    show(u"HaH gH"_s, {});
    const QRect still = areaOf(picture());
    show(u"HaH gH"_s, {{.start = 0, .length = 6, .effect = LetterEffect::Float}});
    // It goes up and down by two pixels.
    constexpr int reach = 3;
    const QRect moving = areaOf(picture());
    QVERIFY(still.adjusted(-1, -reach, 1, reach).contains(moving));
    QVERIFY(moving.adjusted(-1, -reach, 1, reach).contains(still));
}

void ChatTextTest::lettersKeepTheirColors()
{
    QCOMPARE(letterColor(LetterEffect::Shake, Qt::red, LetterTime(1), 3), QColor(Qt::red));
    QCOMPARE(letterColor(LetterEffect::Gradient, Qt::red, LetterTime(1), 3),
             letterColor(LetterEffect::Gradient, Qt::blue, LetterTime(2), 3));
}

void ChatTextTest::theTextCanChangeWhileItMoves()
{
    for (int i = 1; i < 30; ++i) {
        show(QString(i, u'H'),
             {{.start = 0, .length = i, .effect = i % 2 == 0 ? LetterEffect::Wave : LetterEffect::Blink}});
        QVERIFY(!picture().isNull());
    }
    m_text->show({});
    QVERIFY(QTest::qWaitFor([this] { return areaOf(picture()).isEmpty(); }));
}

void ChatTextTest::wordsStartOnTheirLine()
{
    m_text->setHeight(400);
    const QString message = u"HHHHH HHHHHHHHHH"_s;
    const qsizetype word = message.indexOf(u' ') + 1;
    showPart(message, message.size());
    const QPointF place = m_text->positionOf(word);
    QVERIFY(place.y() > m_text->positionOf(0).y());
    for (qsizetype shown = 1; shown < message.size(); ++shown) {
        showPart(message, shown);
        QCOMPARE(m_text->text(), message.first(shown));
        QCOMPARE(m_text->positionOf(word), place);
    }
    // The part that has not appeared cannot be seen.
    showPart(message, word - 1);
    const QRect firstWord = areaOf(picture());
    showPart(message.first(word - 1), word - 1);
    QCOMPARE(firstWord, areaOf(picture()));
}

void ChatTextTest::lettersAreHiddenUntilTheyAppear_data()
{
    QTest::addColumn<QString>("message");
    QTest::newRow("one color") << u"HHHHHHHH"_s;
    QTest::newRow("several colors") << u"HH`HHH`HHH"_s;
}

void ChatTextTest::lettersAreHiddenUntilTheyAppear()
{
    QFETCH(const QString, message);
    const qsizetype length = message.count(u'H');
    for (qsizetype shown = 0; shown <= length; ++shown) {
        showPart(message, shown);
        const QRect area = areaOf(picture());
        const double end = shown < length ? m_text->positionOf(shown).x() : size.width();
        QVERIFY2(area.right() <= end,
                 qPrintable(u"%1 letters: up to %2, not %3"_s.arg(shown).arg(area.right()).arg(end)));
        QCOMPARE(area.isEmpty(), shown == 0);
    }
}

void ChatTextTest::onlyLinesWithLettersMoveTheText()
{
    const QString message = u"HHHHH HHHHHHHHHH"_s;
    const qsizetype word = message.indexOf(u' ') + 1;
    showPart(message, word);
    const double before = m_text->positionOf(0).y();
    showPart(message, word + 1);
    QVERIFY(m_text->positionOf(0).y() < before);
}

QTEST_MAIN(ChatTextTest)

#include "tst_chattext.moc"
