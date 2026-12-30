// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "viewport/frametextures.h"

#include <QLoggingCategory>

#include <rhi/qrhi.h>
#include <vector>

namespace ao::viewport {

namespace {

Q_STATIC_LOGGING_CATEGORY(lcTextures, "ao.viewport.textures", QtInfoMsg)

std::unique_ptr<QRhiSampler> makeSampler(QRhi &rhi, QRhiSampler::Filter filter, QRhiSampler::Filter copies)
{
    std::unique_ptr<QRhiSampler> sampler(
        rhi.newSampler(filter, filter, copies, QRhiSampler::ClampToEdge, QRhiSampler::ClampToEdge));
    sampler->create();
    return sampler;
}

} // namespace

FrameTextures::FrameTextures(QRhi &rhi, const QColor &ground)
    : m_rhi(rhi), m_smooth(makeSampler(rhi, QRhiSampler::Linear, QRhiSampler::None)),
      m_reduced(makeSampler(rhi, QRhiSampler::Linear, QRhiSampler::Linear)),
      m_hard(makeSampler(rhi, QRhiSampler::Nearest, QRhiSampler::None)), m_groundColor(ground)
{
    m_ground.texture.reset(rhi.newTexture(QRhiTexture::RGBA8, QSize(1, 1)));
    m_ground.texture->create();
    m_ground.smooth = bind(*m_ground.texture, *m_smooth);
}

FrameTextures::~FrameTextures() = default;

std::unique_ptr<QRhiShaderResourceBindings> FrameTextures::bind(QRhiTexture &texture, QRhiSampler &sampler) const
{
    std::unique_ptr<QRhiShaderResourceBindings> bindings(m_rhi.newShaderResourceBindings());
    bindings->setBindings(
        {QRhiShaderResourceBinding::sampledTexture(0, QRhiShaderResourceBinding::FragmentStage, &texture, &sampler)});
    bindings->create();
    return bindings;
}

FrameTextures::Texture FrameTextures::make(const WantedFrame &frame, QRhiResourceUpdateBatch &updates) const
{
    QImage image = frame.image;
    QRect part = frame.part;
    const int largest = m_rhi.resourceLimit(QRhi::TextureSizeMax);
    if (part.width() > largest || part.height() > largest) {
        image = image.copy(part).scaled(part.size().boundedTo({largest, largest}), Qt::IgnoreAspectRatio,
                                        Qt::SmoothTransformation);
        part = image.rect();
    }
    QRhiTexture::Format format = QRhiTexture::BGRA8;
    if (QSysInfo::ByteOrder == QSysInfo::BigEndian || !m_rhi.isTextureFormatSupported(format)) {
        format = QRhiTexture::RGBA8;
        image.convertTo(image.hasAlphaChannel() ? QImage::Format_RGBA8888_Premultiplied : QImage::Format_RGBX8888);
    }

    Texture made;
    const QRhiTexture::Flags flags = frame.hasSmallerCopies
        ? QRhiTexture::Flags(QRhiTexture::MipMapped | QRhiTexture::UsedWithGenerateMips)
        : QRhiTexture::Flags();
    made.texture.reset(m_rhi.newTexture(format, part.size(), 1, flags));
    made.bytes = bytesOf(frame);
    if (!made.texture->create()) {
        qCWarning(lcTextures) << "no texture for a frame of" << part.size();
        made.texture.reset();
        return made;
    }
    QRhiTextureSubresourceUploadDescription pixels(image);
    pixels.setSourceTopLeft(part.topLeft());
    pixels.setSourceSize(part.size());
    updates.uploadTexture(made.texture.get(), QRhiTextureUploadEntry(0, 0, pixels));
    if (frame.hasSmallerCopies) {
        updates.generateMips(made.texture.get());
    }
    made.smooth = bind(*made.texture, frame.hasSmallerCopies ? *m_reduced : *m_smooth);
    made.hard = bind(*made.texture, *m_hard);
    return made;
}

bool FrameTextures::copy(const QList<WantedFrame> &wanted, qsizetype neededNow, QRhiResourceUpdateBatch &updates)
{
    // Takes about a millisecond.
    constexpr qint64 mostBytesPerDraw = qint64{4} * 1024 * 1024;
    if (!m_isGroundCopied) {
        QImage pixel(1, 1, QImage::Format_RGBA8888_Premultiplied);
        pixel.fill(m_groundColor);
        updates.uploadTexture(m_ground.texture.get(), pixel);
        m_isGroundCopied = true;
    }
    ++m_draws;
    qint64 copied = 0;
    bool isOneLeft = false;
    for (qsizetype i = 0; i < wanted.size(); ++i) {
        const WantedFrame &frame = wanted.at(i);
        const Key key{.image = frame.image.cacheKey(), .hasSmallerCopies = frame.hasSmallerCopies};
        if (const auto found = m_textures.find(key); found != m_textures.end()) {
            found->second.lastWanted = m_draws;
            continue;
        }
        // One always goes, or a single large frame would wait for ever.
        if (i >= neededNow && copied > 0 && copied + bytesOf(frame) > mostBytesPerDraw) {
            isOneLeft = true;
            continue;
        }
        Texture made = make(frame, updates);
        made.lastWanted = m_draws;
        copied += made.bytes;
        m_bytes += made.bytes;
        m_textures.emplace(key, std::move(made));
    }
    makeRoom();
    return isOneLeft;
}

void FrameTextures::makeRoom()
{
    while (m_bytes > mostBytes) {
        const auto oldest
            = std::ranges::min_element(m_textures, {}, [](const auto &entry) { return entry.second.lastWanted; });
        if (oldest == m_textures.end() || oldest->second.lastWanted == m_draws) {
            return;
        }
        m_bytes -= oldest->second.bytes;
        m_textures.erase(oldest);
    }
}

QRhiShaderResourceBindings *FrameTextures::bindings(const ShownLayer &layer) const
{
    const auto found = m_textures.find({.image = layer.image().cacheKey(), .hasSmallerCopies = layer.isReduced()});
    if (found == m_textures.end()) {
        return nullptr;
    }
    return layer.hasHardPixels ? found->second.hard.get() : found->second.smooth.get();
}

} // namespace ao::viewport
