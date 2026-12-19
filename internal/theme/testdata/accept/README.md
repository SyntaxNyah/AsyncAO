# Acceptance cases: markup and CSS readers, theme loading

Data for `docs/UI_MARKUP_PLAN.md` phases 1a, 1b and 1f; the test runner comes with phase 1a.
The case layout is shared by every `testdata/accept/` folder (theme, uikit, uikit/style,
uikit/layout); each folder's README adds what its `want` lines mean.

## File layout

One case per `.txt` file. A line `-- <section> --` starts a section; the section runs to the
next such line.

- `-- case --` (first): `key: value` lines. `name` is required. Others by folder:
  - `read`: `markup` (the one file section is read with `ReadMarkup`), `css` (`ReadCSS`), or
    `theme` (the file sections are a theme folder, loaded with `LoadPackage`).
- `-- <path> --`: a file, by its path in the theme (or skin or effect) folder.
- `-- want --`: the expected output (format below). Absent: nothing is checked but problems.
- `-- problems --`: the expected problems, one per line, in any order:
  `<file>:<line>: <error|notice>: <text>`, where `<text>` must appear in the problem's message.
  The problems reported must be exactly these. Absent: the case expects no problems at all.

Blank lines at the end of a section are dropped; a file's text is everything else between its
header and the next header.

## `want` for `read: markup`

The tree under the root, implied elements included (`html`, `head` and `body` when a document,
a file starting with `<!doctype html>`, omits their tags; other files are fragments and get none), one node per line, two spaces of indent per level. An element is
`<tag attr="value" ...>` with attributes in source order (no closing tags); a text node is its
text in double quotes, after entities are decoded and whitespace runs are collapsed (not
trimmed).

## `want` for `read: css`

Style rules first, then `@media` blocks, then `@font-face`, then `@keyframes`, each group in
source order. A rule is its selectors (comma and space between them; compound parts and
combinators as written, one space around `>` and for descendants; nested `&` rules flattened
into full selectors, in source order after their parent; a rule with no declarations is not
listed), then ` {`, one declaration per line indented two spaces as `prop: value` (the value's
source text with whitespace runs collapsed to one space and trimmed), and `}`.
