# Acceptance cases: layout

Data for `docs/UI_MARKUP_PLAN.md` phases 1d (block, absolute, flex, text), 2 (grid) and V2
(chatbox skins, the legacy skin reader); each phase's runner reads the cases it supports, by
`read`. File layout: `internal/theme/testdata/accept/README.md`.

`-- case --` keys besides `name`:
- `read`: `theme` (default; the file sections are a theme folder and its first screen is laid
  out in the window), `skin` (a chatbox skin folder, laid out in the viewport), `legacyskin` (an
  AO2 `misc/<name>/` folder read by the legacy reader, then laid out in the viewport).
- `window: <w>x<h>`: the window in logical pixels, for `read: theme`. The screen root fills it.
- `viewport: <w>x<h>`: the viewport, for skins. `cqw`/`cqh` are 1% of it.
- `showname`, `message`: the text the viewport fills in.
- `side`: the `side` attribute on `<chatbox>`; `classes`: its classes, space separated.

## Test text measurer

Layout measures text through `TextMeasurer`; the runner's measurer makes every case computable
by hand:
- every character, the space included, advances `0.5 × font-size`;
- a line is `1.25 × font-size` tall unless `line-height` says otherwise;
- min-content is the widest word; the ellipsis is one character, `…`.

The font size is 16px unless the case sets one; the font family is ignored.

## `want`

One line per checked element: `<selector> <x>,<y> <w>x<h>`, the border box in logical pixels
relative to the window (or the viewport, for skins), compared within 0.01. `<selector>` must
match exactly one element. Two more forms:
- `<selector> lines: <line> | <line> ...`: the text lines of a paragraph, as wrapped;
- `<selector> absent`: the element is not laid out (`display: none`, or left out).
