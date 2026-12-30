// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/inventory.h"

#include <QFile>
#include <QSettings>
#include <QSignalSpy>
#include <QTemporaryDir>
#include <QTest>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::Inventory;

class InventoryTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init() { m_folder = std::make_unique<QTemporaryDir>(); }
    void changesStay();
    void itReadsTheFilesOfAo2Client();
    void whatIsAddedWhileItLoadsStays();
    void badNamesAreNoFiles_data();
    void badNamesAreNoFiles();
    void aListReplacesTheOther();
    void aFileThatIsNotThereChangesNothing();

private:
    void write(const QString &name, const QByteArray &bytes) const;

    std::unique_ptr<QTemporaryDir> m_folder;
};

void InventoryTest::write(const QString &name, const QByteArray &bytes) const
{
    QFile file(m_folder->filePath(name));
    QVERIFY(file.open(QIODevice::WriteOnly));
    QCOMPARE(file.write(bytes), bytes.size());
}

void InventoryTest::changesStay()
{
    const Inventory::Item knife{
        .name = u"Knife, bloody"_s, .description = u"Two\nlines; \"ü\" = 1"_s, .image = u"a.png"_s};
    // More than nine, so that the numbers are not sorted as text.
    constexpr int count = 12;
    {
        Inventory inventory(m_folder->path());
        for (int i = 0; i < count; ++i) {
            inventory.add({.name = QString::number(i), .description = {}, .image = u"empty.png"_s});
        }
        inventory.edit(1, knife);
        inventory.remove(0);
        inventory.edit(count, knife);
        inventory.remove(-1);
    }
    const Inventory inventory(m_folder->path());
    QTRY_COMPARE(inventory.list().size(), count - 1);
    QCOMPARE(inventory.list().constFirst(), knife);
    QCOMPARE(inventory.list().constLast().name, u"11"_s);
}

void InventoryTest::itReadsTheFilesOfAo2Client()
{
    write(u"autosave.ini"_s,
          "[10]\nname=Last\ndescription=\"One, two\"\nimage=b.png\n[2]\nname=First, by hand\n[General]\nx=1\n");
    const Inventory inventory(m_folder->path());
    QTRY_COMPARE(inventory.list().size(), 2);
    QCOMPARE(
        inventory.list().constFirst(),
        (Inventory::Item{.name = u"First, by hand"_s, .description = u"<description>"_s, .image = u"empty.png"_s}));
    QCOMPARE(inventory.list().constLast(),
             (Inventory::Item{.name = u"Last"_s, .description = u"One, two"_s, .image = u"b.png"_s}));
}

void InventoryTest::whatIsAddedWhileItLoadsStays()
{
    write(u"autosave.ini"_s, "[0]\nname=Old\n");
    {
        Inventory inventory(m_folder->path());
        inventory.add({.name = u"New"_s, .description = {}, .image = {}});
        QTRY_COMPARE(inventory.list().size(), 2);
    }
    const Inventory inventory(m_folder->path());
    QTRY_COMPARE(inventory.list().size(), 2);
    QCOMPARE(inventory.list().constFirst().name, u"Old"_s);
}

void InventoryTest::badNamesAreNoFiles_data()
{
    QTest::addColumn<QString>("name");
    for (const char *name : {"", "  ", "../x", "a/b", "a\\b", "c:x", ".hidden", "x.", "AutoSave", "a\nb"}) {
        QTest::newRow(name) << QString::fromUtf8(name);
    }
    QTest::newRow("long") << QString(1000, u'x');
}

void InventoryTest::badNamesAreNoFiles()
{
    QFETCH(const QString, name);
    Inventory inventory(m_folder->path());
    QVERIFY(!inventory.saveAs(name));
}

void InventoryTest::aListReplacesTheOther()
{
    Inventory inventory(m_folder->path());
    QSignalSpy saved(&inventory, &Inventory::savedChanged);
    inventory.add({.name = u"One"_s, .description = {}, .image = {}});
    QVERIFY(inventory.saveAs(u" Case 1 "_s));
    QTRY_COMPARE(saved.size(), 1);
    // The one that is saved by itself is not offered.
    QCOMPARE(inventory.saved(), QStringList{u"Case 1"_s});
    inventory.edit(0, {.name = u"Two"_s, .description = {}, .image = {}});
    inventory.load(u"Case 1"_s);
    QTRY_COMPARE(inventory.list().constFirst().name, u"One"_s);
    QCOMPARE(inventory.list().size(), 1);
}

void InventoryTest::aFileThatIsNotThereChangesNothing()
{
    Inventory inventory(m_folder->path());
    QSignalSpy failed(&inventory, &Inventory::failed);
    inventory.add({.name = u"One"_s, .description = {}, .image = {}});
    inventory.load(u"gone"_s);
    QTRY_COMPARE(failed.size(), 1);
    QCOMPARE(inventory.list().size(), 1);
}

QTEST_GUILESS_MAIN(InventoryTest)

#include "tst_inventory.moc"
