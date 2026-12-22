# CSS coverage

What `ao_ui` understands today, and what is still missing on the way to full CSS. Anything it does not know
is a load error with file and line, or a warning in the log for a value it cannot read; nothing is ignored silently.

| Area | Works | Missing |
|---|---|---|
| Selectors | tag, class, `#id`, `*`, `[attr]`, `[attr=value]`, descendant, `>`, `+`, `~`, `:hover`, `:active`, `:focus`, `:checked`, `:disabled`, `:open`, also of other elements (`.card:hover .title`), `:root`, `:first-child`, `:last-child`, `::before`, `::after` | `~=` and the other attribute tests, `:not()`, `:is()`, `:where()`, `:has()`, `:nth-*()`, `:focus-visible`, nesting |
| At-rules | `@media (max-width)`, `@keyframes` | other media queries, `@supports`, `@font-face`, `@container`, `@layer` |
| Cascade | specificity, order, inheritance, variables with fallback | `!important`, `inherit`, `initial`, `unset` |
| Lengths | `px`, `%`, `em`, `rem`, `vw`, `vh`, `vmin`, `vmax`, `calc()`, `min()`, `max()`, `clamp()` | `ch`, `ex`, `cqw`, `cqh`; `min()`, `max()` and `clamp()` that mix pixels and percentages |
| Colours | hex, names, `rgb()`, `hsl()`, `currentcolor` | `oklch()`, `lab()`, `color-mix()`, `light-dark()` |
| Box | size and its limits, margin, padding, borders per side, radius per corner, `overflow` | `box-sizing: content-box`, `aspect-ratio`, border styles other than solid, elliptical corners, `outline` |
| Flex | direction, wrap, grow, shrink, basis, order, gaps, `justify-content`, `align-items`, `align-self` | `wrap-reverse`, `align-content`, baseline alignment |
| Grid | tracks in lengths, `fr`, `auto`, `minmax()`, `repeat()` with `auto-fill` and `auto-fit`, lines, spans, gaps | named areas and lines, `justify-items`, `grid-auto-*`, subgrid, sizing by items that span tracks |
| Position | absolute (in its parent), sticky (`top`), `z-index` | relative, fixed, sticky on other sides, `transform-style: preserve-3d` |
| Background | colour, any number of linear, radial and conic gradients, repeating ones, stops in any unit | images, position, size, repeat |
| Shadow | any number, blur, spread | `inset`, `text-shadow` |
| Text | family list, size, weight, italic, underline, strike-through, letter spacing, line height, alignment, `nowrap`, ellipsis | mixed styles in one paragraph, `text-transform`, `pre`, line clamp |
| Transform | `translate`, `rotate`, `scale`, `transform` with every 2D and 3D function, `transform-origin` | animating between transforms with different functions, `perspective` property |
| Transition | every property on its own timing, delay, `all`, shorthands, reversing halfway | `transition-behavior` |
| Animation | any keyframes, several at once, delay, repeat, direction, fill, pause, `cubic-bezier()`, `steps()` | timing per keyframe, `linear()` with points, scroll-driven animations |
| Effects | `opacity` for the element as a whole, `visibility`, `filter` and `backdrop-filter` with every function, `mix-blend-mode` with every mode, `clip-path` with `circle`, `ellipse`, `inset` and `polygon`, `mask-image` with gradients | `path()` and `url()` shapes, image masks and their size and position, `isolation`, clicks outside a clipped shape |
| Controls | `<input>` for text, passwords and checkboxes, `<select>` with `<option>`; `bind=`, `disabled=`, `on-submit=`, `--selection-bg`; the list of a `<select>` is the element `options` | `range` and `color`, `<textarea>`, `placeholder=`, `caret-color`, `accent-color`, lists longer than the window |
| Pictures | `object-fit` fill, contain, cover | `object-position` |

An element with an effect is drawn into a picture first and then through our shaders. They give the same picture on
Direct3D 11, Vulkan and OpenGL; for Metal they are compiled but not tested. What lies under an element, for
`backdrop-filter` and `mix-blend-mode`, is put together from the elements painted before it; elements that are turned
there show unturned in that picture.
