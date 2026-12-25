#include "ui/movingpictures.h"

#include "ui/elementitem.h"

#include <QQuickItem>

#include <optional>

namespace ao::ui {

namespace {

// The item and everything inside it, items before what they hold.
void collectElements(QQuickItem &item, QList<ElementItem *> &found)
{
    if (auto *element = qobject_cast<ElementItem *>(&item)) {
        found.append(element);
    }
    const QList<QQuickItem *> children = item.childItems();
    for (QQuickItem *child : children) {
        collectElements(*child, found);
    }
}

} // namespace

MovingPictures::MovingPictures(const QHash<QString, QImage> &pictures, const QHash<QString, images::Animation> &moving,
                               QQuickItem &screen, timing::TimeSource &time)
    : m_current(pictures), m_moving(moving), m_screen(screen), m_time(time), m_start(time.now())
{
    connect(&m_nextFrame, &timing::Alarm::rang, this, &MovingPictures::showFrames);
}

images::Time MovingPictures::now() const
{
    return std::chrono::duration_cast<images::Time>(m_time.now() - m_start);
}

void MovingPictures::follow()
{
    if (m_moving.isEmpty()) {
        return;
    }
    showFrames();
    if (m_nextFrame.isActive()) {
        return;
    }
    const images::Time time = now();
    std::optional<images::Time> next;
    for (const images::Animation &picture : m_moving) {
        const auto change = picture.nextChangeAfter(time);
        if (change && (!next || *change < *next)) {
            next = change;
        }
    }
    if (next) {
        m_nextFrame.start(std::chrono::ceil<std::chrono::milliseconds>(*next - time));
    }
}

// Elements that are seen and show another frame than before are drawn again, which leads to follow() again.
void MovingPictures::showFrames()
{
    const images::Time time = now();
    for (const auto &[name, picture] : m_moving.asKeyValueRange()) {
        m_current[name] = picture.image(picture.frameAt(time));
    }
    QList<ElementItem *> elements;
    collectElements(m_screen, elements);
    // All new frames first, because a layer draws the pictures of elements inside its item.
    for (ElementItem *element : std::as_const(elements)) {
        element->takeFrame(m_current);
    }
    for (ElementItem *element : std::as_const(elements)) {
        element->redrawForNewFrames(m_moving);
    }
}

} // namespace ao::ui

#include "moc_movingpictures.cpp"
