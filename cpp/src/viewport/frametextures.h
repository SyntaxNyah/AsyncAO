#pragma once

#include "viewport/scene.h"

#include <QList>

#include <memory>
#include <unordered_map>

class QRhi;
class QRhiResourceUpdateBatch;
class QRhiSampler;
class QRhiShaderResourceBindings;
class QRhiTexture;

namespace ao::viewport {

// The frames on the graphics card. They are copied there before they show, a few at a time, so that a new frame only
// means drawing another texture. Lives on the render thread.
class FrameTextures
{
public:
    explicit FrameTextures(QRhi &rhi);
    ~FrameTextures();
    Q_DISABLE_COPY_MOVE(FrameTextures)

    // Copies the first ones, which are needed at once, and as many others as this draw has time for. Says whether some
    // are left for the next one. Frames that are not wanted any more stay as long as there is room.
    [[nodiscard]] bool copy(const QList<WantedFrame> &wanted, qsizetype neededNow, QRhiResourceUpdateBatch &updates);
    static constexpr qint64 mostBytes = qint64{256} * 1024 * 1024;

    // What draws a frame, which must be one of those needed at once; null when the graphics card had no room for it.
    [[nodiscard]] QRhiShaderResourceBindings *bindings(const ShownLayer &layer) const;
    // The same for a black pixel.
    [[nodiscard]] QRhiShaderResourceBindings &black() const { return *m_black.smooth; }

private:
    struct Key
    {
        qint64 image = 0;
        bool hasSmallerCopies = false;
        bool operator==(const Key &) const = default;
    };
    struct KeyHash
    {
        std::size_t operator()(const Key &key) const { return qHashMulti(0, key.image, key.hasSmallerCopies); }
    };
    struct Texture
    {
        std::unique_ptr<QRhiTexture> texture;
        std::unique_ptr<QRhiShaderResourceBindings> smooth;
        std::unique_ptr<QRhiShaderResourceBindings> hard;
        qint64 bytes = 0;
        // The last draw it was wanted for.
        quint64 lastWanted = 0;
    };

    [[nodiscard]] Texture make(const WantedFrame &frame, QRhiResourceUpdateBatch &updates) const;
    [[nodiscard]] std::unique_ptr<QRhiShaderResourceBindings> bind(QRhiTexture &texture, QRhiSampler &sampler) const;
    void makeRoom();

    QRhi &m_rhi;
    std::unique_ptr<QRhiSampler> m_smooth;
    std::unique_ptr<QRhiSampler> m_reduced;
    std::unique_ptr<QRhiSampler> m_hard;
    std::unordered_map<Key, Texture, KeyHash> m_textures;
    Texture m_black;
    bool m_isBlackCopied = false;
    qint64 m_bytes = 0;
    quint64 m_draws = 0;
};

} // namespace ao::viewport
