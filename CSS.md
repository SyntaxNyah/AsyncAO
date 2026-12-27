# CSS coverage

What `ao_ui` understands today, and what is still missing on the way to full CSS. Anything it does not know
is a load error with file and line, or a warning in the log for a value it cannot read; nothing is ignored silently.
Properties that only help a browser along, such as `will-change` and most with `-webkit-` or `-moz-`, are left out with a
warning.

| Area | Works | Missing |
|---|---|---|
| Selectors | tag, class, `#id`, `*`, `[attr]` and every attribute test (`=`, `~=`, `\|=`, `^=`, `$=`, `*=`, with the `i` and `s` flags), descendant, `>`, `+`, `~`, `:hover`, `:active`, `:focus`, `:focus-visible`, `:focus-within`, `:checked`, `:disabled`, `:open`, `:placeholder-shown`, also of other elements (`.card:hover .title`), `:has()`, `:root`, `:empty`, `:first-child`, `:last-child`, `:only-child`, the same `-of-type`, `:nth-child()`, `:nth-last-child()`, `:nth-of-type()`, `:nth-last-of-type()`, `:not()`, `:is()`, `:where()` with lists and nesting, `::before`, `::after`, `::placeholder`, `::thumb`, `::scrollbar` and the parts like it (below), `::selection` with `color` and `background-color` | `:nth-child(2n of selector)` |
| At-rules | `@media` with `screen`, `all`, `print`, lists, `not`, `and`, `or`; `width` and `height` with `min-`, `max-` and ranges such as `(width >= 700px)`; `orientation`, `prefers-color-scheme`, `prefers-reduced-motion`; `@supports` with declarations and `selector()`; `@container` for the width and the height, with and without a name (below); `@layer`, also without a name, inside others and as a list of names; `@keyframes`; `@font-face` at the top level | other media features such as `hover` or `aspect-ratio` (a load error) |
| Cascade | specificity, order, inheritance, variables with fallback, `!important`, `inherit`, `initial`, `unset`, `revert`, nested rules with and without `&`, `@media` inside a rule | `revert-layer`, `all` |
| Lengths | `px`, `%`, `em`, `rem`, `ch`, `ex`, `vw`, `vh`, `vmin`, `vmax`; `calc()`, `min()`, `max()`, `clamp()`, nested and mixing pixels with percentages, also where a plain number is wanted | `cqw`, `cqh`, `lh`, the newer viewport units |
| Colours | hex, names, `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()`, `color-mix()`, `light-dark()`, `currentcolor` | relative colours, `color()`, system colours |
| Box | size and its limits, margin, padding, borders per side, `border-style` `solid`, `dashed`, `dotted`, `double`, `none` and `hidden`, radius per corner, also different across and down, `outline` with `outline-offset`, `box-sizing`, `aspect-ratio`, `overflow`, `overflow-x`, `overflow-y`; the properties that follow the text direction, such as `margin-inline` and `inset-block-start`, for text from left to right | `groove`, `ridge`, `inset` and `outset` lines |
| Flex | direction, wrap, `wrap-reverse`, grow, shrink, basis, order, gaps, `justify-content`, `align-content`, `align-items` with `baseline`, `align-self`, `flex-flow`, `place-content`, `place-items`, `place-self` | baseline alignment in columns and grids, `last baseline` |
| Grid | tracks in lengths, `fr`, `auto`, `minmax()`, `repeat()` with `auto-fill` and `auto-fit`, lines by number, from the end and by name, `grid-template-areas`, `grid-area`, spans, `grid-template`, `grid` without `auto-flow`, `grid-auto-flow`, `grid-auto-rows`, `grid-auto-columns`, `justify-items`, `justify-self`, `justify-content`, `align-content`, gaps | subgrid, sizing by items that span tracks |
| Position | `static`, `relative`, `absolute`, `fixed`, `sticky` with `top`, `z-index` | sticky on other sides, `transform-style: preserve-3d` |
| Background | colour, any number of pictures, linear, radial and conic gradients, repeating ones, in any order; `background-size` (`cover`, `contain`, lengths, percentages, `auto`), `background-position` (keywords, lengths, percentages, the three- and four-value forms), `background-repeat` (`repeat`, `repeat-x`, `repeat-y`, `no-repeat`, `space`, `round`), `background-origin`, `background-clip`, also with `text`, each with its own value per layer, and the `background` shorthand for all of it; `position` and `size` animate | `background-clip: text` for some layers only, `background-attachment`, `background-blend-mode`, `image-set()`, pictures from `var()` or from values filled in later |
| Border picture | `border-image` with a picture of the theme: `slice` (numbers, percentages, `fill`), `width` (lengths, percentages, multiples of the border width, `auto`), `outset`, `repeat` (`stretch`, `repeat`, `round`, `space`), the longhands and the shorthand | gradients as the picture, animating any of it |
| Shadow | `box-shadow` with any number, `inset`, blur and spread; `text-shadow` with any number and blur | |
| Text | family list, size and weight, also as words, italic, `font`; `text-decoration` with its lines, colour, style, thickness and `text-underline-offset`; `-webkit-text-stroke`, `-webkit-text-fill-color`; letter and word spacing, `text-indent`, `text-wrap: balance`, line height, alignment, `white-space` `normal`, `nowrap`, `pre`, `pre-wrap` and `pre-line`, `text-transform`, `overflow-wrap`, `word-break`, ellipsis, `line-clamp`, `caret-color` (`auto` is the text colour; inherited); mixed styles in one paragraph (below), `vertical-align` | right-to-left text with elements in it, `text-align: justify` there, `tab-size`, `hyphens` |
| Theme fonts | `@font-face` with TrueType, OpenType and WOFF files of the theme: `font-family`, `src: url()` (the first that can be read), `font-weight` (one value), `font-style` | WOFF2, `local()`, weight ranges, `unicode-range` and the other descriptors |
| Transform | `translate`, `rotate`, `scale`, `transform` with every 2D and 3D function, `transform-origin`; animating between different functions through their matrices | animating 3D transforms with different functions, `perspective` property |
| Transition | every property on its own timing, delay, `all`, shorthands, reversing halfway | `transition-behavior` |
| Animation | any keyframes, several at once, delay, repeat, direction, fill, pause, `cubic-bezier()`, `steps()`, `linear()` with points, `animation-timing-function` in a keyframe | scroll-driven animations |
| Effects | `opacity` for the element as a whole, `visibility`, `filter` and `backdrop-filter` with every function, `mix-blend-mode` with every mode, `isolation`, `clip-path` with `circle`, `ellipse`, `inset` and `polygon`, `mask` with pictures and gradients, and `mask-size`, `mask-position`, `mask-repeat`, `mask-origin`, `mask-clip` as for a background | `path()` and `url()` shapes, `mask-mode`, `mask-composite`, clicks outside a clipped shape |
| Controls | `<input>` for text, passwords, checkboxes and ranges, `<textarea>`, `<select>` with `<option>`; `bind=`, `disabled=`, `on-submit=`, `placeholder=`, `colors=` (a list with `length` and `color`, for an `<input>`), `min=`, `max=`, `step=`, `--selection-bg`, `caret-color`; `::placeholder` and `::thumb` (below); the list of a `<select>` is the element `options`, scrolls, stays inside the window and opens on the side with more room | `<input type="color">`, `accent-color`, `<select multiple>`, `size=`, `cols=`, `rows=`, `step="any"`, `line-height` inside a `<textarea>`, `::-webkit-*` names, `list=` and tick marks on a range, `on-submit` of a `<textarea>` |
| Pictures | `object-fit`, `object-position`, `image-rendering: pixelated` and `crisp-edges` | |

An element with an effect is drawn into a picture first and then through our shaders. They give the same picture on
Direct3D 11, Vulkan and OpenGL; for Metal they are compiled but not tested. What lies under an element, for
`backdrop-filter` and `mix-blend-mode`, is put together from the elements painted before it; elements that are turned
there show unturned in that picture.

A picture named in `url()` is found next to the style sheet, or the page for a `style` attribute, that names it. It has to
lie inside the theme's folder and is read with the theme; a file that is missing or cannot be read is a load error with
the file and line of the name. Equal pictures share one texture on the graphics card, and tiles lie on whole pixels of
the screen.

Animated GIF, WebP and PNG pictures move in `<img>`, backgrounds and border pictures, and rest while none of them is
seen. All frames are read with the theme, and the frames of one picture may take as much memory as the largest still
picture.

Everything is drawn on whole pixels of the screen: the edges of boxes, borders, outlines, backgrounds, lines of text and
how far something is scrolled. Borders and outlines get no wider than written, but at least one pixel of the screen. The
layout itself keeps its fractions, so lines of text break in the same places at every scale. What a transform moves,
turns or scales is not rounded.

A `<module src="modules/search.html" name="search" value="search.text">` puts the elements of that file in its place.
Its other attributes are the values of the module: `{module.name}` there becomes `search` when the theme is read. A
value can be the name of something in the model, so `bind="{module.value}"` and `{{module.value}}` both work. A value the
module asks for and does not get is a load error, and so is one it has no use for. `if=` works on a module and on a
`<repeat>` too.

A `<link>` in a module counts for every screen, so the outermost class of a module needs a name that no screen uses for
something else.

The head of `layout.html` has the theme's `<title>`, its `<meta>` (`author`, `version`, `license`, `description` and
`format`) and its subthemes: `<link rel="subtheme" href="subthemes/night/" title="Night">`. Any other `rel` than that and
`stylesheet` is a load error, and so is a `format` higher than `themeFormat` in `src/ui/theme.cpp`. Files in the folder of
the subtheme in use replace those at the same place in the theme, except HTML, and its `subtheme.css` comes after all styles
of the theme. Every `<screen>` then has the attribute `subtheme`. The guide for those who make themes is
`src/app/themes/guide/README.md`.

A click on a `<label>` is a click on the control inside it.

Besides `on-click`, an element can have `on-double-click` and `on-right-click`. The first of two quick clicks is still a
click. Only a click or a key runs an action. With `preview="{e.id}"`, the program can show the entry that the mouse is on.

A page does not know what is typed: `Model::fields` and `Model::searches` show only in text fields, whose size does not
depend on it, and `found-by=` finds with a search. What goes to the program is an `Argument` (`src/ui/request.h`): a word
of the theme's file, the value of one entry, or what the player wrote. `<input readonly="yes">` only shows its text.

A class can come from the model, as in `class="folder {f.color}"`; `class.open="{f.open}"` adds one while the value is not
empty.

The name of a list can contain values of the entry around it, so `<repeat model="log.{l.id}" as="p">` inside a
`<repeat model="log" as="l">` gives every line parts of its own.

An element with `stays-at-end="yes"` that scrolls begins at its end and stays there when more is added, unless somebody has
scrolled away from it.

An element with `sound="sfx-guilty"` plays that sound of the server when it comes while the page is open, so an `if=` or a
new entry of a `<repeat>` can be heard. With `key="{a.number}"`, another key makes it a new element: its animations begin
again, and its sound plays again. `click-sound="sfx-selectblip"` plays with every click on an element that has an
`on-click`.

The mouse can pull an element with `drag="log"` away, and drop it on one that has the name in its `drop="log ooc"`. The
program decides what that does: in the courtroom, a panel gets a window of its own and comes back. A click on the element
stays a click.

An element with `resize="--side-width" edge="left"` lets the mouse pull at that edge (`left`, `right`, `top` or `bottom`) of
the element around it. Pulling sets the variable, in `vw` or `vh`, and a double click takes that back; the CSS says what
the variable does and how far it goes: `width: clamp(240px, var(--side-width, 360px), 60vw)`. The size
without any pulling is the second part of `var()`, not a variable on `:root`. Leave a smallest size, or the handle is gone
with its element. The program keeps the sizes in the player's `themes/<theme>/user.css`.
`on-click="sizes.reset"` takes back all of them.

The chatbox of the default theme cannot be pulled. Its style sets the height, in parts of the stage:
`:root { --chatbox-height: 40%; }`. Without that it is 30%, and the court record ends above it either way.

That `user.css` comes after every style sheet of the theme and can have any rules, but no pictures. The program only
touches the block that it marks as its own. With a mistake in it the theme is shown without it, and the log says where the
mistake is.

`<img asset="{a.value}">` shows a picture that the program finds, such as a character's icon, instead of one of the
theme. The attribute is one value and nothing else. It is only asked for once it is in view. Until it comes, and when there is none, the element is
`:placeholder-shown`, so `img:placeholder-shown + .initials` can show something in its place.

A page scrolls with its first element that has `overflow-y: auto`; any other one scrolls while the mouse is over it and
it has something to scroll. With Shift the wheel scrolls to the side. `scroll` is the same as `auto`, and a scrollbar only
shows while there is something to scroll. `hidden` cuts off at the straight edges of the element, whatever its
`border-radius`. `fixed` counts from the screen, or from an element with a transform or a filter, and is still cut off by
what scrolls around it. Only the first may hold very long lists, and `order` or `grid-area` can still place it after others.

Selectors: `:focus-visible` shows for focus from the keyboard and always for text fields, not after a click on a button.
Whitespace between tags is not kept, so `<div> </div>` is `:empty`, unlike in a browser. Positions among siblings
(`:nth-child()` and the like) count elements only and are worked out once per list, so long lists stay cheap. A selector
that takes more than 256 parts to check, as `:is()` inside `:is()` can make it, is a load error with file and line.

## Parts of controls

A part is a box that belongs to a control, which a rule styles with a pseudo-element like `::before`.
Like `::before` it is an element of its own with every property, transition and animation.

- `::placeholder` of `<input>` and `<textarea>`: shows the text of `placeholder=` and follows changes of it. It lies in the
  content area of the field and does not change the size of the field. It is shown by the rule
  `input:placeholder-shown::placeholder { display: block; }` and, as in browsers, is the text colour at half opacity;
  a theme can set `color`, `opacity`, `font-style` and everything else, or `display: none` to have none.
  `:placeholder-shown` is also a selector of the field itself, as in browsers.
- `::thumb` of `<input type="range">`: the element itself is the track, so `input[type=range]` sets its size, colour,
  border and radius, and the thumb is a box that the control keeps centred on the track and moves along it, from the left
  end of the track to the right end, whatever `left`, `top` and `margin` say. Give it `width`, `height`, `border-radius`,
  `background` and the rest. The base look is a 129 pixel track with a round 16 pixel thumb, as in Edge.
  `min`, `max` and `step` default to 0, 100 and 1; a value without a number is the middle, and values snap to the steps.
  The mouse (on the track or the thumb, also while dragging), the arrow keys (one step), Page Up and Page Down (a tenth of
  the range, at least one step), Home and End change the value.
- `::scrollbar` and `::scrollbar-thumb` of what scrolls: the track and the part that the mouse drags. `::scrollbar-x` and
  `::scrollbar-x-thumb` are the same for scrolling to the side. The thumb is as long as the part in view, and never
  shorter than its `min-height`, or `min-width` to the side. `display: none` takes them away.

A `<select>` list that is taller than the room on either side of its element is as tall as the larger room, scrolls
with the mouse and with the arrow keys, Page Up, Page Down, Home and End, and shows the picked option when it opens.
A `<textarea>` wraps its lines, takes Enter as a new line, scrolls inside when the text is longer than its box and
leaves with Tab; it is 20 letters wide and two lines tall until a theme says otherwise.

Cascade: `revert` goes back to what our own rules say, else it acts as `unset`. Animations are not held back by
`!important`, and `!important` in a keyframe is left out. On a transition or an animation, a keyword applies to the
whole list. Blocks may be nested 32 deep. Once an element takes a value with `inherit` that is not inherited anyway,
every change of a parent's style is passed down to the elements inside, which costs a little in large screens.

Media queries ask about the size of the screen element. Sizes are in `px`, or `em` and `rem` of 16px. Colour scheme and
reduced motion follow the system's settings while the page is open. When the player has another size for the whole
interface, one `px` is that much larger, and media and container queries count in these larger pixels. What an
untrue `@supports` holds is not read at all.

Sizes and colours: `min()` and the others that mix pixels and percentages can be added to plain sizes and multiplied,
but not added to each other, take at most 32 sizes, and do not move smoothly in animations. Colours are also written
with `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()`, `color-mix()` (shorter hue only) and `light-dark()`; what sRGB
cannot show is cut off at its edges, which can differ from a browser. `light-dark()` follows the system, whatever
`color-scheme` says. Relative colours (`from`) and `color()` are not supported.

Text: unlike in a browser, a word too long for its line is broken unless `overflow-wrap: normal` says otherwise. The
text of a message in the courtroom is drawn by the program, which leaves out the blur of `text-shadow`. Markup that holds nothing but spaces is dropped, also under `pre`.

Elements in a text: `display: inline` shares its lines with the text and elements beside it, as `span`, `a`, `label`, `b`,
`strong`, `i`, `em`, `u`, `s`, `small`, `sub`, `sup`, `code`, `mark` and a few more do from the start, and `::before` and
`::after` as well. `inline-block`, `inline-flex` and `inline-grid` stand in the line like a letter; pictures and fields
do so when a theme says it. Every other tag is a block. `<br>` starts a new line. The outer element says how lines break
and are aligned, and `line-clamp` and `text-overflow` count for the whole text. `vertical-align: top` and `bottom` go by
the letters around the element, not by the whole line. Unlike in a browser, `text-decoration` of an element goes on in
the elements inside, which can turn it off.

`:has()` takes everything a selector can have except another `:has()`, and starts with `>`, `+` or `~` when it should.
What is in a `lazy` element counts once that element was in view.

Containers: `container-type: inline-size` lets `@container (min-width: …)` ask for the width of an element, and `size`
also for its height; `container-name` gives it a name, and `container: name / inline-size` is both. The width of such an
element no longer follows what is inside. `em` in the question is 16 pixels, as in `@media`.

Boxes: `box-sizing` is `border-box` unless a theme says `content-box`. `cursor` takes the keywords, not pictures, and
is `pointer` on what can be clicked unless a theme says otherwise. `pointer-events: none` does not reach into a text
field. `user-select` can only be `none`, as nothing but text fields can be selected.
Dashes and dots follow the straight sides of a box; on large rounded corners they are not spaced along the curve. A
border without a style is solid, where a browser draws none.
