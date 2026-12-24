#include "app/links.h"

#include <QTest>

using namespace Qt::StringLiterals;
using ao::app::findLinks;
using ao::app::isWebPage;
using ao::app::TextPiece;

class LinksTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void addressesAreFound_data();
    void addressesAreFound();
    void nothingIsLost();
    void onlyWebPagesOpen();
};

void LinksTest::addressesAreFound_data()
{
    QTest::addColumn<QString>("text");
    QTest::addColumn<QStringList>("pages");

    QTest::newRow("none") << u"Be nice. http:// and www. are not enough"_s << QStringList();
    QTest::newRow("one") << u"Rules: https://example.com/a?b=c#d"_s << QStringList{u"https://example.com/a?b=c#d"_s};
    QTest::newRow("no scheme") << u"see www.example.com"_s << QStringList{u"https://www.example.com"_s};
    QTest::newRow("end of a sentence") << u"Go to http://example.com/a.html, now!"_s
                                       << QStringList{u"http://example.com/a.html"_s};
    QTest::newRow("in brackets") << u"(https://example.com/a)"_s << QStringList{u"https://example.com/a"_s};
    QTest::newRow("with brackets") << u"https://example.com/a_(b)"_s << QStringList{u"https://example.com/a_(b)"_s};
    QTest::newRow("on two lines") << u"https://a.example\nhttps://b.example"_s
                                  << QStringList{u"https://a.example"_s, u"https://b.example"_s};
    QTest::newRow("in a word") << u"xhttps://example.com"_s << QStringList();
    QTest::newRow("something else") << u"file:///C:/a.exe javascript:alert(1)"_s << QStringList();
}

void LinksTest::addressesAreFound()
{
    QFETCH(QString, text);
    QFETCH(QStringList, pages);
    QStringList found;
    for (const TextPiece &piece : findLinks(text)) {
        if (!piece.page.isEmpty()) {
            found.append(piece.page.toString());
        }
    }
    QCOMPARE(found, pages);
}

void LinksTest::nothingIsLost()
{
    const QString text = u"\n  a https://a.example, (www.b.example) \n"_s;
    QString whole;
    for (const TextPiece &piece : findLinks(text)) {
        whole += piece.text;
    }
    QCOMPARE(whole, text);
    QVERIFY(findLinks({}).isEmpty());
}

void LinksTest::onlyWebPagesOpen()
{
    QVERIFY(isWebPage(QUrl(u"https://example.com"_s)));
    QVERIFY(!isWebPage(QUrl(u"file:///C:/a.exe"_s)));
    QVERIFY(!isWebPage(QUrl(u"steam://run/1"_s)));
    QVERIFY(!isWebPage(QUrl()));
}

QTEST_GUILESS_MAIN(LinksTest)
#include "tst_links.moc"
