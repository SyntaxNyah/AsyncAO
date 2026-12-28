// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#pragma once

#include <algorithm>
#include <atomic>
#include <cstddef>
#include <span>
#include <utility>
#include <vector>

namespace ao::audio {

// A queue of fixed size from one thread to another. Neither ever waits for the other.
template<typename Item> class Ring
{
public:
    explicit Ring(std::size_t capacity) : m_items(capacity) { }

    [[nodiscard]] std::size_t readable() const
    {
        return m_written.load(std::memory_order_acquire) - m_taken.load(std::memory_order_acquire);
    }
    [[nodiscard]] std::size_t writable() const { return m_items.size() - readable(); }

    // For the writing thread. Leaves the item as it is when there is no room.
    [[nodiscard]] bool push(Item &item)
    {
        if (writable() == 0) {
            return false;
        }
        const std::size_t written = m_written.load(std::memory_order_relaxed);
        m_items[written % m_items.size()] = std::move(item);
        m_written.store(written + 1, std::memory_order_release);
        return true;
    }

    // Returns how many there was room for.
    [[nodiscard]] std::size_t write(std::span<const Item> items)
    {
        const std::size_t count = std::min(items.size(), writable());
        const std::size_t written = m_written.load(std::memory_order_relaxed);
        for (std::size_t i = 0; i < count; ++i) {
            m_items[(written + i) % m_items.size()] = items[i];
        }
        m_written.store(written + count, std::memory_order_release);
        return count;
    }

    // For the reading thread. The queue keeps nothing of an item that was taken.
    [[nodiscard]] bool pop(Item &item)
    {
        if (readable() == 0) {
            return false;
        }
        const std::size_t taken = m_taken.load(std::memory_order_relaxed);
        item = std::exchange(m_items[taken % m_items.size()], Item());
        m_taken.store(taken + 1, std::memory_order_release);
        return true;
    }

    // Returns how many there were.
    [[nodiscard]] std::size_t read(std::span<Item> items)
    {
        const std::size_t count = std::min(items.size(), readable());
        const std::size_t taken = m_taken.load(std::memory_order_relaxed);
        for (std::size_t i = 0; i < count; ++i) {
            items[i] = m_items[(taken + i) % m_items.size()];
        }
        m_taken.store(taken + count, std::memory_order_release);
        return count;
    }

    std::size_t skip(std::size_t most)
    {
        const std::size_t count = std::min(most, readable());
        m_taken.store(m_taken.load(std::memory_order_relaxed) + count, std::memory_order_release);
        return count;
    }

private:
    std::vector<Item> m_items;
    // Both only grow; an item's place is the rest of the division by the size.
    std::atomic<std::size_t> m_written = 0;
    std::atomic<std::size_t> m_taken = 0;
};

} // namespace ao::audio
