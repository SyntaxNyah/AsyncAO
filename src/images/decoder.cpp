// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "images/decoder.h"

#include "images/areas.h"

#include <QBuffer>
#include <QImageReader>
#include <QPromise>
#include <QThreadPool>
#include <QtConcurrentTask>
#include <QtEndian>
#include <QtPlugin>

#include <functional>
#include <optional>
#include <utility>

Q_IMPORT_PLUGIN(ApngImagePlugin)

namespace ao::images {

using namespace Qt::StringLiterals;

namespace {

// Whether the PNG says before its first pixels that it is animated.
bool isAnimatedPng(const QByteArray &file)
{
    constexpr qsizetype signatureSize = 8;
    constexpr qsizetype lengthSize = 4;
    constexpr qsizetype nameSize = 4;
    constexpr qsizetype checksumSize = 4;
    qsizetype index = signatureSize;
    while (file.size() - index >= lengthSize + nameSize) {
        const auto name = file.sliced(index + lengthSize, nameSize);
        if (name == "acTL" || name == "IDAT") {
            return name == "acTL";
        }
        const auto length = static_cast<qint64>(qFromBigEndian<quint32>(file.sliced(index, lengthSize).constData()));
        const qint64 whole = lengthSize + nameSize + length + checksumSize;
        if (whole > file.size() - index) {
            return false;
        }
        index += static_cast<qsizetype>(whole);
    }
    return false;
}

// By what the file holds, as names are often wrong. Only these, although Qt could read more: files come from anyone.
QByteArray formatOf(const QByteArray &file)
{
    constexpr qsizetype webpNamePlace = 8;
    if (file.startsWith("\x89PNG\r\n\x1a\n")) {
        return isAnimatedPng(file) ? "apng" : "png";
    }
    if (file.startsWith("GIF8")) {
        return "gif";
    }
    if (file.startsWith("RIFF") && file.size() > webpNamePlace && file.sliced(webpNamePlace).startsWith("WEBP")) {
        return "webp";
    }
    return file.startsWith("\xff\xd8\xff") ? "jpeg" : QByteArray();
}

bool isOpaque(const QImage &image)
{
    if (!image.hasAlphaChannel()) {
        return true;
    }
    // Most sprites have an empty corner, which spares looking at every pixel.
    constexpr int opaqueAlpha = 255;
    if (qAlpha(image.pixel(0, 0)) != opaqueAlpha) {
        return false;
    }
    QImage opaque(image.size(), QImage::Format_Alpha8);
    opaque.fill(Qt::black);
    return image.convertToFormat(QImage::Format_Alpha8) == opaque;
}

// The graphics card takes these formats unchanged, and draws a picture without see-through pixels without blending.
QImage readyToDraw(QImage image)
{
    image.convertTo(QImage::Format_ARGB32_Premultiplied);
    if (isOpaque(image)) {
        image.convertTo(QImage::Format_RGB32);
    }
    return image;
}

// Gives every result to the function until that returns false.
void readFrames(const QByteArray &file, const std::function<bool(Decoded)> &give)
{
    // What delays this short stand for in browsers.
    constexpr int tooShortDelay = 10;
    constexpr int usualDelay = 100;
    constexpr qint64 bytesPerMegabyte = qint64{1024} * 1024;

    const QByteArray format = formatOf(file);
    if (format.isEmpty()) {
        give(std::unexpected(u"is not a picture in a known format"_s));
        return;
    }
    QBuffer buffer;
    buffer.setData(file);
    buffer.open(QIODevice::ReadOnly);
    QImageReader reader(&buffer, format);
    const bool isAnimated = reader.supportsAnimation();
    // An animation may take as much memory as the largest still picture.
    const qint64 mostBytes = qint64{QImageReader::allocationLimit()} * bytesPerMegabyte;
    qint64 bytes = 0;
    QImage last;
    do {
        const QImage read = reader.read();
        if (read.isNull()) {
            break;
        }
        QImage image = readyToDraw(read);
        const QRect changed = changedArea(last, image);
        if (changed.isEmpty()) {
            image = last;
        } else {
            bytes += image.sizeInBytes();
            last = image;
        }
        if (mostBytes > 0 && bytes > mostBytes) {
            give(std::unexpected(u"is too large to animate"_s));
            return;
        }
        const int delay = reader.nextImageDelay();
        if (!give(Frame{.image = image,
                        .duration = Time(delay > tooShortDelay ? delay : usualDelay),
                        .visible = visibleArea(image),
                        .changed = changed})) {
            return;
        }
    } while (isAnimated && reader.canRead());
    if (last.isNull()) {
        give(std::unexpected(u"cannot be read"_s));
        return;
    }
    // Negative is for ever, and otherwise it says how often the picture starts again.
    give(End{.plays = reader.loopCount() < 0 ? 0 : reader.loopCount() + 1});
}

} // namespace

QFuture<Decoded> decode(QThreadPool &pool, const QByteArray &file, int priority)
{
    auto run = [](QPromise<Decoded> &promise, const QByteArray &bytes) {
        readFrames(bytes, [&promise](Decoded result) {
            promise.addResult(std::move(result));
            return !promise.isCanceled();
        });
    };
    return QtConcurrent::task(std::move(run)).withArguments(file).onThreadPool(pool).withPriority(priority).spawn();
}

std::expected<Animation, QString> decodeNow(const QByteArray &file)
{
    Animation animation;
    std::optional<QString> error;
    readFrames(file, [&](const Decoded &result) {
        if (!result) {
            error = result.error();
        } else if (const auto *frame = std::get_if<Frame>(&*result)) {
            animation.append(*frame);
        } else {
            animation.finish(std::get<End>(*result).plays);
        }
        return true;
    });
    if (error) {
        return std::unexpected(*error);
    }
    return animation;
}

} // namespace ao::images
