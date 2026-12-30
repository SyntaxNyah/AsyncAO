// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "wardrobe/wardrobelist.h"

#include <QRandomGenerator>
#include <QTest>

using namespace Qt::StringLiterals;
using namespace ao::wardrobe;

class WardrobeListTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void theServersListKeepsItsOrder();
    void theServersListHasAnEnd();
    void typedNames();
    void aFolderShowsItsOwn();
    void aSearchLooksEverywhere();
    void whatStartsWithTheSearchComesFirst();
    void whatTheServerDoesNotHaveIsWorn();
    void orders();
    void idsStay();
    void groupsFollowTheFolders();
    void theServersCharactersKeepTheirSlots();
    void theServersOtherList();

private:
    [[nodiscard]] QString shown(const Query &query) const;

    const Content m_saved{
        .entries = {{.character = u"Phoenix"_s, .nickname = u"Nick"_s, .folders = {u"f1"_s}, .lastWorn = at(20)},
                    {.character = u"maya"_s, .nickname = {}, .folders = {}, .lastWorn = {}},
                    {.character = u"Edgeworth"_s, .nickname = {}, .folders = {u"f1"_s, u"f2"_s}, .lastWorn = at(30)}},
        .folders = {{.id = u"f2"_s, .name = u"Prosecution"_s, .server = {}, .icon = {}, .color = {}, .image = {}},
                    {.id = u"f1"_s, .name = u"Best"_s, .server = {}, .icon = {}, .color = {}, .image = {}}}};
    const Slots m_slots{{u"Maya"_s, u"Gumshoe"_s, u"PHOENIX"_s, u"Maya"_s}};
    const QStringList m_iniswaps{u"Franziska"_s, u"gumshoe"_s};

    static QDateTime at(qint64 seconds) { return QDateTime::fromSecsSinceEpoch(seconds); }
};

// The names of the cards, with the folder before each group that has one.
QString WardrobeListTest::shown(const Query &query) const
{
    QStringList words;
    const QList<Group> groups = shownGroups(m_saved, m_slots, m_iniswaps, query);
    for (const Group &group : groups) {
        if (group.folder) {
            words.append(u"[%1]"_s.arg(*group.folder));
        }
        for (const Item &item : group.items) {
            words.append(item.name);
        }
    }
    return words.join(u' ');
}

void WardrobeListTest::theServersListKeepsItsOrder()
{
    QCOMPARE(parseServerList("Zed\r\n\n  Adrian \nzed\nBen"), QStringList({u"Zed"_s, u"Adrian"_s, u"Ben"_s}));
    QCOMPARE(parseServerList(""), QStringList());

    // Whatever a server sends is a list of names.
    constexpr int rounds = 500;
    constexpr quint32 seed = 3;
    QRandomGenerator random(seed);
    for (int round = 0; round < rounds; ++round) {
        QByteArray noise(200, '\0');
        for (char &c : noise) {
            c = static_cast<char>(random.bounded(256));
        }
        const QStringList names = parseServerList(noise);
        QVERIFY(std::ranges::none_of(names, [](const QString &name) { return name.trimmed().isEmpty(); }));
    }
}

void WardrobeListTest::theServersListHasAnEnd()
{
    constexpr int lines = 5000;
    QByteArray text;
    for (int i = 0; i < lines; ++i) {
        text += QByteArray::number(i) + '\n';
    }

    QCOMPARE(parseServerList(text).size(), 4096);
}

void WardrobeListTest::typedNames()
{
    constexpr qsizetype most = 3;
    QCOMPARE(parseNames(u"a, b\nA\r\n,,c d,e"_s, most), QStringList({u"a"_s, u"b"_s, u"c d"_s}));
}

void WardrobeListTest::aFolderShowsItsOwn()
{
    QCOMPARE(shown({}), u"Nick maya Edgeworth"_s);
    QCOMPARE(shown({.folder = u"f1"_s, .search = {}, .hidden = {}}), u"Nick Edgeworth"_s);
    QCOMPARE(shown({.folder = QString(noFolder), .search = {}, .hidden = {}}), u"maya"_s);
}

void WardrobeListTest::aSearchLooksEverywhere()
{
    QCOMPARE(shown({.folder = u"f2"_s, .search = u"PHOE"_s, .hidden = {}}), u"Nick"_s);
    QCOMPARE(shown({.folder = u"f2"_s, .search = u"nic"_s, .hidden = {}}), u"Nick"_s);
}

void WardrobeListTest::whatStartsWithTheSearchComesFirst()
{
    const Slots characters({u"Klavier Gavin"_s, u"Miles Edgeworth"_s, u"Gant"_s, u"Kristoph Gavin"_s, u"Gavinners"_s});
    const auto namesFor = [&](const Query &query) {
        QStringList names;
        const QList<Group> groups = shownGroups(m_saved, characters, {}, query);
        for (const Item &item : groups.constFirst().items) {
            names.append(item.name);
        }
        return names.join(u'|');
    };
    Query query{.source = Source::Characters, .search = u"ga"_s, .hidden = {}};
    QCOMPARE(namesFor(query), u"Gant|Gavinners|Klavier Gavin|Kristoph Gavin"_s);
    query.order = Order::Name;
    query.isReversed = true;
    QCOMPARE(namesFor(query), u"Gavinners|Gant|Kristoph Gavin|Klavier Gavin"_s);
    query.search = u"gavin k"_s;
    QCOMPARE(namesFor(query), u"Kristoph Gavin|Klavier Gavin"_s);
    // The name that the player gave counts as much as the character's own.
    QCOMPARE(shown({.search = u"n"_s, .order = Order::Name, .hidden = {}}), u"Nick"_s);
    QCOMPARE(shown({.search = u"p"_s, .hidden = {}}), u"Nick"_s);
}

void WardrobeListTest::whatTheServerDoesNotHaveIsWorn()
{
    const auto groups = shownGroups(m_saved, m_slots, m_iniswaps, {});
    QCOMPARE(groups.size(), 1);
    const QList<Item> &items = groups.constFirst().items;

    QCOMPARE(items.at(0).slot, 2);
    QCOMPARE(items.at(1).slot, 0);
    QCOMPARE(items.at(2).slot, std::nullopt);
    QVERIFY(items.at(0).hasNickname);
    QVERIFY(!items.at(1).hasNickname);
}

void WardrobeListTest::idsStay()
{
    const auto idsOf = [this](const Query &query) {
        QHash<QString, QString> ids;
        for (const Group &group : shownGroups(m_saved, m_slots, m_iniswaps, query)) {
            for (const Item &item : group.items) {
                ids.insert(item.id, item.character);
            }
        }
        return ids;
    };
    for (const Source source : {Source::Saved, Source::Characters, Source::Iniswaps}) {
        const auto all = idsOf({.source = source, .search = {}, .hidden = {}});
        const auto found
            = idsOf({.source = source, .search = u"e"_s, .order = Order::Name, .isReversed = true, .hidden = {}});
        QVERIFY(!found.isEmpty() && found.size() < all.size());
        for (auto item = found.begin(); item != found.end(); ++item) {
            QCOMPARE(all.value(item.key()), item.value());
        }
    }

    // One that is in two folders is there twice.
    qsizetype count = 0;
    const Query byFolder{.search = {}, .order = Order::Folder, .hidden = {}};
    for (const Group &group : shownGroups(m_saved, m_slots, m_iniswaps, byFolder)) {
        count += group.items.size();
    }
    QCOMPARE(idsOf(byFolder).size(), count);
}

void WardrobeListTest::orders()
{
    QCOMPARE(shown({.folder = QString(allFolders), .search = {}, .isReversed = true, .hidden = {}}),
             u"Edgeworth maya Nick"_s);
    QCOMPARE(shown({.folder = QString(allFolders), .search = {}, .order = Order::Name, .hidden = {}}),
             u"Edgeworth maya Nick"_s);
    QCOMPARE(shown({.folder = QString(allFolders), .search = {}, .order = Order::LastWorn, .hidden = {}}),
             u"Edgeworth Nick maya"_s);
}

void WardrobeListTest::groupsFollowTheFolders()
{
    const Query query{.folder = QString(allFolders), .search = {}, .order = Order::Folder, .hidden = {}};
    Query reversed = query;
    reversed.isReversed = true;

    QCOMPARE(shown(query), u"[f2] Edgeworth [f1] Edgeworth Nick [] maya"_s);
    QCOMPARE(shown(reversed), u"[] maya [f1] Nick Edgeworth [f2] Edgeworth"_s);
}

void WardrobeListTest::theServersCharactersKeepTheirSlots()
{
    const auto groups = shownGroups(m_saved, m_slots, m_iniswaps,
                                    {.source = Source::Characters, .folder = u"f1"_s, .search = {}, .hidden = {0}});
    const QList<Item> &items = groups.constFirst().items;

    QCOMPARE(items.size(), 3);
    QCOMPARE(items.at(1).character, u"PHOENIX"_s);
    QVERIFY(items.at(1).isSaved);
    QCOMPARE(items.at(1).folders, QStringList{u"f1"_s});
    // The second one of the same name.
    QCOMPARE(items.at(2).slot, 3);
}

void WardrobeListTest::theServersOtherList()
{
    const auto groups
        = shownGroups(m_saved, m_slots, m_iniswaps,
                      {.source = Source::Iniswaps, .folder = {}, .search = {}, .order = Order::Folder, .hidden = {}});
    QCOMPARE(groups.size(), 1);
    const QList<Item> &items = groups.constFirst().items;

    QCOMPARE(items.at(0).slot, std::nullopt);
    QCOMPARE(items.at(1).slot, 1);
    QVERIFY(!items.at(0).isSaved);
}

QTEST_GUILESS_MAIN(WardrobeListTest)
#include "tst_wardrobelist.moc"
