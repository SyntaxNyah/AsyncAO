# Acceptance cases: values, selectors and cascade

Data for `docs/UI_MARKUP_PLAN.md` phase 1c (and V2 for transitions); the runner comes with 1c.
File layout: `internal/theme/testdata/accept/README.md`. Every case is a theme folder whose
`about` screen is loaded, expanded and styled.

`-- case --` keys besides `name`:
- `window: <w>x<h>`: the window size for `@media` (default `1280x720`).
- `user.css`: present as a file section named `user.css`, applied after the theme's sheets.
- `state: <selector> <state>...`: puts the one element `<selector>` matches in the given states
  (`hover`, `active`, `focus`, `checked`, `disabled`, `open`); one line per element.
- `screen-attr: <name>=<value>`: sets an attribute on the screen root (`server`, `area`).

## `want`

One line per checked value: `<selector> <property>: <value>`. `<selector>` uses the format's
own selector syntax and must match exactly one element. Values are computed values:
- lengths in `px` when absolute (`em`, `rem` resolved), `%` kept as `%` (layout resolves it),
  `auto` as `auto`;
- colours as `#rrggbbaa`, lowercase;
- keywords as written;
- a custom property as its text after `var()` substitution.

Shorthands are checked through their longhands (`background-color`, `padding-left`, …).
