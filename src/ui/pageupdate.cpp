// SPDX-FileCopyrightText: 2026 SyntaxNyah
// SPDX-License-Identifier: GPL-3.0-or-later

#include "ui/pageupdate.h"

#include "ui/entrymatch.h"

#include <algorithm>
#include <optional>
#include <utility>
#include <vector>

namespace ao::ui {

using namespace Qt::StringLiterals;

namespace {

bool isSame(const Element &element, const Element &fresh)
{
    return element.source == fresh.source && element.tag == fresh.tag
        && element.attributes.value(u"key"_s) == fresh.attributes.value(u"key"_s);
}

// Of the outermost <repeat> around the element.
RepeatEntry *outermostEntry(const Element &element)
{
    RepeatEntry *entry = element.entry.get();
    while (entry != nullptr && entry->around != nullptr) {
        entry = entry->around.get();
    }
    return entry;
}

bool lookDifferent(const Element &a, const Element &b)
{
    return a.attributes != b.attributes || a.classes != b.classes || a.id != b.id;
}

void takeLook(Element &element, Element &fresh)
{
    element.attributes = std::move(fresh.attributes);
    element.classes = std::move(fresh.classes);
    element.id = std::move(fresh.id);
}

// The elements of one entry of a <repeat>, as they are on the page.
struct ShownEntry
{
    RepeatEntry *entry = nullptr;
    std::size_t start = 0;
    std::size_t elementCount = 0;
};

RepeatEntry *entryOfRepeat(const Element &element, const Element &repeat)
{
    RepeatEntry *entry = outermostEntry(element);
    return entry != nullptr && entry->repeat == &repeat ? entry : nullptr;
}

std::vector<ShownEntry> shownEntriesOf(const Element &parent, std::size_t start, const Element &repeat)
{
    std::vector<ShownEntry> shown;
    for (std::size_t i = start; i < parent.children.size(); ++i) {
        RepeatEntry *entry = entryOfRepeat(*parent.children.at(i), repeat);
        if (entry == nullptr) {
            break;
        }
        if (shown.empty() || shown.back().entry != entry) {
            shown.push_back({.entry = entry, .start = i});
        }
        ++shown.back().elementCount;
    }
    return shown;
}

// What happens to the shown entries when the list has changed.
struct EntryPlan
{
    // For each new entry, the shown one whose elements it uses; nothing when it needs elements of its own.
    std::vector<std::optional<std::size_t>> reusedEntries;
    // The indexes of the elements that no new entry uses.
    std::vector<std::size_t> removedElements;
};

// Each new entry with a match uses the elements of that match. One without a match uses the next shown entry that would
// go otherwise, if there is one before the next match.
EntryPlan planEntries(const std::vector<ShownEntry> &shown, const std::vector<std::optional<std::size_t>> &matches)
{
    // For each new entry, the match of itself or of the first one after it that has any.
    std::vector<std::size_t> nextMatch(matches.size() + 1, shown.size());
    for (std::size_t i = matches.size(); i > 0; --i) {
        nextMatch.at(i - 1) = matches.at(i - 1).value_or(nextMatch.at(i));
    }

    EntryPlan plan{.reusedEntries = std::vector<std::optional<std::size_t>>(matches.size()), .removedElements = {}};
    std::size_t nextShown = 0;
    const auto removeUpTo = [&](std::size_t end) {
        for (; nextShown < end; ++nextShown) {
            const ShownEntry &removed = shown.at(nextShown);
            for (std::size_t i = 0; i < removed.elementCount; ++i) {
                plan.removedElements.push_back(removed.start + i);
            }
        }
    };
    for (std::size_t i = 0; i < matches.size(); ++i) {
        if (const std::optional<std::size_t> match = matches.at(i)) {
            removeUpTo(*match);
        }
        if (matches.at(i) || nextShown < nextMatch.at(i)) {
            plan.reusedEntries.at(i) = nextShown;
            ++nextShown;
        }
    }
    removeUpTo(shown.size());
    return plan;
}

} // namespace

void PageUpdate::applyModel()
{
    const std::unique_ptr<Element> fresh = outline(*m_page.content->source, m_page.model);
    ModelChanges changes(m_filledIn, m_page.model);
    updateElement(m_page.nodes.root(), *fresh, changes);
    m_filledIn = m_page.model;
    m_page.siblingMatches.clear();
    m_styles.restyleOtherChildren();
}

void PageUpdate::updateElement(Node &node, Element &fresh, ModelChanges &changes)
{
    Element &element = *node.element;
    element.entry = std::move(fresh.entry);
    if (lookDifferent(element, fresh)) {
        const bool matters
            = m_page.theme->styles.matterToSiblings(element, element.classes + fresh.classes, {element.id, fresh.id});
        takeLook(element, fresh);
        m_elements.applyAttributes(node);
        m_elements.updatePlaceholder(node);
        m_styles.needRestyle(node, matters);
        m_styles.changedInside(node);
    }

    if (fresh.isUnfilled) {
        fresh.entry = element.entry;
        fillInLazy(fresh, m_page.model);
    }

    std::size_t index = 0;
    for (auto &wanted : fresh.children) {
        if (wanted->isOutline) {
            index = updateRepeat(node, index, *wanted->source, changes);
        } else {
            updateChild(node, index, std::move(wanted), changes, element.children.size());
            ++index;
        }
    }
    m_elements.removeChildren(node, index, element.children.size() - index);
}

// Returns the index after the last element of the <repeat>.
std::size_t PageUpdate::updateRepeat(Node &node, std::size_t index, const Element &repeat, ModelChanges &changes)
{
    Element &element = *node.element;
    // What still stands before the list belongs to something that is gone.
    const auto isOfRepeat
        = [&repeat](const std::unique_ptr<Element> &child) { return entryOfRepeat(*child, repeat) != nullptr; };
    const auto start = element.children.begin() + static_cast<std::ptrdiff_t>(index);
    if (const auto first = std::find_if(start, element.children.end(), isOfRepeat); first != element.children.end()) {
        m_elements.removeChildren(node, index, static_cast<std::size_t>(std::distance(start, first)));
    }

    const std::vector<ShownEntry> shown = shownEntriesOf(element, index, repeat);
    QList<Model::Entry> shownValues;
    for (const ShownEntry &entry : shown) {
        shownValues.append(entry.entry->values);
    }
    const auto entries = m_page.model.lists.value(repeat.attributes.value(u"model"_s));
    const std::vector<std::optional<std::size_t>> matches = matchEntries(shownValues, entries);
    const EntryPlan plan = planEntries(shown, matches);
    // At once, because a search can leave little of a long list.
    m_elements.removeChildren(node, plan.removedElements);

    // New elements come in together, so that a long list is not moved for each of them.
    std::vector<std::unique_ptr<Element>> added;
    const auto insertAdded = [&] {
        const std::size_t count = added.size();
        m_elements.addChildren(node, index, std::exchange(added, {}));
        index += count;
    };
    for (std::size_t i = 0; i < matches.size(); ++i) {
        const Model::Entry &values = entries.at(static_cast<qsizetype>(i));
        const std::optional<std::size_t> reused = plan.reusedEntries.at(i);
        if (!reused) {
            const std::unique_ptr<Element> filled = fillInEntry(repeat, values, m_page.model);
            for (auto &wanted : filled->children) {
                added.push_back(complete(std::move(wanted)));
            }
            continue;
        }
        insertAdded();
        const ShownEntry &entry = shown.at(*reused);
        if (matches.at(i) && !changes.reach(repeat, *entry.entry)) {
            // The next comparison is quick when both share the same values.
            entry.entry->values = values;
            index += entry.elementCount;
        } else {
            index = updateEntry(node, index, entry.elementCount, *fillInEntry(repeat, values, m_page.model), changes);
        }
    }
    insertAdded();
    return index;
}

// Turns the elements of a shown entry into those of another one. Returns the index after its last element.
std::size_t PageUpdate::updateEntry(Node &node, std::size_t index, std::size_t shownCount, Element &filled,
                                    ModelChanges &changes)
{
    std::size_t remaining = shownCount;
    for (auto &wanted : filled.children) {
        remaining -= updateChild(node, index, std::move(wanted), changes, index + remaining);
        ++index;
    }
    m_elements.removeChildren(node, index, remaining);
    return index;
}

// It can have outlines inside.
std::unique_ptr<Element> PageUpdate::complete(std::unique_ptr<Element> wanted) const
{
    const bool isComplete = wanted->entry != nullptr || wanted->source == nullptr;
    return isComplete ? std::move(wanted) : fillIn(*wanted->source, m_page.model);
}

// Everything is in the order of the theme, so what is missing in between is gone, and what is not found before the end
// is new. Returns how many of the elements up to there are used up.
std::size_t PageUpdate::updateChild(Node &node, std::size_t index, std::unique_ptr<Element> wanted,
                                    ModelChanges &changes, std::size_t end)
{
    Element &element = *node.element;
    const auto start = element.children.begin() + static_cast<std::ptrdiff_t>(index);
    const auto last = element.children.begin() + static_cast<std::ptrdiff_t>(end);
    const auto found = std::find_if(start, last, [&wanted](const auto &child) { return isSame(*child, *wanted); });
    if (found == last) {
        std::vector<std::unique_ptr<Element>> added;
        added.push_back(complete(std::move(wanted)));
        m_elements.addChildren(node, index, std::move(added));
        return 0;
    }
    const auto skipped = static_cast<std::size_t>(std::distance(start, found));
    m_elements.removeChildren(node, index, skipped);
    Element &child = *element.children.at(index);
    Box &box = *node.box->children.at(indexOfBox(*node.box, child, index));
    if (child.isUnfilled) {
        updateUnfilled(node, child, box, *wanted);
        return skipped + 1;
    }
    if (!child.isText()) {
        updateElement(*m_page.nodes.find(&box), *wanted, changes);
        return skipped + 1;
    }
    if (child.text.isEmpty() != wanted->text.isEmpty()) {
        m_styles.changedChildren(node);
    }
    child.entry = std::move(wanted->entry);
    child.text = wanted->text;
    child.asWritten = wanted->asWritten;
    m_page.setText(box, shownText(child, node.box->style));
    return skipped + 1;
}

void PageUpdate::updateUnfilled(Node &parent, Element &element, Box &box, Element &fresh)
{
    const bool matters
        = m_page.theme->styles.matterToSiblings(element, element.classes + fresh.classes, {element.id, fresh.id});
    const bool hasNewStyle = lookDifferent(element, fresh);
    element.entry = std::move(fresh.entry);
    takeLook(element, fresh);
    if (hasNewStyle) {
        m_styles.changedInside(parent);
    }
    if (matters) {
        m_styles.needRestyle(parent, false);
    } else if (hasNewStyle) {
        m_styles.styleUnfilled(box);
    }
}

} // namespace ao::ui
