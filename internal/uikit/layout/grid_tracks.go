package layout

import "github.com/SyntaxNyah/AsyncAO/internal/uikit/style"

func (c *context) sizeGridTracks(tracks []gridTrack, items []gridItem, along axis, containing Rect, definiteH bool, gap float32) {
	inner := along.size(containing)
	definite := along == horizontal || definiteH
	nonFR := gap * float32(max(0, len(tracks)-1))
	for trackIndex := range tracks {
		track := &tracks[trackIndex]
		track.frozen = false
		track.base = 0
		track.size = 0
		track.fr = 0
		track.fixed = false
		track.maxContent = track.source.Max.Unit == style.MaxContent
		minimum, minimumOK := c.resolveLength(track.source.Min, inner, containing, definite, 0)
		maximum, maximumOK := c.resolveLength(track.source.Max, inner, containing, definite, 0)
		if track.source.Max.Unit == style.Fr {
			track.fr = max(0, track.source.Max.Value)
			if minimumOK {
				track.base = minimum
			}
		} else if minimumOK && maximumOK {
			track.base = minimum
			track.size = maximum
			track.fixed = true
		} else if minimumOK {
			track.base = minimum
			track.size = minimum
		}
		if track.autoFit && along == horizontal && !gridColumnUsed(trackIndex, items) {
			track.base = 0
			track.size = 0
			track.fr = 0
			track.fixed = true
		}
	}
	for trackIndex := range tracks {
		track := &tracks[trackIndex]
		if track.fixed {
			nonFR += track.size
			continue
		}
		for itemIndex := range items {
			item := &items[itemIndex]
			start, span := item.col, item.colSpan
			if along == vertical {
				start, span = item.row, item.rowSpan
			}
			if start != int32(trackIndex) || span != 1 {
				continue
			}
			contribution := c.gridContribution(item, along, !track.maxContent, containing, definiteH)
			track.base = max(track.base, contribution)
		}
		track.size = track.base
		if track.fr == 0 {
			nonFR += track.size
		}
	}
	remaining := inner - nonFR
	factors := float32(0)
	for index := range tracks {
		if tracks[index].fr > 0 {
			factors += tracks[index].fr
		}
	}
	for round := 0; round < len(tracks) && factors > 0; round++ {
		clamped := false
		for index := range tracks {
			track := &tracks[index]
			if track.fr == 0 || track.frozen {
				continue
			}
			share := remaining * track.fr / factors
			if share < track.base {
				track.size = track.base
				track.frozen = true
				remaining -= track.base
				factors -= track.fr
				clamped = true
			}
		}
		if clamped {
			continue
		}
		for index := range tracks {
			track := &tracks[index]
			if track.fr > 0 && !track.frozen {
				track.size = remaining * track.fr / factors
				track.frozen = true
			}
		}
		break
	}
	for index := range tracks {
		track := &tracks[index]
		if track.fr > 0 && !track.frozen {
			track.size = track.base
		}
	}
}

func (c *context) gridContribution(item *gridItem, along axis, minimum bool, containing Rect, definiteH bool) float32 {
	b := &c.tree.Boxes[item.box]
	var size float32
	if along == vertical {
		size = b.Out.H
	} else {
		size = c.intrinsic(item.box, along, minimum)
		length := b.Style.Width
		if value, ok := c.resolveLength(length, containing.W, containing, true, b.Style.Font.Size); ok {
			size = c.clampDimension(b.Style, along, value, containing, definiteH)
		}
	}
	return size + item.margins[sideFor(along, true)] + item.margins[sideFor(along, false)]
}

func gridColumnUsed(column int, items []gridItem) bool {
	for index := range items {
		item := &items[index]
		if item.col <= int32(column) && int32(column) < item.col+item.colSpan {
			return true
		}
	}
	return false
}
