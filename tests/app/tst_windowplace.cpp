// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "app/windowplace.h"

#include <QTemporaryDir>
#include <QTest>
#include <QWindow>

#include <memory>

using namespace Qt::StringLiterals;
using ao::app::WindowPlace;
using ao::config::Settings;

class WindowPlaceTest : public QObject
{
    Q_OBJECT

private Q_SLOTS:
    void init();
    void aWindowComesBackWhereItWas();
    void aMaximizedWindowKeepsItsOtherPlace();
    void aPlaceOffTheScreenIsForgotten_data();
    void aPlaceOffTheScreenIsForgotten();

private:
    std::unique_ptr<QTemporaryDir> m_folder;
    std::unique_ptr<Settings> m_settings;
};

void WindowPlaceTest::init()
{
    m_settings.reset();
    m_folder = std::make_unique<QTemporaryDir>();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
}

void WindowPlaceTest::aWindowComesBackWhereItWas()
{
    const QRect place(120, 90, 500, 400);
    {
        QWindow window;
        const WindowPlace kept(window, *m_settings);
        window.setVisible(true);
        window.setGeometry(place);
        // At once, without the rest after a move.
        window.close();
    }
    // It goes through the file.
    m_settings.reset();
    m_settings = std::make_unique<Settings>(m_folder->filePath(u"settings.json"_s));
    QWindow window;
    window.resize(300, 300);
    const WindowPlace kept(window, *m_settings);
    QCOMPARE(window.geometry(), place);
}

void WindowPlaceTest::aMaximizedWindowKeepsItsOtherPlace()
{
    const QRect place(120, 90, 500, 400);
    {
        QWindow window;
        const WindowPlace kept(window, *m_settings);
        window.setVisible(true);
        window.setGeometry(place);
        QTRY_VERIFY(!m_settings->windowPlace().isEmpty());
        window.setWindowStates(Qt::WindowMaximized);
        window.close();
    }
    QVERIFY(m_settings->windowIsMaximized());
    QWindow window;
    const WindowPlace kept(window, *m_settings);
    QCOMPARE(window.geometry(), place);
    QVERIFY(window.windowStates().testFlag(Qt::WindowMaximized));
}

void WindowPlaceTest::aPlaceOffTheScreenIsForgotten_data()
{
    QTest::addColumn<QVariantMap>("place");
    const auto map = [](int x, int y, int width, int height) {
        return QVariantMap{{u"x"_s, x}, {u"y"_s, y}, {u"width"_s, width}, {u"height"_s, height}};
    };
    QTest::newRow("far away") << map(90'000, 100, 500, 400);
    QTest::newRow("above") << map(100, -300, 500, 400);
    QTest::newRow("no size") << map(100, 100, 0, 400);
    QTest::newRow("something else") << QVariantMap{{u"x"_s, u"left"_s}};
}

void WindowPlaceTest::aPlaceOffTheScreenIsForgotten()
{
    QFETCH(const QVariantMap, place);
    m_settings->windowPlace.set(place);
    QWindow window;
    window.resize(300, 300);
    const WindowPlace kept(window, *m_settings);
    QCOMPARE(window.size(), QSize(300, 300));
}

QTEST_MAIN(WindowPlaceTest)

#include "tst_windowplace.moc"
