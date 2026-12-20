# The AsyncAO theme format, version 2

**Status: format version 2, being implemented** (`docs/UI_MARKUP_PLAN.md`). A version 2
theme is HTML for structure and CSS for look, read, laid out and drawn by AsyncAO. There is no
JavaScript: everything that acts is AsyncAO's own code, reached through named actions.

Version 1 (`asyncao_theme.ini` beside an AO2 theme) is described in `THEME-FORMAT-v1.md`. It is
read until the courtroom moves to version 2, then refused. AO2 themes are refused today. There
is no converter.

This document also covers the two formats that share the theme's HTML and CSS reader but are
not themes: **chatbox skins** (section 10) and **effects** (section 13).

Contents:
1. Theme folder
2. `layout.html`
3. Elements and attributes
4. Bindings and actions
5. Templates and modules
6. `repeat`
7. CSS
8. Controls and Go-drawn elements
9. `user.css` and the settings sheet
10. Chatbox skins
11. Subthemes
12. Sounds
13. Effects
14. AO2 `misc/` folders
15. Limits and errors

---

## 1. Theme folder

```
themes/<name>/
  layout.html            required: <head> metadata, <body> with <screen> elements
  tokens.css             palette, spacing, radius, fonts, durations (custom properties)
  base.css               one complete look for every element, state and variant, made of tokens
  style.css              screen arrangement (grid areas, media queries)
  modules/*.html         one module per file
  templates/*.html       reusable elements
  images/  fonts/  sounds/
  chatbox/               optional default chatbox (section 10)
  subthemes/<sub>/       optional look-only variants (section 11)
```

Only `layout.html` is required. Every other file is reached from it, by `<link>`,
`<module src>`, `url()` or `src=`, as a path relative to the file that names it and inside the
theme folder. A path with `..` that leaves the folder, an absolute path, a symlink out of the
folder or a URL with a scheme (`http:`, `file:`, `data:`) is a load error.

**A theme is a whole unit.** There is no parent theme, no fallback to the built-in default
theme or to AsyncAO, and no partial theme that replaces one image. What a theme leaves out is
not drawn: a theme without a `charselect` screen shows nothing there, and the theme report
lists it. A minimal theme is valid. New themes start as a copy of the built-in default theme.

The suggested files (`tokens.css` → `base.css` → `style.css`) are a convention for reuse, not a
rule: tokens are custom properties; `base.css` builds every element, state and variant from
them; templates and one-offs build on that.

AsyncAO ships one built-in theme, `default`. Starting AsyncAO with `-theme=default` uses it for
that run without changing the saved choice. A theme folder named `default` on disk is a
separate theme, listed under its own title.

## 2. `layout.html`

```html
<!doctype html>
<html>
<head>
  <title>Night Court</title>
  <meta name="format"      content="2">
  <meta name="version"     content="1.4">
  <meta name="author"      content="Someone">
  <meta name="license"     content="CC-BY-4.0">
  <meta name="description" content="A dark courtroom.">
  <link rel="stylesheet" href="tokens.css">
  <link rel="stylesheet" href="base.css">
  <link rel="stylesheet" href="style.css">
  <link rel="templates"  href="templates/buttons.html">
  <link rel="sound" name="evidence_present" href="sounds/present.opus">
  <link rel="subtheme" href="subthemes/night/" title="Night">
</head>
<body>
  <screen name="courtroom">
    <module src="modules/viewport.html"    class="viewport"></module>
    <module src="modules/side.html"        class="side"></module>
    <module src="modules/ic-controls.html" class="controls"></module>
  </screen>
  <screen name="charselect">
    <module src="modules/charselect.html"></module>
  </screen>
  <screen name="about">
    <module src="modules/about.html"></module>
  </screen>
</body>
</html>
```

**Metadata.** `<title>` names the theme. `<meta>` names `format`, `version`, `author`,
`license`, `description`. `format` is the format's major version, `2`; a newer major version is
refused.

**`<link>`** in `<head>`:

| `rel` | Meaning |
|---|---|
| `stylesheet` | a CSS file; sheets apply in `<link>` order |
| `templates` | an HTML file of `<template>` elements (section 5) |
| `sound` | one of the theme's sounds (section 12) |
| `subtheme` | one subtheme folder, with `title` (section 11) |

**Screens.** Screen names are a fixed list owned by AsyncAO: `servers`, `charselect`,
`courtroom`, `settings`, `about`, `wardrobe`, and the ones added as AsyncAO moves its screens.
An unknown name is a load error. A screen the theme does not declare shows nothing, and the
theme report lists it.

A `<screen>` root carries attributes AsyncAO sets, for selectors:

| Attribute | Value |
|---|---|
| `server` | the server's name as its tab shows it (the list entry the player connected through: master list, favorite or direct connect); a renamed favorite no longer matches |
| `area` | the area's ID: its 0-based position in the server's area list, as the `PU` packet sends it and `ARUP` counts; absent when the server never sends `PU` area updates |
| `subtheme` | the active subtheme's name (section 11) |

```css
screen[server="Night Court RP"][area="3"] .side { --accent: #b04060; }
```

## 3. Elements and attributes

| Group | Elements |
|---|---|
| Structure | `html`, `head`, `body` (in `layout.html`), `screen`, `module` (`src`, or its content inline), `template` (`name`, `params`), `slot`, `repeat` (`model`, `as`), `tabs`/`tab` (`title`), `dialog` (a floating panel above the screen) |
| Plain | `div`, `span`, `img` (`src`), `button`, `option` (inside `select`), `link`, `meta`, `title`, `style` |
| Controls | `input` (`type` = `text`, `checkbox`, `range`, `color`), `textarea`, `select` (section 8) |
| Go-drawn | `viewport`, `chat-log` (`source` = `ic` or `ooc`), `mascot` (section 8) |
| Text | text content with `{binding}` inside it; `{{` and `}}` for literal braces |

Attributes on any element:

| Attribute | Meaning |
|---|---|
| `id`, `class` | as in HTML |
| `style` | custom properties only: `style="--x: 18%"` |
| `if` | a condition (section 4); the element is left out while it is false |
| `class.<name>` | `class.taken="{char.taken}"` adds the class `taken` while the binding is true |
| `on-click`, `on-right-click`, `on-submit`, `on-wheel` | an action (section 4) |
| `bind` | inputs only: the value the input edits (section 4) |
| `disabled` | `disabled="{bool binding}"` |
| `title` | tooltip |

A template instance also takes its declared params (section 5).

**Strict HTML.** Invalid HTML is a load error with its file and line; AsyncAO never repairs it.
- What HTML accepts loads; AsyncAO is no stricter and no looser than HTML. Tags HTML lets you
  leave out may be left out, by HTML's rules: the `<html>`, `<head>` and `<body>` start and end
  tags (in `layout.html`, the one document; other files are fragments), and `</option>` before
  another `<option>` or the end of its `<select>`. Every other
  element that is not void needs its end tag, and end tags close the innermost open element.
- `/>` is allowed only on void elements: `img`, `input`, `link`, `meta`, `br`, `col`, `area`,
  `hr`, `source`, `wbr`. `<slot/>`, `<module src="x"/>` and `<div/>` are errors; write
  `<slot></slot>`. A self-closed `<textarea/>`, `<style/>` or `<title/>` would, in HTML, start
  raw text that runs to the end of the file.
- Attribute values need no quotes, as in HTML; an unquoted value ends at a space or `>`, so in
  `<img src=a.png/>` the slash is part of the value.
- HTML's named entities work. Tag and attribute names are not
case sensitive. Comments and the doctype are ignored; text that is only whitespace between
elements is dropped, and runs of whitespace in text become one space.

**Vocabulary is strict.** An unknown element, attribute, CSS property, at-rule or binding name
is a load error with its file and line. Not allowed anywhere: `<script>`, `on*` attributes other
than the four above, `href` on anything but `<link>`.

## 4. Bindings and actions

**Values.** `{name}` reads a value AsyncAO provides: `server.name`, `ic.message`, or inside a
`repeat … as="char"`, `char.name`. The names each screen offers are listed in the theme
report. A name that does not exist is a load error.

**Two-way.** `bind="ic.message"` makes an `input` (every `type`), `textarea` or `select` edit
that value.

**Conditions.** `if="server.can_flip && !ic.locked"`: `!`, `&&`, `||`, parentheses, and `==`
or `!=` against a string or integer literal.

**Actions.** `on-click="ic.shout(objection)"`. Two kinds:
- AsyncAO's actions: `ic.send`, `ic.shout(objection)`, `charselect.pick({char.id})`,
  `music.play({track.name})`, …; the theme report lists them with their parameter counts.
- Built-in UI actions: `toggle(#id)`, `show(#id)`, `hide(#id)`, `screen(name)`
  (`screen(back)` returns to the previous screen), `set(name, value)`.

Arguments are literals or bindings. A wrong number of arguments is a load error.

**Keys are not the theme's.** There is no hotkey element or attribute. AsyncAO's key settings
map keys to the same actions buttons call.

## 5. Templates and modules

```html
<!-- templates/buttons.html -->
<template name="shout-button" params="shout tint=var(--accent)">
  <style>
    .shout     { font-style: italic; font-weight: 800; }
    .shout img { object-fit: contain; }
  </style>
  <button class="shout" style="--button-ink: {tint}" on-click="ic.shout({shout})">
    <img src="images/{shout}.png"/>
  </button>
</template>

<template name="panel" params="title">
  <div class="panel">
    <span class="panel-title">{title}</span>
    <slot></slot>
  </div>
</template>
```

```html
<shout-button shout="objection"></shout-button>
<panel title="Evidence"><repeat model="court.evidence" as="ev">…</repeat></panel>
```

- A template is used by its name as a tag. A param written `name=default` has a default; a
  param without one is required, and leaving it out is a load error.
- `<slot></slot>` is replaced by the instance's children. A template has at most one slot.
- A `<style>` inside a template or a module applies only inside its instances. Content passed
  into a `<slot></slot>` belongs to the file that wrote it, so the template's scoped rules do not
  reach it.
- A template that uses itself, directly or through others, is a load error; nesting is capped
  (section 15).
- A module is a part of a screen in its own file (`<module src>`), or written inline inside
  `<module>`.

## 6. `repeat`

```html
<div class="roster">
  <repeat model="charselect.characters" as="char">
    <button class="char" class.taken="{char.taken}" on-click="charselect.pick({char.id})">
      <img src="{char.icon}"/>
      <span class="name">{char.name}</span>
    </button>
  </repeat>
</div>
```

The body is laid out once per row of an AsyncAO list; `as` names the row inside it. Inside a
scroll container, only the rows in view are laid out and drawn, **when the body has a fixed
size**: a `height`, or an `aspect-ratio` in a grid with fixed tracks. A body without a fixed
size is laid out whole, up to a cap (section 15), and the theme report says it is slow.

## 7. CSS

### 7.1 What is supported

| Area | Supported |
|---|---|
| Selectors | `*`, tag, `.class`, `#id`, `[attr]`, `[attr=value]`, `~=`, `\|=`, `^=`, `$=`, `*=` with `i` or `s` flags; descendant, child `>`, next-sibling `+` and subsequent-sibling `~` combinators; `:root`, `:first-child`, `:last-child`, `:only-child`, `:first-of-type`, `:last-of-type`, `:only-of-type`, `:empty`, `:hover`, `:active`, `:focus`, `:checked`, `:disabled`, `:open` (a `select` while its list shows, a `dialog` while shown); nesting with `&` |
| Functional selectors | `:not()`, `:is()`, `:where()` (zero specificity), relative `:has()` with descendant/child/sibling selectors, and `:nth-child()`, `:nth-last-child()`, `:nth-of-type()`, `:nth-last-of-type()` with An+B, `odd`/`even` and `of S`; `::before` and `::after` at the end of a selector |
| Box | `width`, `height`, `min-*`, `max-*`, `margin`, `padding`, `border`, `border-*`, `border-radius`, `aspect-ratio`, `box-shadow`; `box-sizing` is always `border-box` |
| Layout | `display: block \| flex \| grid \| none` (`inline` is used for generated pseudo-element content); `flex-direction`, `flex-wrap`, `flex`, `flex-grow`, `flex-shrink`, `flex-basis`, `justify-content`, `align-items`, `align-self`, `gap`; `grid-template-columns`, `grid-template-rows`, `grid-template-areas`, `grid-area`, `grid-row`, `grid-column`, `grid-auto-rows`, `grid-auto-columns`, `repeat()` (with a count, `auto-fill` or `auto-fit`), `minmax()`, `fr`; `position: static \| absolute \| sticky`, `inset`, `top`/`right`/`bottom`/`left`, `z-index`; `overflow` and `overflow-x`/`overflow-y`: `visible \| hidden \| scroll \| auto`; `contain`: `none`, `layout`, `paint`, `size`, `inline-size`, `style`, `content`, `strict` |
| Values | `px`, `%`, `em`, `rem`, `vw`, `vh`, `vmin`, `vmax`, `ch`, `ex`, `cqw`, `cqh`, `fr`; `var(--x, fallback)`; length `min()`, `max()`, `clamp()` and nested `calc()` with parentheses, `+`, `-`, `*`, `/`, precedence and mixed units; colours `#rgb`, `#rrggbb`, `#rrggbbaa`, `rgb()`, `rgba()`, named colours; `url()` and `attr()` in generated content |
| Paint | `background` and its longhands (colour, `url()`, position/size/repeat, layered `linear-gradient()`, `radial-gradient()` and their `repeating-` forms), `border-image` (nine-slice, `fill`, `stretch \| round \| repeat`), `box-shadow` (offset, blur, spread, colour, `inset`, lists), `outline` and its width/style/colour/offset longhands, `object-fit`, `object-position`, `image-rendering: auto \| pixelated`, `caret-color`, `accent-color`, `line-height`, `opacity`, `color`, `font`, `font-*`, `text-align`, `text-overflow: ellipsis`, `white-space: nowrap`, `text-shadow` (one shadow), `content` for `::before`/`::after` |
| At-rules | `@font-face`, `@keyframes`; `@media` on window `width`, `height`, `aspect-ratio` (legacy and range syntax, chained ranges and `and`), `orientation` and `prefers-reduced-motion`; `@supports` declaration conditions with `not`, `and` and `or` |
| Motion | `transition` (and `-property`, `-duration`, `-timing-function`, `-delay`), including `transition: all`; `animation` (and `-name`, `-duration`, `-timing-function`, `-delay`, `-iteration-count`, `-direction`, `-fill-mode`, `-play-state`), `@keyframes`; lengths (including `width` and other layout lengths), colours, `opacity`, `translate`, `scale`, `transform`, `transform-origin`, shadows and other properties the engine can interpolate; timing `linear`, `ease`, `ease-in`, `ease-out`, `ease-in-out`, `cubic-bezier()` and `steps()` |
| Transforms | `translate`, `scale` and `transform` with `translate()`, `translateX()`, `translateY()`, `scale()`, `scaleX()`, `scaleY()`, `rotate()`, `skew()`, `skewX()`, `skewY()` and `matrix()`; `transform-origin` |
| Theme only | `-ao-resize-edge: left \| right \| top \| bottom --variable` (section 9) |

**Units.** `px` are logical pixels: AsyncAO multiplies them by the display scale and the
player's UI scale, and rasterises text and nine-slice edges at the resulting size. `%` is of
the containing block's content box (a percentage height only when that height is definite).
`em` is of the element's font size, `rem` of the screen root's. `vw`/`vh`/`vmin`/`vmax` are of
the window. `ch` uses the `0` advance and `ex` the actual `x` glyph height. `cqw`/`cqh` are of
the screen root in a theme, the viewport in a chatbox skin and the effect root in an effect; no
`container-type` is needed. Constant math is checked at load; invalid arithmetic and number-only
top-level math functions are load errors.

**Functional selectors.** `:is()` and `:not()` take selector lists; `:where()` has zero
specificity. `:has()` takes relative selectors and is matched again when the tree or descendant
state changes. The nth selectors accept An+B micro-syntax and an optional `of S` list. Selector
nesting and each `:has()` walk are capped (section 15). `::before` and `::after` generate real
boxes from `content` strings and `attr()`; other pseudo-elements and functional forms are not
supported. A pseudo-element anywhere except at the end of a selector is a load notice.

**Gradients and shadows.** Backgrounds can have up to 16 layers and gradients from two to 32
colour stops. Gradient stops use static colours and optional `%` or `px` positions; `var()` in a
gradient, unsupported radial forms and gradient interpolation are notices. `box-shadow` accepts
up to 64 shadows; static `calc()` in a shadow is a notice. Outline widths accept lengths and
`thin`/`medium`/`thick`; styles are `none`, `solid`, `dashed`, `dotted` and `double`, with
`currentColor` and rounded paint supported.

**`:root`** is the document root above every screen in a theme, `chatbox` in a skin, and the
effect in `effect.css`.

**Cascade.** Specificity (ids, then classes, attributes and pseudo-classes, then tags), then
source order. `:where()` contributes no specificity; `:is()`, `:not()` and `:has()` use their
most specific argument, and nth `of S` adds its most specific argument. Sheets apply in `<link>`
order; a module's or template's scoped `<style>` comes after the sheet that loaded it; then the
subtheme's sheets, then `user.css`, then the settings sheet (section 9). Inherited: `color`,
`font-*`, `text-align`, `white-space` and every custom property. A `var()` cycle is a load error.

**Paragraphs.** An element whose children are only text and `span`s is one paragraph: its text
wraps to its width, each `span` with its own colour and weight. Generated inline content joins
that paragraph; a generated `display: block` gets its own box.

**Stacking.** `display: block` lays children out top to bottom, each as wide as the content
box. To draw children over each other, put them in one grid cell (`grid-area: 1 / 1`); items in
the same cell stack by `z-index`, then document order. This is sibling ordering, not a full CSS
stacking-context implementation.

**Grid track sizing** is a simplified form of CSS's: fixed tracks take their size; `auto` and
the minimum of `minmax()` take the largest min-content of the items that span only that track;
leftover space is shared among `fr` tracks by their factor, and an `fr` track never goes below
its min-content; rows are sized the same way once the column widths are known.

**Motion and layout.** Length transitions and keyframes change layout as their values change;
transform and shadow changes repaint without relayout. Transitions also cover outline colour,
width and offset, and `transition: all` covers every property the engine can interpolate.
`@keyframes` accepts opacity, colour/background/border/caret/accent colours, box dimensions,
margins, padding, border widths and radius, insets, line-height, font-size, translate, scale,
transform and transform-origin, box/text shadows, background size/position, object-position and
flex-grow/flex-shrink. An unsupported interpolation is a notice. `position: sticky` sticks
inside the nearest scroll container and is constrained by its parent. `contain` bounds intrinsic
sizing and layout invalidation at the named boundary; it does not yet provide paint clipping or
full CSS stacking-context containment.

### 7.2 Left out and load problems

JavaScript, key bindings, floats, tables, inline-block flow (apart from generated inline
content), `!important`, `filter` and `backdrop-filter`, `position: relative` and `fixed`,
unsupported functional pseudo-classes, number-only top-level math, invalid arithmetic, custom
media queries, `var()` in a media prelude, mixins and `@extend` are load errors. Unknown
properties, at-rules and bindings are also load errors. A theme with a load error is refused;
the problem names its file and line. Unsupported pseudo-elements are notices, as below.

A **load notice** does not refuse the theme. It is positioned with its file and line and goes to
the theme report; the affected rule or value is skipped, or capped where the format says so.
Notices cover:

- an unsupported pseudo-element, or a pseudo-element not at the end of a selector;
- an unsupported gradient, generated-content or static box-shadow value, too many background
  layers or box shadows, and more keyframe frames than the cap;
- interpolation that the engine does not implement for a property, gradient interpolation, and
  a transition containing `var()` whose interpolation cannot be validated;
- a bad rule or unused custom property in `user.css` (section 9), and the other report-only
  conditions listed in section 15.

Thus a supported property with an unsupported value is not silently ignored: it produces a
notice. An unknown property or an unsupported at-rule is an error instead.

### 7.3 Differences from a browser

- `display: block` has no margin collapsing and no inline flow. Ordinary inline-block flow is
  not implemented; `inline` is for generated pseudo-element content.
- `opacity` multiplies each draw's alpha; the element is not drawn to a layer of its own
  first, so overlapping children of a translucent element show through each other.
- Transforms are 2D affine transforms with a configurable `transform-origin`; hit-testing
  follows them. Text is rasterised at its computed font size, not re-rasterised for each
  transform. A negative `scale` mirrors image draws.
- `box-sizing` is always `border-box`.
- `contain` currently bounds layout and intrinsic-size invalidation; paint clipping and full
  stacking-context containment are not implemented. `z-index` orders siblings, not arbitrary
  CSS stacking contexts.
- Gradient and shadow values have the static-form limits in section 7.1; unsupported forms
  produce notices rather than partial paint.

## 8. Controls and Go-drawn elements

Every element is one of three kinds:

| Kind | Drawn by | The theme controls | Children |
|---|---|---|---|
| Markup (`div`, `span`, `img`, `button`, structure) | AsyncAO, entirely from CSS | everything | yes |
| Controls (`input`, `textarea`, `select`) | AsyncAO's control code, styled by CSS | box, colours, borders, radius, fonts, states, `caret-color`, `accent-color`, and part properties: `--selection-bg`, `--thumb-size`, `--track-bg`, `--check-image`, … | label text only |
| Go-drawn | AsyncAO's code for that feature | the box (position, size, visibility, z order), `opacity`, the standard properties it lists, and the custom properties it declares | none |

An element is Go-drawn only when a theme cannot express its inside with markup and CSS
without losing behaviour or speed AsyncAO needs. Everything else, even when AsyncAO supplies
all its data, is markup: emote buttons, evidence, timers, penalty bars, the music and area
lists, character select.

| Element | Why it is Go-drawn | Attributes | Reads | Events |
|---|---|---|---|---|
| `viewport` | the scene, sprites, the typewriter and the viewport's effects change every frame by rules that are not CSS | none | `object-fit` (`contain`, `cover`), `background` | none; clicks in the viewport stay AsyncAO's |
| `chat-log` | an unbounded, growing history with selection, copying, links and coloured runs | `source="ic\|ooc"` | `font`, `line-height`, `color`; `--log-name-color`, `--log-time-color`, `--log-selection-bg`, `--log-link-color` | `on-name-click` |
| `mascot` | free movement | none | none | none |

A Go-drawn element draws only inside its box, clipped. Custom properties it does not declare
are listed in the theme report.

**Penalty bars** are markup over bound values, so a theme can use one image per value, as AO2
does, or segments, or both:

```html
<div class="hp def" class.up="{court.defense.rose}" class.down="{court.defense.fell}">
  <img src="images/defensebar{court.defense.value}.png">
</div>
```

`court.defense.rose` and `court.defense.fell` are true for a moment after a change, so the
theme's CSS can animate the change.

## 9. `user.css` and the settings sheet

**Player layout.** A theme makes an edge draggable with `-ao-resize-edge`:

```css
.side { width: clamp(20%, var(--side-width, 32%), 60%); -ao-resize-edge: left --side-width; }
```

Dragging changes the variable. Moving and hiding modules happens in an edit mode: dropping a
module on another area swaps two `--*-area` variables; hiding writes `display: none`.

AsyncAO saves this per theme in the config folder at `themes/<theme>/user.css`, applied after
the theme's CSS and its subtheme's. It may hold only custom properties on `:root` and
`display: none` for module ids:

```css
/* written by AsyncAO for Night Court 1.4; safe to edit by hand */
:root {
  --side-width:    41.5%;
  --side-area:     controls;
  --controls-area: side;
}
#music { display: none; }
```

A custom property the theme does not read, or a rule of another kind, is skipped and listed in
the theme report; the rest applies. AsyncAO re-reads the file before writing it, so hand edits
survive. Reset layout deletes it.

**Settings sheet.** The player's appearance settings (panel fonts, the dyslexia font, part
tints, the chrome preset, chatbox opacity, tint and size, name colours) reach the theme as
custom properties in a sheet AsyncAO generates and applies last. Their names are listed in the
theme report; a theme reads them like any variable.

## 10. Chatbox skins

The chatbox is drawn by the viewport, never by window markup. Its look is a **chatbox skin**:
its own category, not part of a theme. A theme may ship a default skin in `chatbox/`. A
character's skin (`char.ini chat=`) replaces it whole while the Character chatboxes setting is
on; the two are never mixed. With no skin, nothing of the chatbox is drawn but its text.

### 10.1 Files

A skin is `chatbox.html`, `chatbox.css`, or both, in `chatboxes/<name>/`:

```html
<!-- chatboxes/butterfly/chatbox.html -->
<link rel="stylesheet" href="chatbox.css">
<chatbox>
  <div class="body"><message></message><arrow></arrow></div>
  <div class="plate"><char-icon></char-icon><showname></showname></div>
  <img class="ribbon" src="ribbon.webp">
</chatbox>
<shout name="objection" src="shouts/objection.webp" sound="shouts/objection.opus"></shout>
<shout name="holdit"    src="shouts/holdit.webp"></shout>
<shout name="takethat"  src="shouts/takethat.webp"></shout>
<speedlines side="pro"  src="lines/prosecution.webp"></speedlines>
<speedlines side="def"  src="lines/defense.webp"></speedlines>
```

```css
/* chatboxes/butterfly/chatbox.css; cqh is 1% of the viewport's height */
chatbox { position: absolute; inset: 66% 3% 3% 3%; transition: opacity 200ms; }
chatbox.idle { opacity: 0; }
.body   { position: absolute; inset: 22% 0 0 0;
          border-image: url("body.png") 12 fill; padding: 5cqh 3% 2cqh; }
.plate  { position: absolute; left: 2%; width: 30%; height: 32%; z-index: 2;
          border-image: url("plate.png") 8 fill;
          display: flex; align-items: center; justify-content: center; }
showname { font: 700 4.2cqh "Inter"; color: #1b1216; }
message  { font: 4.4cqh "Inter"; color: #ffffff; }
arrow    { position: absolute; right: 3%; bottom: 10%; width: 3cqh; height: 3cqh;
           background: url("next.png"); opacity: 0; }
chatbox.done arrow { animation: blink 900ms steps(2) infinite; }
chatbox.no-showname .plate { display: none; }
chatbox[side=pro] .plate { border-image-source: url("plate-red.png"); }
@font-face { font-family: "Inter"; src: url("fonts/inter.ttf"); }
@keyframes blink { to { opacity: 1; } }
```

- A skin with only `chatbox.css` gets `<chatbox><showname></showname><message></message><arrow></arrow></chatbox>`.
- A skin may be one `chatbox.html` with its own `<style>`.
- Elements allowed: `chatbox` (the root, exactly one), `div`, `img`, `showname`, `message`,
  `arrow`, `char-icon`, `evidence`, `shout` (`name`, `src`, `sound`), `speedlines` (`side`,
  `src`), `link rel=stylesheet`, `style`. No actions, bindings, templates or modules.
- `src=` and `url()` reach only the skin's own folder.
- What a skin leaves out is not drawn.

### 10.2 What the viewport fills and sets

| Element | Filled with |
|---|---|
| `showname` | the speaker's shown name |
| `message` | the message, as the typewriter reveals it |
| `arrow` | nothing; it is styled |
| `char-icon` | the speaker's character icon |
| `evidence` | the evidence being presented |

`<chatbox>` gets `side` (`def`, `pro`, `wit`, …) and, while paired, `pair`; and the classes
`typing`, `done`, `idle` and `no-showname`.

The message box is sized from the **whole** message, not the part shown so far, so it does not
grow while text appears. Past `max-height` the text scrolls, as in AO2.

### 10.3 Fonts

`@font-face` in a skin from the player's folders registers its font. In a skin from a server it
is not loaded (the theme report notes it), and `font-family` names fonts the player has.
AsyncAO never loads fonts from a server.

### 10.4 Lookup

`char.ini chat=<name>` names the skin. AsyncAO looks for `chatboxes/<name>/` first, then the
old AO2 skin in `misc/<name>/`; in the player's folders, then on the server. The new format
wins. An old AO2 skin is read by a legacy reader into the same document, and what it leaves out
takes AO2's stock values. A theme's default chatbox is always the new format.

### 10.5 Multi-piece chatboxes

Ordinary markup and CSS:
- one image, nine-sliced: `border-image: url("box.png") 48 fill / 8cqh round`;
- nine separate images: a 3×3 grid (`grid-template-columns: auto 1fr auto`,
  `grid-template-rows: auto 1fr auto`), corners as `img`, edges tiled with `repeat-x` or
  `repeat-y` backgrounds, a tiled centre;
- a plate that grows with the name: end caps and a tiled middle in a `display: flex` row; a body
  that grows upward with the message: anchored with `bottom`, limited by `max-height`.

## 11. Subthemes

A subtheme is a look-only variant shipped inside its theme: night mode, a case's colours and
art. It may replace CSS, images and fonts; it may never replace markup.

```html
<!-- layout.html <head> -->
<link rel="subtheme" href="subthemes/night/" title="Night">
<link rel="subtheme" href="subthemes/turnabout-1/" title="Case 1">
```

```
themes/night-court/subthemes/night/
  subtheme.css          applied after the theme's sheets, before user.css
  tokens.css            replaces the theme's tokens.css (same relative path)
  images/bg.webp        replaces images/bg.webp
```

- A file in the subtheme folder replaces the theme's file with the same relative path. A
  markup file there (`layout.html`, modules, templates, `chatbox.html`) is a load error.
- The subtheme's name is set as the `subtheme` attribute on every screen root:
  `screen[subtheme=night] .side { … }`.
- **Which one is active:** the player's subtheme setting when set; otherwise the last `ST`
  packet from the active tab's server, kept per tab; otherwise none. A name the theme does not
  declare means no subtheme; the picker says so for the player's pick, and the theme report
  lists an undeclared `ST` name.
- `user.css` stays per theme, shared by its subthemes.

## 12. Sounds

Each sound is looked up in this order; the first source that names a file wins. "Stock" is
AO2's stock sound in the server's `sounds/general/`.

| Sound | Order |
|---|---|
| Objection, Hold it, Take that, custom shouts | character folder → chatbox skin (`<shout … sound>`; an old skin: its `misc/` folder) → stock |
| Realization | `char.ini [Options] realization=` → the `realization` effect's own sound (section 13) |
| Witness Testimony, Cross-Examination, Not Guilty, Guilty | the background's `design.ini misc=` folder → theme → stock |
| Evidence presented | theme → stock |
| Penalty bar up, down | theme; none otherwise (AO2 has no stock sound) |
| Mod call, callword, case alert | AsyncAO setting → stock |
| Blips, emote sounds | the character (`char.ini`, the message) |

A theme names its sounds in `layout.html`'s `<head>`, files inside the theme folder:

```html
<link rel="sound" name="witness_testimony" href="sounds/testimony.opus">
<link rel="sound" name="evidence_present"  href="sounds/present.opus">
<link rel="sound" name="penalty_up"        href="sounds/hp-up.opus">
```

Names: `witness_testimony`, `cross_examination`, `not_guilty`, `guilty`, `evidence_present`,
`penalty_up`, `penalty_down`. Another name is a load error. A subtheme may replace the files.

## 13. Effects

Effects are their own content, like backgrounds and music: shared by every server, theme and
character. A theme holds no effects and no effect media.

### 13.1 Library

```
effects/
  court.json               a config: which effects a character offers, in order
  hearts/                  one effect
    effect.json            what it is
    effect.html            what it shows
    effect.css             where it sits and how it moves
    heart.webp  love.opus  icon.png
  rain/                    the same three files, even for one image
    effect.json  effect.html  effect.css  rain.webp  icon.png
characters/Mira/effects.json   a character's own config
```

An effect's name is its folder name. Names are lowercase for every lookup, in messages,
configs and old `effects.ini` files alike; `title` is what players see, in any casing.

### 13.2 The three files

Every effect has all three; a missing file is a load error, and `effect.css` may be empty.

```json
{ "title": "Hearts", "icon": "icon.png", "sound": "love.opus" }
```

| `effect.json` key | Meaning |
|---|---|
| `title` | required: the effect's name in the picker; an effect without one is left out and reported |
| `icon` | optional: its picture in the picker; a file in the folder |
| `sound` | optional: plays each time the effect plays: when it starts and at each repeat (each loop of an animated image with `loop`, each iteration of an infinite animation; with several, the longest); a file in the folder |
| `loop` | optional: `true` makes animated images repeat until the next message; otherwise they play as the file says |

An unknown key or a value of the wrong type is a load error with its file and key.

```html
<!-- effects/hearts/effect.html: parts only, no document, head or links -->
<img class="h" src="heart.webp" style="--x: 18%; --d: 0ms">
<img class="h" src="heart.webp" style="--x: 46%; --d: 180ms">
```

```css
/* effects/hearts/effect.css; :root is the effect, sized to the viewport */
:root { translate: var(--speaker-x) 0; scale: var(--speaker-flip) 1; }
.h { position: absolute; left: var(--x); bottom: 30%; width: 9cqh; height: 9cqh;
     animation: rise 1400ms ease-out var(--d) both; }
@keyframes rise { 0% { opacity: 0; } 20% { opacity: 1; }
                  100% { translate: 0 -45cqh; opacity: 0; } }
```

`effect.html` holds only `img` and `div`, with `class` and `style=` (custom properties only).
`effect.css` is the theme's CSS (section 7); any element may `scale`, since effects hold no
text. `src=` and `url()` reach only the effect's own folder.

### 13.3 Viewport variables

The viewport sets these on every effect; an effect uses them with ordinary properties:

| Variable | Meaning |
|---|---|
| `--behind`, `--character`, `--over`, `--chat` | `z-index` values of AO2's four layers: under the speaker, over the characters and under the desk, over the desk and under the chatbox, over the chatbox and under shouts; values between two stack between them |
| `--speaker-x` | the speaker's offset, for `translate` |
| `--speaker-flip` | `1`, or `-1` while the speaker is flipped, for `scale` |

An effect with no `z-index` sits at `--over`.

### 13.4 Playing and ending

- A message's effect loads with the message's other files, and the two start together. An
  effect that cannot be found or read is left out and reported; the message plays without it.
- A finite effect ends when its last finite animation and its animated images are done. An
  infinite animation, `"loop": true`, or an effect with no animation and no animated image
  stays until the next message.
- Several effects play at once: a new message starts its effect beside those still running.

### 13.5 Lookup

Each place in the player's folders, then on the server:
1. `effects/<name>/`.
2. Old content, in AO2's order: AO2's default theme, `themes/default/effects/` (its
   `effects.ini` and the image `<name>`), then the misc folder, `misc/<folder>/`. The folder is
   the message's folder field; when that is empty, the speaker's `char.ini effects=`; for a
   realization started by the realization field or `\f`, the speaker's `char.ini chat=`.
3. AsyncAO's stock effects.

### 13.6 Configs

```json
{ "title": "Court", "effects": ["hearts", "rain", "aura"] }
```

A config fills the sender's picker, in order; a receiver plays whatever the message names. The
picker uses the first of: the character's own `characters/<char>/effects.json`; the library
config named by `char.ini [Options] effects=` (`effects/<name>.json`); an old
`misc/<name>/effects.ini`, its entries in file order; AsyncAO's stock config. A listed effect
that cannot be found is left out and reported.

### 13.7 Realization

Realization is the effect named `realization`, found like any other, so an old skin's or misc
folder's realization image wins over the stock one. Its sound is `char.ini [Options]
realization=` when set, else the effect's own. The realization button picks the `realization`
effect and sets the message's realization field. On receive, the realization field plays it
only when the message names no effect, as in AO2. `\f` in a message, and a character's
`_FrameRealization` frame, play it at that point.

### 13.8 On the wire

The MS effects field is `name|folder|sound`, as in AO2. `name` is the effect's name; `folder`
the sender's `char.ini effects=`, if any, so AO2 players find their copy. `sound`:
- an old-format effect: the sound its `effects.ini` names, or `0` when the message also plays an
  emote sound; on receive, that field is played from `sounds/general/`, `0` meaning silent;
- a new-format effect: empty; it plays its own `sound`. AO2 players hear none.

### 13.9 Old `effects.ini`

AsyncAO reads AO2's `effects.ini` (version 2 and the older form) without ever writing to it.
Each entry becomes an effect, the file a config:

| Key | Becomes |
|---|---|
| `name` | the effect's name (lowercased) and its `title` (as written) |
| `sound` | the sound, an AO2 sound name |
| `layer` | `z-index`: `behind`, `character`, `over`; anything else is `chat` |
| `respect_offset` | `translate: var(--speaker-x) 0`, only when the value is exactly `true` |
| `respect_flip` | `scale: var(--speaker-flip) 1`, when the value starts with lowercase `true` |
| `stretch` | `object-fit: fill`, when it starts with `true` |
| `scaling` | `image-rendering` |
| `loop` | `loop`, when it starts with `true` |
| `cull` | when it starts with `true`, the effect ends with its image; otherwise the last frame stays until the next message |

AO2 reads these values this way (`courtroom.cpp:3217-3260`, `do_effect`): `TRUE` or `True` is false.
| `max_duration`, `sticky` | not read; the picker's "keep choice" is an AsyncAO setting |

The icon is `icons/<name>` in the same folder. An image no `effects.ini` names plays as an entry with no keys: on the
chat layer, unstretched, once, its last frame staying until the next message.

## 14. AO2 `misc/` folders

`misc/<name>/` is AO2's mini-theme for the viewport, shipped by servers and packs. It is not a
theme and never draws window UI. AsyncAO reads it with legacy readers, each filling the same
model the new formats fill:

| Named by | What AsyncAO reads | New format, which wins |
|---|---|---|
| `char.ini chat=` | chatbox skin (`chat`/`chatbox`/`chatblank` image, `courtroom_design.ini`, `courtroom_fonts.ini`, `chat_config.ini`), shout images and sounds | `chatboxes/<name>/` (section 10) |
| `char.ini effects=` | effects (`effects.ini`, images, icons) | `effects/` (section 13) |
| the background's `design.ini misc=` | Witness Testimony, Cross-Examination and verdict images and sounds | none |

What a misc folder leaves out takes AO2's stock values. A theme never fills it, and it never
fills a theme. Themes have no `misc/` folder.

## 15. Limits and errors

**Errors and notices.** A load error refuses the whole theme: AsyncAO lists every problem with
its file and line. At startup a refused theme is not replaced by another; AsyncAO shows its
problems and says to start with `-theme=default`. A reload while running that fails keeps the
last good version. A notice (a missing screen, a property `user.css` sets that the theme does
not read, a slow `repeat`) only goes to the theme report.

**Limits.** Going past a reader cap is a load error naming it, unless the row says notice.

| Limit | Value |
|---|---|
| files in a theme | 1024 |
| one HTML or CSS file | 1 MiB |
| element nesting in one file | 64 |
| elements in one screen, after templates are expanded | 20 000 |
| template nesting | 16 |
| CSS rules in one screen | 8192 |
| parts of one selector | 32 |
| functional-selector nesting | 32 |
| nodes walked by one `:has()` argument | 20 000 |
| background layers | 16 (notice) |
| colour stops in one gradient | 32 (notice) |
| box shadows on one element | 64 (notice) |
| frames in one `@keyframes` animation | 64 (notice; excess frames are dropped) |
| `if` condition length | 64 operations |
| `repeat` rows laid out when the body has no fixed size | 512 |
| `user.css` | 64 KiB |
| elements in a chatbox skin | 256 |
| parts in one `effect.html` | 64 |
| effects in one config | 256 |
| effects playing at once, per viewport | 8 |
| problems listed per load | 200 |

Images are downscaled so their longest side is at most 1920 pixels before AsyncAO keeps them.
The limits on images in a theme, in count and bytes, are measured on the default theme as it
grows and published here.
