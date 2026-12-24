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

} // namespace

void PageUpdate::followModel()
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
    if (element.attributes != fresh.attributes || element.classes != fresh.classes || element.id != fresh.id) {
        const bool matters
            = m_page.theme->styles.matterToSiblings(element, element.classes + fresh.classes, {element.id, fresh.id});
        element.attributes = std::move(fresh.attributes);
        element.classes = std::move(fresh.classes);
        element.id = std::move(fresh.id);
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

// Returns the place after the last element of the <repeat>.
std::size_t PageUpdate::updateRepeat(Node &node, std::size_t index, const Element &repeat, ModelChanges &changes)
{
    struct Shown
    {
        RepeatEntry *entry = nullptr;
        std::size_t start = 0;
        std::size_t elements = 0;
    };
    Element &element = *node.element;
    const auto isOfRepeat = [&repeat](const std::unique_ptr<Element> &child) {
        const RepeatEntry *entry = outermostEntry(*child);
        return entry != nullptr && entry->repeat == &repeat;
    };
    // What still stands before the list belongs to something that is gone.
    const auto start = element.children.begin() + static_cast<std::ptrdiff_t>(index);
    if (const auto first = std::find_if(start, element.children.end(), isOfRepeat); first != element.children.end()) {
        m_elements.removeChildren(node, index, static_cast<std::size_t>(std::distance(start, first)));
    }
    std::vector<Shown> shown;
    QList<Model::Entry> before;
    for (std::size_t i = index; i < element.children.size(); ++i) {
        RepeatEntry *entry = outermostEntry(*element.children.at(i));
        if (entry == nullptr || entry->repeat != &repeat) {
            break;
        }
        if (shown.empty() || shown.back().entry != entry) {
            shown.push_back({.entry = entry, .start = i});
            before.append(entry->values);
        }
        ++shown.back().elements;
    }

    const auto entries = m_page.model.lists.value(repeat.attributes.value(u"model"_s));
    const std::vector<std::optional<std::size_t>> kept = matchEntries(before, entries);
    // Old entries that stay for none of the new ones are filled with those that come at the same place.
    std::vector<std::size_t> nextKept(kept.size() + 1, shown.size());
    for (std::size_t i = kept.size(); i > 0; --i) {
        nextKept.at(i - 1) = kept.at(i - 1).value_or(nextKept.at(i));
    }

    // Which of the old ones each new entry takes over, and what goes. That goes at once, because a search can leave
    // little of a long list.
    std::vector<std::optional<std::size_t>> takenOver(kept.size());
    std::vector<std::size_t> gone;
    std::size_t next = 0;
    const auto dropUpTo = [&](std::size_t end) {
        for (; next < end; ++next) {
            for (std::size_t i = 0; i < shown.at(next).elements; ++i) {
                gone.push_back(shown.at(next).start + i);
            }
        }
    };
    for (std::size_t i = 0; i < kept.size(); ++i) {
        if (const std::optional<std::size_t> place = kept.at(i)) {
            dropUpTo(*place);
        }
        if (next < nextKept.at(i) || kept.at(i)) {
            takenOver.at(i) = next;
            ++next;
        }
    }
    dropUpTo(shown.size());
    m_elements.removeChildren(node, gone);

    // New elements come in together, so that a long list is not moved for each of them.
    std::vector<std::unique_ptr<Element>> added;
    const auto addWaiting = [&] {
        const std::size_t count = added.size();
        m_elements.addChildren(node, index, std::exchange(added, {}));
        index += count;
    };
    for (std::size_t i = 0; i < kept.size(); ++i) {
        const Model::Entry &entry = entries.at(static_cast<qsizetype>(i));
        const std::optional<std::size_t> old = takenOver.at(i);
        if (old) {
            addWaiting();
        }
        if (old && kept.at(i) && !changes.reach(repeat, *shown.at(*old).entry)) {
            // The next comparison is quick when both share the same values.
            shown.at(*old).entry->values = entry;
            index += shown.at(*old).elements;
            continue;
        }
        const std::unique_ptr<Element> filled = fillInEntry(repeat, entry, m_page.model);
        if (!old) {
            for (auto &wanted : filled->children) {
                added.push_back(complete(std::move(wanted)));
            }
            continue;
        }
        std::size_t left = shown.at(*old).elements;
        for (auto &wanted : filled->children) {
            left -= updateChild(node, index, std::move(wanted), changes, index + left);
            ++index;
        }
        m_elements.removeChildren(node, index, left);
    }
    addWaiting();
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
    Box &box = *node.box->children.at(placeOfBox(*node.box, child, index));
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
    const bool hasNewStyle
        = element.classes != fresh.classes || element.id != fresh.id || element.attributes != fresh.attributes;
    element.entry = std::move(fresh.entry);
    element.attributes = std::move(fresh.attributes);
    element.classes = std::move(fresh.classes);
    element.id = std::move(fresh.id);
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
