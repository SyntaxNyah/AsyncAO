// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "courtroom/chatboxlook.h"

#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::courtroom;

// The files of a chatbox that a character brings.
class ChatboxLookTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void withoutFilesItIsThatOfAO2();
    void theFilesDecide();
    void brokenValuesAreLeftOut();
};

void ChatboxLookTest::withoutFilesItIsThatOfAO2()
{
    const ChatboxLook look = readChatboxLook({});
    QCOMPARE(look.stage, QSizeF(256, 192));
    QCOMPARE(look.box, QRectF(0, 114, 256, 78));
    QCOMPARE(look.name, QRectF(1, 0, 46, 15));
    QCOMPARE(look.text, QRectF(10, 13, 242, 57));
    QCOMPARE(look.extraNameWidth, 24);
    QCOMPARE(look.nameLetters.color, QColor(Qt::white));
    QVERIFY(!look.isTextPlaced);
    // The theme decides these.
    QVERIFY(!look.nameLetters.size && !look.textLetters.size);
    QVERIFY(!look.nameLetters.outline);
    QVERIFY(look.colors.isEmpty());
}

void ChatboxLookTest::theFilesDecide()
{
    const ChatboxLook look = readChatboxLook(
        {.design = "viewport = 0, 0, 512, 384\nao2_chatbox = 10, 200, 490, 150\nshowname = 5, 6, 70, 20\n"
                   "message = 20, 30, 400, 100\nshowname_extra_width = 40\nshowname_align = Center\n",
         .fonts = "showname = 12\nshowname_font = Ace Name\nshowname_color = 1, 2, 3\nshowname_bold = 1\n"
                  "showname_outlined = 1\nshowname_outline_color = 9, 8, 7\nmessage = 15\nmessage_color = 4, 5, 6\n",
         .colors = "c0 = 10, 20, 30\nc1 = 40, 50, 60\nc4_start = (\n"});
    QCOMPARE(look.stage, QSizeF(512, 384));
    QCOMPARE(look.box, QRectF(10, 200, 490, 150));
    QCOMPARE(look.text, QRectF(20, 30, 400, 100));
    QVERIFY(look.isTextPlaced);
    QCOMPARE(look.extraNameWidth, 40);
    QCOMPARE(look.nameAlignment, Qt::AlignHCenter);
    QCOMPARE(look.nameLetters.size, 16);
    QCOMPARE(look.nameLetters.font, u"Ace Name"_s);
    QCOMPARE(look.nameLetters.color, QColor(1, 2, 3));
    QVERIFY(look.nameLetters.isBold);
    QCOMPARE(look.nameLetters.outline, QColor(9, 8, 7));
    QCOMPARE(look.textLetters.color, QColor(10, 20, 30));
    QCOMPARE(look.colors.size(), 1);
    QCOMPARE(look.colors.value(static_cast<ao2::TextColor>(1)), QColor(40, 50, 60));
}

void ChatboxLookTest::brokenValuesAreLeftOut()
{
    const ChatboxLook look
        = readChatboxLook({.design = "ao2_chatbox = 1, 2\nmessage = 0, 0, 0, 0\nviewport = a, b, c, d\nshowname = ,,,\n"
                                     "showname_extra_width = -5\n",
                           .fonts = "message = -3\nmessage_color = 999, -5, 1\n",
                           .colors = "c1 = red\n"});
    QCOMPARE(look.stage, QSizeF(256, 192));
    QCOMPARE(look.box, QRectF(0, 114, 256, 78));
    QCOMPARE(look.name, QRectF(1, 0, 46, 15));
    QCOMPARE(look.text, QRectF(10, 13, 242, 57));
    QCOMPARE(look.extraNameWidth, 0);
    QVERIFY(!look.textLetters.size);
    QCOMPARE(look.textLetters.color, QColor(255, 0, 1));
    QVERIFY(look.colors.isEmpty());
}

QTEST_GUILESS_MAIN(ChatboxLookTest)

#include "tst_chatboxlook.moc"
