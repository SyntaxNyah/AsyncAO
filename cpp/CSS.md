# CSS coverage

What `ao_ui` understands today, and what is still missing on the way to full CSS. Anything it does not know
is a load error with file and line, or a warning in the log for a value it cannot read; nothing is ignored silently.

| Area | Works | Missing |
|---|---|---|
| Selectors | tag, class, `#id`, `*`, descendant, `>`, `+`, `~`, `:hover`, `:active`, `:focus`, `:root`, `:first-child`, `:last-child`, `::before`, `::after` | attributes, `:not()`, `:is()`, `:where()`, `:has()`, `:nth-*()`, `:disabled`, `:focus-visible`, the state of another element (`.card:hover .title`), nesting |
| At-rules | `@media (max-width)`, `@keyframes` | other media queries, `@supports`, `@font-face`, `@container`, `@layer` |
| Cascade | specificity, order, inheritance, variables with fallback | `!important`, `inherit`, `initial`, `unset` |
| Lengths | `px`, `%`, `em`, `rem`, `vw`, `vh`, `vmin`, `vmax`, `calc()`, `min()`, `max()`, `clamp()` | `ch`, `ex`, `cqw`, `cqh`; `min()`, `max()` and `clamp()` that mix pixels and percentages |
| Colours | hex, names, `rgb()`, `hsl()`, `currentcolor` | `oklch()`, `lab()`, `color-mix()`, `light-dark()` |
| Box | size and its limits, margin, padding, borders per side, radius per corner, `overflow` | `box-sizing: content-box`, `aspect-ratio`, border styles other than solid, elliptical corners, `outline` |
| Flex | direction, wrap, grow, shrink, basis, order, gaps, `justify-content`, `align-items`, `align-self` | `wrap-reverse`, `align-content`, baseline alignment |
| Grid | tracks in lengths, `fr`, `auto`, `minmax()`, `repeat()` with `auto-fill` and `auto-fit`, lines, spans, gaps | named areas and lines, `justify-items`, `grid-auto-*`, subgrid, sizing by items that span tracks |
| Position | absolute (in its parent), sticky (`top`), `z-index` | relative, fixed, sticky on other sides, `transform-style: preserve-3d` |
| Background | colour, any number of linear and radial gradients | images, position, size, repeat, conic and repeating gradients |
| Shadow | any number, blur, spread | `inset`, `text-shadow` |
| Text | family list, size, weight, italic, underline, strike-through, letter spacing, line height, alignment, `nowrap`, ellipsis | mixed styles in one paragraph, `text-transform`, `pre`, line clamp |
| Transform | `translate`, `rotate`, `scale`, `transform` with every 2D and 3D function, `transform-origin` | blending two transforms with different functions, `perspective` property |
| Transition | every property on its own timing, delay, `all`, shorthands, reversing halfway | `transition-behavior` |
| Animation | any keyframes, several at once, delay, repeat, direction, fill, pause, `cubic-bezier()`, `steps()` | timing per keyframe, `linear()` with points, scroll-driven animations |
| Effects | `opacity`, `visibility` | `filter`, `backdrop-filter`, `mix-blend-mode`, `clip-path`, `mask`; opacity on overlapping children as one layer |
| Pictures | `object-fit` fill, contain, cover | `object-position` |

`filter`, blending, masks and one-layer opacity need shaders of our own, and those need Qt Shader Tools to build.
