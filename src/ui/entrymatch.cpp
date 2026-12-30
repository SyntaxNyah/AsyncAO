// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/entrymatch.h"

#include <QHash>

#include <algorithm>
#include <utility>

namespace ao::ui {

namespace {

using Places = std::vector<std::optional<std::size_t>>;

// The longest part of the places that goes up, without the others.
Places ascending(const Places &places)
{
    // The best end so far for every length, and what comes before each place.
    std::vector<std::size_t> ends;
    Places previous(places.size());
    for (std::size_t i = 0; i < places.size(); ++i) {
        const std::optional<std::size_t> index = places.at(i);
        if (!index) {
            continue;
        }
        const auto end = std::ranges::lower_bound(ends, *index, {},
                                                  [&places](std::size_t at) { return places.at(at).value_or(0); });
        if (end != ends.begin()) {
            previous.at(i) = *(end - 1);
        }
        if (end == ends.end()) {
            ends.push_back(i);
        } else {
            *end = i;
        }
    }
    Places kept(places.size());
    for (std::optional<std::size_t> i = ends.empty() ? std::nullopt : std::optional(ends.back()); i;
         i = previous.at(*i)) {
        kept.at(*i) = places.at(*i);
    }
    return kept;
}

// For lists of which one only has entries of the other, in the same order, such as while the player types a search:
// where each entry of the shorter one is in the longer one. Nothing for others.
std::optional<std::vector<std::size_t>> indexesOfAll(const QList<Model::Entry> &shorter,
                                                     const QList<Model::Entry> &longer)
{
    std::vector<std::size_t> places;
    places.reserve(static_cast<std::size_t>(shorter.size()));
    for (qsizetype i = 0; i < longer.size() && std::cmp_less(places.size(), shorter.size()); ++i) {
        if (longer.at(i) == shorter.at(static_cast<qsizetype>(places.size()))) {
            places.push_back(static_cast<std::size_t>(i));
        }
    }
    return std::cmp_equal(places.size(), shorter.size()) ? std::optional(places) : std::nullopt;
}

} // namespace

std::vector<std::optional<std::size_t>> matchEntries(const QList<Model::Entry> &before,
                                                     const QList<Model::Entry> &after)
{
    Places places(static_cast<std::size_t>(after.size()));
    if (after.size() <= before.size()) {
        if (const auto all = indexesOfAll(after, before)) {
            std::ranges::copy(*all, places.begin());
            return places;
        }
    } else if (const auto all = indexesOfAll(before, after)) {
        for (std::size_t i = 0; i < all->size(); ++i) {
            places.at(all->at(i)) = i;
        }
        return places;
    }
    // As a rule most of a list stays, so the start and the end are compared directly.
    const qsizetype shorter = std::min(before.size(), after.size());
    qsizetype start = 0;
    while (start < shorter && before.at(start) == after.at(start)) {
        places.at(static_cast<std::size_t>(start)) = static_cast<std::size_t>(start);
        ++start;
    }
    qsizetype end = 0;
    while (end < shorter - start && before.at(before.size() - 1 - end) == after.at(after.size() - 1 - end)) {
        places.at(static_cast<std::size_t>(after.size() - 1 - end)) = static_cast<std::size_t>(before.size() - 1 - end);
        ++end;
    }
    if (start + end == shorter) {
        return places;
    }

    // From the last to the first, so that the first of several equal ones is taken first.
    QHash<Model::Entry, std::vector<std::size_t>> known;
    for (qsizetype i = before.size() - end - 1; i >= start; --i) {
        known[before.at(i)].push_back(static_cast<std::size_t>(i));
    }
    for (qsizetype i = start; i < after.size() - end; ++i) {
        const auto found = known.find(after.at(i));
        if (found != known.end() && !found->empty()) {
            places.at(static_cast<std::size_t>(i)) = found->back();
            found->pop_back();
        }
    }
    Places kept = ascending(places);
    // After sorting a list the other way round hardly any can stay, and giving the elements other entries is quicker
    // than making new ones.
    const qsizetype stays = std::ranges::count_if(kept, [](const auto &index) { return index.has_value(); });
    if ((stays - start - end) * 2 >= shorter - start - end) {
        return kept;
    }
    for (qsizetype i = start; i < after.size() - end; ++i) {
        places.at(static_cast<std::size_t>(i)).reset();
    }
    return places;
}

} // namespace ao::ui
