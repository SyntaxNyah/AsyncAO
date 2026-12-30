# Making a theme for AsyncAO

A theme is a folder with HTML and CSS files. HTML says what is on a screen and in which order, CSS says how it looks,
and AsyncAO does what the player asks for. There is no JavaScript, and nothing is loaded from the internet: every file
a theme uses lies in its folder.

This guide describes format 3 of the theme files.

1. [Getting started](#getting-started)
2. [Where is what](#where-is-what)
3. [Moving things around](#moving-things-around)
4. [Layouts that can be resized](#layouts-that-can-be-resized)
5. [The files of a theme](#the-files-of-a-theme)
6. [Building blocks](#building-blocks)
7. [How the HTML works](#how-the-html-works)
8. [Which CSS works](#which-css-works)
9. [Layout](#layout)
10. [Ready-made parts](#ready-made-parts)
11. [Subthemes](#subthemes)
12. [Examples](#examples)
13. [Recipes](#recipes)
14. [Screens, values and actions](#screens-values-and-actions)
15. [Coming from an AO2 theme](#coming-from-an-ao2-theme)
16. [Good habits](#good-habits)
17. [Speed](#speed)
18. [Compatibility](#compatibility)
19. [When something does not work](#when-something-does-not-work)

## Getting started

### What you need

- **AsyncAO**, and a theme to begin with: **Starter**, which looks like the default one until you change it.
- **A text editor.** Notepad will do. One that colors HTML and CSS, such as Notepad++ or Visual Studio Code, makes
  mistakes easier to see. Word processors do not work.
- For pictures, any program that saves PNG.

Save the files as UTF-8, which is what these editors do anyway. Read this guide in a Markdown viewer, which shows its
pictures; Visual Studio Code has one, with Ctrl+Shift+V.

You do not need to know HTML and CSS yet. [HTML and CSS in five minutes](#html-and-css-in-five-minutes) is enough for the
first changes, and [MDN](https://developer.mozilla.org/docs/Learn_web_development) explains both from the beginning.
What you learn there works here, except for what [Which CSS works](#which-css-works) leaves out.

### Your first theme

1. **Copy Starter.** In AsyncAO, open **Settings**, then **Theme**, and choose **Starter**. Click **Copy this theme**. The
   copy, *My Starter*, is chosen at once and its folder opens.
2. **Change a color.** Open `my/changes.css` in your editor. This file is for your own styles and has only remarks at
   first. Write at its end:

   ```css
   screen { --accent: #ff8fc7; --accent-light: #ffb3d9; }
   ```

   Save. AsyncAO shows the change right away; there is nothing to restart or reload. Keep both windows next to each other.

   *Is the file missing?* In v2.9.9-rc.1 only Starter had it. Make the folder `my` with an empty file `changes.css` in it,
   and write `<link rel="stylesheet" href="my/changes.css">` in `layout.html`, on a line of its own right before `</body>`.
3. **Make a mistake.** Take away the last `}` and save. AsyncAO names the file and the line, and goes on showing the last
   version that worked. Put it back, and the notice goes.
4. **Give it a name.** Open `layout.html`, and change the text in `<title>` and the `content` of `author`.
5. **Change one part.** Find it in [Where is what](#where-is-what), and write a rule for it in `my/changes.css`:

   ```css
   .stage .chatbox { background-color: #301020d0; }
   ```

6. **Go on with the [examples](#examples).** Each one can be copied into a new copy of Starter as it is. To put parts of the
   courtroom somewhere else, read [Moving things around](#moving-things-around) first.

Join a server while you work on the courtroom, or play a demo under **Logs**: it shows the same scene, and you can go back to
the same message as often as you like.

**If nothing can be read or clicked any more,** start AsyncAO with `--theme default`. It uses the built-in theme then, and
you can choose another one in the settings. `--theme` also takes `square`, `starter` or the path of a folder.

### Where the files are

Your themes are in the folder `themes` in AsyncAO's data folder; **Show my themes** in the settings opens it. On Windows, the
data folder is `config-qt` next to the program. `asyncao.log` in it says what is wrong with a theme that loads but does not
do what it should.

To use somebody else's theme, put its folder into `themes`. To share yours, send its folder without `user.css`, if there is one.

### HTML and CSS in five minutes

HTML is made of **elements**. Most have a start, some contents and an end, and they can be inside each other:

```html
<div class="hello">
  <span class="name">Phoenix</span> is here.
  <button id="wave" on-click="say">Wave</button>
</div>
```

- `div`, `span` and `button` say what kind of element it is. `div` is a box, `span` a part of a line.
- `class="hello"` is a name for the looks. Many elements can have the same, and one can have several: `class="pill on"`.
- `id="wave"` is a name that only one element has.
- `on-click="say"` is what happens. The names that AsyncAO knows are in [Screens, values and actions](#screens-values-and-actions).
- `<!-- … -->` is a remark. It does nothing.

CSS is made of **rules**. In front of the braces stands which elements are meant, and between them how they look:

```css
.hello { padding: 8px; background-color: #202028; }
.hello .name { color: #ff8fc7; }
.hello button:hover { background-color: #404050; }
```

- `.hello` means the class, `#wave` the id, `button` the kind of element.
- `.hello .name` means every `name` inside a `hello`.
- `:hover` means while the mouse is over it.
- `--accent` is a **variable**. `screen { --accent: #ff8fc7; }` sets it for everything, and `var(--accent)` uses it.
- When two rules disagree, the more exact one wins: an id before classes, two classes before one. When both are the same,
  the later one wins. `my/changes.css` comes last.
- `/* … */` is a remark.

These are needed all the time:

| To | Write |
|---|---|
| hide something | `display: none` |
| put things in a row, or below each other | `display: flex; gap: 8px`, or with `flex-direction: column` |
| let one of them take the room that is left | `flex: 1; min-width: 0` |
| put something at a place of the box around it | `position: relative` for that box, and `position: absolute; right: 8px; top: 8px` for the thing |
| keep the inside away from the edge, or the outside from others | `padding: 8px`, `margin: 8px` |
| round the corners | `border-radius: 8px` |

## Where is what

![The courtroom with numbers on its parts](guide/courtroom.png)

| | Part | In CSS |
|---|---|---|
| 1 | The buttons at the top | `.banner` |
| 2 | The scene | `.stage`, and `#viewport` for what AsyncAO draws |
| 3 | The name of who speaks | `.chatbox .name` |
| 4 | The message | `.chatbox .message` |
| 5 | The emotes | `.emotes`, `.emote` |
| 6 | The options of the next message | `.message-options` |
| 7 | The tabs, and the panel below them | `.panels .pill`, `.tabbed` |
| 8 | The panel in front, here the log | `.log`, `.log-line` |
| 9 | The shouts | `.shouts` |
| 10 | The showname | `#showname` |
| 11 | The position | `.position` |
| 12 | The line to write in | `#say` |

5 to 8 are inside `.side`, and 9 to 12 inside `.write`. Comments of a pair group show in `.commentary`, in a corner of the
scene.

| To change | Look in |
|---|---|
| Colors, corners, fonts and sizes of everything | `styles/tokens.css` |
| All buttons, fields, lists, switches (`.pills`) and sliders | `styles/controls.css` |
| Where the parts of the courtroom are | `screens/courtroom.css`, `screens/courtroom.html` |
| The scene and the chatbox | `styles/stage.css`, `modules/stage.html` |
| Health, clocks, *Witness testimony*, *Guilty* | `styles/court-state.css`, `modules/court-state.html` |
| The log and the out-of-character chat | `styles/log.css`, `styles/ooc.css`, `modules/log-lines.html`, `modules/ooc-lines.html` |
| Evidence | `styles/evidence.css`, `modules/evidence.html` |
| The buttons for hotkeys | `.hotkey-buttons` in `styles/hotkeys.css`, `modules/hotkey-buttons.html` |
| Another panel | The files with its name in `styles/` and `modules/`; **Sound** is `volume` |
| The popup for selected words, and the **+** menu | `styles/marks.css`, `modules/marks.html`, `modules/insert.html`, `modules/moments.html` |
| The line to write in | `.write` in `screens/courtroom.css`; its menus in `styles/shouts.css`, `position.css`, `sounds.css`, `writing.css` |
| A panel in a window of its own | `screens/panel.html` |
| The server list, the Wardrobe, the settings, the logs, demos | The files with that name in `screens/` |

To find anything else, search the folder for a word that you see on the screen: *Take that* is in `modules/shouts.html`. The
class next to it leads to its style. To see which element a rule means, give it `outline: 2px solid red` for a moment.

## Moving things around

**`layout.html` does not say where things are.** It is the list of what belongs to the theme, and changing the order of its
`<module>` lines moves nothing. Where a part of the courtroom is, is in two other files:

| To | Change |
|---|---|
| Put the panels, the scene or the line to write in somewhere else, or give them more room | The grid in `screens/courtroom.css`, from `my/changes.css` |
| Move something from one part to another, such as the emotes out of the side | `screens/courtroom.html` |
| Move something inside a module, such as the buttons of the shouts | The file in `modules/`, or `order` in `my/changes.css` |
| Move something that lies on the scene, such as the chatbox | `left`, `right`, `top` and `bottom` in `my/changes.css`; the usual ones are in `styles/stage.css` |
| Choose which panels there are, which one is in front and which are closed at first | The `panel` lines in [layout.html](#layouthtml) |
| Change the order of the tabs | The tabs in `screens/courtroom.html`, and the `panel` lines in `layout.html` |

The other screens work in the same way: `screens/settings.html` and `screens/settings.css`, and so on.

### How the courtroom is put together

The screen is a grid of two columns and three rows. Four boxes lie in it, and everything else is inside one of them:

```text
             column 1                  column 2
         +------------------------------------------------+
row 1    | .banner                                        |  30px
         +--------------------------+---------------------+
row 2    | .court                   | .side               |  all that is left
         |   .stage                 |   .judge            |
         |     the scene            |   .emotes-part      |
         |     .chatbox             |   .message-options  |
         |                          |   .tabbed           |
         +--------------------------+---------------------+
row 3    | .write                                         |  46px
         +------------------------------------------------+
           all that is left           var(--side)
```

In `screens/courtroom.html` you find the same boxes. Shortened, it is:

```html
<screen name="courtroom" class="courtroom-screen">
  <div class="banner"> the buttons at the top </div>
  <div class="court"> the scene, with evidence over it </div>
  <div class="side">
    the edge to pull, the controls of the judge
    <div class="emotes-part"> the emotes </div>
    <div class="message-options"> what to tick for the next message </div>
    <div id="tabbed" class="tabbed"> the tabs, and below them the panels </div>
  </div>
  <div id="write" class="write"> shouts, showname, position, the line to write in </div>
  menus and messages that lie over everything
</screen>
```

And in `screens/courtroom.css`, these lines give the boxes their places:

```css
grid-template-columns: minmax(0, 1fr) var(--side); grid-template-rows: 30px minmax(0, 1fr) 46px;

.banner { grid-column: 1 / 3; grid-row: 1; }
.court { grid-column: 1; grid-row: 2; }
.side { grid-column: 2; grid-row: 2; }
.write { grid-column: 1 / 3; grid-row: 3; }
```

`grid-template-columns` and `grid-template-rows` say how many columns and rows there are, and how large. `1fr` is the room
that is left. `grid-column: 1 / 3` goes from the first line of the grid to the third, so it covers both columns: two
columns have three lines.

### Three ways to move something

**1. To another place in the grid.** Give the box another `grid-column` or `grid-row`. No HTML changes, so try this first.
Write it into `my/changes.css`, inside `.courtroom-screen { … }`:

```css
.courtroom-screen {
  .write { grid-column: 1; }
  .side { grid-row: 2 / 4; }
}
```

The line to write in is only below the scene now, and the panels go down to the edge of the window.
[The panels on the left](#example-the-panels-on-the-left) does the same with the columns.

**2. Before or after its neighbors.** In a box with `display: flex`, `order` changes the order. Everything has `0` at first;
lower numbers come first, higher ones last:

```css
.courtroom-screen {
  .emotes-part { order: 1; }
  .message-options { order: 2; }
}
```

The panels are at the top of the side now, then the emotes, then what to tick. This works for `.side`, `.banner`,
`.write` and `.panels`, but only among the elements directly inside the same box.

**3. Into another box.** CSS cannot do this, so the lines move in `screens/courtroom.html`:

1. Find the element. Search the file for its class or `id`.
2. Take all of it: from its start tag to the end tag that belongs to it. The lines in between are further to the right, and
   the end tag is exactly below the start tag. A `<module …></module>` is a single line, with a whole part of the screen
   in it.
3. Cut it, and paste it between two other elements, not into the middle of a tag.
4. Save. When an end tag is missing or left over, AsyncAO names the line and goes on showing the last version that worked.
5. Its styles may have been meant for the old place. Give it a place in the grid, if it is directly in the `<screen>` now.

[The emotes below the scene](#example-the-emotes-below-the-scene) shows this from beginning to end, and
[a log that is always there](#example-a-log-that-is-always-there) does it with a panel.

Do not leave a copy in the old place: an `id` can only be there once.

### The size of the scene

The scene is always 4 by 3, so it cannot simply fill its box. `--stage` is its height, and it is worked out from what the
other boxes leave:

```css
--stage: min(100vh - 76px, (100vw - var(--side)) * 3 / 4);
```

`76px` are the first and the last row, 30 and 46 pixels. **When you add a row or a column, or change the size of one, take it
off here as well,** or the scene lies over its neighbors. With another row of 130 pixels:

```css
.courtroom-screen {
  --stage: min(100vh - 206px, (100vw - var(--side)) * 3 / 4);
  grid-template-rows: 30px minmax(0, 1fr) 130px 46px;
}
```

A new column belongs into the other half: `(100vw - var(--side) - 280px) * 3 / 4`.

Something that lies on the scene has places in percent, so that it stays there when the window becomes larger: `left: 4%`
rather than `left: 40px`.

### Sizes that the mouse can change

Players pull the edge of the side and that of the emotes with the mouse. To let them begin with another size, write it as the second
value of `var()`, which counts until somebody pulls:

```css
.courtroom-screen {
  --side: clamp(240px, var(--side-width, 480px), 60vw);
  .emotes-part { height: var(--emotes-height, 200px); }
}
```

What somebody has pulled wins over this, also for you. While you work on sizes, click **Reset UI** in the settings, under
**Theme**. [Layouts that can be resized](#layouts-that-can-be-resized) has the rest: edges of your own, and how to lock
everything in.

### When it does not go where it should

| What you see | Why |
|---|---|
| Nothing changes at all | The rule is less exact than the one of the theme. `.side { … }` loses to `.courtroom-screen .side { … }`, even in `my/changes.css`. Put it inside `.courtroom-screen { … }` |
| Nothing changes, and only the size is wrong | You have pulled it before. Click **Reset UI** |
| `order` does nothing | The element is not directly in the box with `display: flex`, or that box is a grid with places of its own |
| `grid-column` does nothing | The element is not directly in the `<screen>`. Those inside `.side` belong to the side, not to the grid |
| The scene lies over something | `--stage` does not know of your row or column. See [the size of the scene](#the-size-of-the-scene) |
| Two parts lie on each other | They have the same place in the grid. Each box needs its own `grid-row` and `grid-column` |
| A part is pressed together or cut off | It needs `min-height: 0` and `overflow: auto` in a column, or `min-width: 0` in a row |
| `left` and `top` do nothing | They need `position: absolute`, and `position: relative` for the box that they count from |
| It moved, but looks different | Its styles name the old box, as in `.side .emotes`. Search the `.css` files for its class |
| A tab moved, but another panel is in front | The first `panel` line in `layout.html` is the one in front |

To see where a box ends, give it `outline: 2px solid red` for a moment, and its neighbor another color.

## Layouts that can be resized

Some players want to pull everything to their own size, others want a layout that never moves. Decide which one yours is:

| Your theme | Write | What players get |
|---|---|---|
| **Fits itself** | `1fr`, `%`, `vw`, `vh` and `--stage`, no edges to pull | It fills every window, and only the window changes it |
| **Can be pulled** | The same, and `resize` with a variable and `clamp()` | They pull edges, and AsyncAO keeps the sizes. Default is like this |
| **Is locked in** | `px`, and no edges | Every part always has the same size. In a larger window, there is room around it |

You can begin with the second and end with the third: pull until it looks right, then [lock it
in](#tweak-first-then-lock-it-in).

### Do this, and it has this effect

| Do this | Effect | Without it |
|---|---|---|
| Give the scene's column and row `minmax(0, 1fr)` | The scene takes what the other parts leave | A gap stays, or parts go out of the window |
| Take every row and column off in `--stage` | The scene shrinks when a part grows | The scene lies over the part |
| Write sizes that can be pulled as `clamp(smallest, var(--name, start), largest)` | Nobody can pull a part away, or over everything | A part can get 0 pixels wide, and its edge is gone with it |
| Use one variable for the result, as `--side`, in the grid and in `--stage` | Both always agree | The part has its limit, but the scene does not know |
| Give text and lists `min-width: 0`, `min-height: 0` and `overflow: auto` | They scroll when the part is small | They push their neighbors away |
| Give rows of buttons `flex-wrap: wrap` | Buttons go to the next line | They are cut off |
| Give pictures `aspect-ratio` and only a `width` | They keep their shape | They are stretched |
| Place what lies on the scene in `%` | It stays where it belongs | It moves away when the scene grows |

### An edge to pull

It takes four things:

```html
<div class="log-row">
  <module src="modules/log.html"></module>
  <div id="size-log" class="grip" resize="--log-row-height" edge="top"></div>
</div>
```

```css
.courtroom-screen {
  --log-row: clamp(100px, var(--log-row-height, 160px), 40vh);
  grid-template-rows: 30px minmax(0, 1fr) var(--log-row) 46px;
  .log-row { position: relative; }
}
```

1. **The edge,** an element with `resize` and the name of a variable. You choose the name, but each edge needs its own.
2. **`edge`,** the side where it is: `left`, `right`, `top` or `bottom`. Take the one that faces the scene. For a part on
   the right, that is `left`; for one at the bottom, `top`.
3. **The box around it,** with `position: relative`. The edge must be directly inside the box whose size it changes.
4. **CSS that uses the variable.** The mouse only sets it. Without `var(--log-row-height, …)` somewhere, nothing happens.

- **The class `grip`** makes it thin, puts it on the edge, and shows it under the mouse.
- **Do not put it into a box that scrolls.** It would scroll away, or be cut off. Put it around that box, as
  `.emotes-part` is around `.emotes`.
- **Sizes are kept as a part of the window:** `--side-width: 32.81vw`. So a part that somebody has pulled grows with the
  window, even if it began in pixels. The limits in `clamp()` can stay in pixels.
- **A double click** on the edge takes the size back.
- **A part in the middle** of a box with `justify-content: center` grows to both sides, and its edge runs away from the
  mouse. Let it begin at one side.

[A log that can be pulled](#example-a-log-that-can-be-pulled) is complete.

### Panels to drag

Players drag a tab out of the courtroom, and it becomes a window. They drop it on the tabs, and it is back. Two attributes
do that:

```html
<div class="tabbed" drop="log ooc">
  <div class="pill" drag="log" if="!window.log" on-click="panel(log)">Log</div>
</div>
```

| Do this | Effect | Without it |
|---|---|---|
| `drag="log"` at the tab | It can be dragged out | It stays where it is |
| `log` in the list of `drop` | It can be dropped there again | Only closing its window brings it back |
| `if="!window.log"` at the tab | The tab goes while the panel is a window | The tab is still there, and shows nothing |
| `drop` at a large box, such as `.tabbed` | Easy to hit | Players miss it |
| `class.over="{dropping.log}"` there, with a color | Players see where they can drop | They have to guess |

Panels can go into a window and back, but not from one box of the courtroom into another. Where a box is, is up to the
theme. Try each panel in a small window: it can be as small as 240 by 160 pixels.

### Tweak first, then lock it in

1. **Pull everything** until it looks right, with the window as large as you usually have it.
2. **Close AsyncAO,** and open `user.css` in the folder of your theme. The sizes are there:

   ```css
   :root {
     --emotes-height: 25.00vh;
     --side-width: 32.81vw;
   }
   ```

3. **Copy the numbers into `my/changes.css`,** to where the variables are used:

   | You want | Write |
   |---|---|
   | Your size to begin with, and players can still pull | `--side: clamp(240px, var(--side-width, 32.81vw), 60vw);` |
   | Always this part of the window | `--side: 32.81vw;` |
   | Always the same pixels | `--side: 420px;` |

   For pixels, multiply with the size of the window and divide by 100: `32.81vw` in a window of 1280 is 32.81 × 1280 / 100
   = 420.
4. **Take the edges away,** if nobody should pull: `.grip { display: none; }`. This is for all of them. Without `var()`,
   sizes from before do not count any more, either.
5. **Take `drag="…"` out of the tabs** in `screens/courtroom.html`, if the panels should stay, too. `start` in
   `layout.html` says where each one is.
6. **Start AsyncAO again, and click Reset UI.** Now you see what others will see.
7. **Leave `user.css` out** when you share the theme.

[A layout that is locked in](#example-a-layout-that-is-locked-in) shows the result.

**Players can lock a layout themselves,** with **Lock the layout** in the settings. So a theme that can be pulled is also
good for those who want everything to stay. Only lock it in when your pictures need exact sizes.

### Before you share it

Try these, and pull every edge as far as it goes, in both directions:

- [ ] A small window, about 1000 by 600, and a maximized one
- [ ] A very wide window, and one that is higher than wide
- [ ] The size of the interface at 150 %, in the settings
- [ ] A long showname, a long message, and a server with many areas
- [ ] Every panel dragged out, made small, and dropped back
- [ ] As a judge and as a spectator: both have other parts in the side
- [ ] **Reset UI**, and then everything as somebody new sees it

### When it cannot be pulled

| What you see | Why |
|---|---|
| Nothing happens when you pull | The variable is not used anywhere, or its name is written in another way. Or **Lock the layout** is on |
| There is no edge under the mouse | The box around it has no `position: relative`, or `overflow` cuts the edge off |
| The part gets smaller instead of larger | `edge` names the wrong side |
| The edge stops, but the mouse goes on | That is the limit in `clamp()` |
| The part does not follow the mouse exactly | It is in the middle, or has `flex: 1`. Give it `flex: none` |
| It jumps to another size at the next start | A more exact rule gives the same variable a value. Only use the variable, as in `var(--side-width, 480px)` |
| The size of your theme does not come back after **Reset UI** | A rule gives the variable a value. Write it as the second value of `var()`, or start AsyncAO again |

## The files of a theme

Only `layout.html` has to be there. It names everything else, so the other files can be arranged in any way. The themes
that come with AsyncAO are arranged like this:

| File | What is in it |
|---|---|
| `layout.html` | Title, author, the style sheets for all screens, and the list of screens |
| `styles/tokens.css` | All colors, sizes and fonts as variables. **Most of a new look is made here** |
| `styles/controls.css` | Buttons, fields, lists, windows |
| `styles/icons.css` | The icon font |
| `styles/…` | The looks of the parts in `modules/` |
| `screens/` | For each screen a file with its elements and one with its styles |
| `modules/` | Parts that a screen puts together, or that several screens use |
| `images/`, `fonts/` | Pictures and fonts |
| `subthemes/` | Other looks of the same theme |
| `my/` | Your own files. `my/changes.css` comes after all other styles, so what you write there wins |
| `user.css` | Not a part of the theme. AsyncAO makes it when the player first pulls something to another size, and keeps the sizes there |

A path in HTML (`src=`, `href=`) starts at the theme's folder: `<img src="images/logo.png">` works the same in every
file. A path in CSS (`url()`) starts at the style sheet that has it, as on the web: `url("../images/logo.png")`. No path
can lead out of the folder.

### layout.html

AsyncAO reads this file first. It says what the theme is called, which panels the courtroom has, and which other files belong
to it. It does not say where things are on the screen; that is in [Moving things around](#moving-things-around).

This one is made up, to show what can be in it: its panel `talk`, its folder `snow` and its
`images/missing.png` are in no theme that comes with AsyncAO.

```html
<html>
<head>
<title>Night Court</title>
<meta name="format" content="3">
<meta name="version" content="1.0">
<meta name="author" content="You">
<meta name="license" content="CC-BY-4.0">
<meta name="description" content="Dark wood and brass.">
<meta name="missing-picture" content="images/missing.png">
<meta name="panel" content="log" title="Log">
<meta name="panel" content="talk" title="Talk and sound" size="420 600">
<meta name="panel" content="evidence" title="Evidence" start="closed" opens="over" shown-by="evidence.open">
<link rel="stylesheet" href="styles/tokens.css">
<link rel="subtheme" href="subthemes/snow/" title="Snow">
</head>
<body>
<module src="screens/servers.html"></module>
<module src="screens/courtroom.html"></module>
</body>
</html>
```

From top to bottom:

| Line | What it does | Change it to |
|---|---|---|
| `<title>`, `author`, `license`, `description` | Tell players about the theme | Give your copy a name |
| `panel` | Names a panel of the courtroom | Choose which panels there are, and how they start |
| `<link rel="stylesheet">` in the head | The styles that every screen uses | Add a style sheet of your own |
| `<link rel="subtheme">` | Another look of the theme | Add a [subtheme](#subthemes) |
| `<module>` in the body | One file for each screen. Their order does not matter, since only one screen shows at a time | Add a screen, or leave one out |
| `<link>` right before `</body>` | In the shipped themes, `my/changes.css` | Leave it at the end |

**The order of the style sheets does matter:** when two rules are equally exact, the one that is read later wins. The files
are read from top to bottom, and the styles that a screen or module names are read where its `<module>` is. That is why
`my/changes.css` comes last.

`title`, `author`, `version` and `description` show in the settings. `format` is the version of these rules; AsyncAO
refuses a theme with a higher number than it knows.

`missing-picture` names a picture in the theme's folder. It shows in place of a character whose picture is not there, so
that everyone sees that a file is missing. It can move, and a subtheme can have its own. No theme that comes with
AsyncAO has one: without this line, nothing shows there. To have it, add the line and put your picture in that place.

The `panel` lines and the `<module>` lines work together, but not in this file: see [Panels and modules](#panels-and-modules).

### Panels and modules

These two are easily mixed up:

| | A module | A panel |
|---|---|---|
| Is | A file with HTML | A name, such as `log` |
| Is made with | `<module src="modules/log.html"></module>`, in any HTML file | `<meta name="panel" content="log" title="Log">`, only in `layout.html` |
| Does | Puts the contents of the file in this place | Lets AsyncAO remember where something is: a tab, a window, over the scene or closed |
| Without it | You would write everything into one long file | It could not be a tab or a window. It would always be there, or never |

**AsyncAO does not connect them.** The panel `log` and the file `modules/log.html` have the same name only to make them easy to
find. What connects them is a line in `screens/courtroom.html`:

```html
<module src="modules/log.html" if="panel.log"></module>
```

It says: put the contents of this file here, while the tab `log` is in front. So the panel **Sound** can have its contents in
`modules/volume.html`, and one panel can have several modules, or none.

#### What the lines in layout.html do

Here are the lines from above once more:

```html
<meta name="panel" content="log" title="Log">
<meta name="panel" content="talk" title="Talk and sound" size="420 600">
<meta name="panel" content="evidence" title="Evidence" start="closed" opens="over" shown-by="evidence.open">
```

- **`log`** is a tab, since there is no `start`. It is the first tab, so it is in front at the beginning.
- **`talk`** is a tab, too. When the player pulls it out, its window is 420 pixels wide and 600 high, and *Talk and sound* is
  its title.
- **`evidence`** is closed at first. When the player clicks the evidence on the scene, which is the action `evidence.open`, it
  opens, and it opens over the scene rather than in a window.

```html
<module src="screens/servers.html"></module>
<module src="screens/courtroom.html"></module>
```

- These are the **screens**, not the contents of the panels. Each file has a `<screen name="…">` in it. The contents of the
  panels are modules inside `screens/courtroom.html` and `screens/panel.html`.

So a module leads to the next one, until everything is there:

```text
layout.html
  screens/courtroom.html          the screen
    modules/log.html              the contents of the panel "log"
      modules/search.html         the search field in it
      modules/log-lines.html      the lines
    modules/music.html            the contents of the panel "music"
      modules/search.html         the same file again, for another list
  screens/panel.html              the screen for windows
    modules/log.html              the same contents, for when the log is in a window
```

#### Everything that belongs to a panel

Take the music. These are all the lines that have to do with its panel:

| | Where | Line | For |
|---|---|---|---|
| 1 | `layout.html` | `<meta name="panel" content="music" title="Music">` | The panel is known |
| 2 | `screens/courtroom.html`, in `.panels` | `<div id="panel-music" class="pill" class.on="{panel.music}" if="!window.music" on-click="panel(music)" drag="music">Music</div>` | Its tab |
| 3 | `screens/courtroom.html`, below the tabs | `<module src="modules/music.html" if="panel.music"></module>` | Its contents as a tab |
| 4 | `screens/panel.html` | `<module src="modules/music.html" if="panel.music"></module>` | Its contents in a window |
| 5 | `screens/courtroom.html`, at `.tabbed` | `drop="log ooc … music …"` | Its window can be dropped on the tabs again |

The name is the same in all of them. When one is missing, only that is missing: without 2 there is no tab to click, without 3 the
space below the tabs stays empty, without 4 its window is empty, and without 5 it cannot be dropped on the tabs.

The tab in line 2 is made of these parts:

- `class.on="{panel.music}"` marks it while it is in front.
- `if="!window.music"` takes the tab away while the panel is in a window.
- `on-click="panel(music)"` brings it to the front.
- `drag="music"` lets the mouse pull it out into a window.

#### Where a panel is

A panel is in one place at a time. AsyncAO keeps the place, and tells it to your HTML with these values:

| Place | Is on | How it gets there |
|---|---|---|
| A tab, in front | `panel.music` | `on-click="panel(music)"`, or dropping its window on the tabs |
| A tab, behind another one | None of them | Another tab was chosen |
| In a window | `window.music`; inside that window also `panel.music` | `on-click="window(music)"`, or pulling out something with `drag="music"` |
| Over the scene | `over.music` | `on-click="over(music)"` |
| Closed | `closed.music` | Closing it, for a panel that does not start as a tab |

`window(music)` and `over(music)` are switches: a second click closes the panel. It then goes back to the tabs when it started
as one, and is closed otherwise. So one button is enough, and `class.on="{window.music}"` shows whether it is open.

**Your HTML has to do something with the value.** `over(music)` only turns on `over.music`. Without an element that has
`if="over.music"` in the scene, the panel is nowhere to be seen. The default theme has such an element only for the evidence.

#### Which start to choose

| You want | Line in `layout.html` | And also |
|---|---|---|
| A tab | `<meta name="panel" content="music" title="Music">` | Lines 2 to 5 |
| A window that a button opens | `start="closed"` | A button with `window(music)`, and line 4 |
| A window that is there from the beginning | `start="window"` | The same |
| Something over the scene that a button opens | `start="closed" opens="over"` | A button with `over(music)`, and an element with `if="over.music"` in `.stage` |
| One that opens by itself when the player does something | `start="closed" shown-by="…"`, with the names of actions | What its place needs. `opens` says which place that is |
| Something that is always there | No line at all | Only its `<module>`, without `if` |

The examples: [the smallest panel](#example-the-smallest-panel) is a window with a button,
[the music over the scene](#example-the-music-over-the-scene) lies over the scene,
[a panel of your own](#example-a-panel-of-your-own) is a tab with several modules, and
[a log that is always there](#example-a-log-that-is-always-there) stops being a panel.

#### What to know about modules

- **A module leaves nothing of itself behind.** Its place is taken by what is in the file, as if you had written it there. So a
  `class` or an `id` on a `<module>` does nothing, and AsyncAO does not warn you. Put a box around it, and give that one the
  class:

  ```html
  <div class="log-column"><module src="modules/log.html"></module></div>
  ```

- **`if=` works on it,** and takes away everything that is in it.
- **The same file can be used many times.** With [values of its own](#modules-with-values-of-their-own) it can be different
  each time; [one module, three sliders](#example-one-module-three-sliders) shows how.
- **A change in the file shows everywhere** where it is used: a change in `modules/log.html` counts for the tab and the
  window.
- **It can have modules in it,** but not itself.
- **It brings its styles.** `<link rel="stylesheet" href="…">` at the beginning of the file is enough. It is read once, even
  when the module does not show, and counts everywhere.
- **It knows the values of the place where it is.** Inside a `<repeat … as="p">`, it can use `{p.name}`.
- **Its `src` starts at the folder of the theme,** not at the file that has the line: `modules/search.html`, also inside
  `modules/log.html`.
- **Panels do not need one.** Short contents can be written right there, in a `<div if="panel.rules">`.

#### Changing the panels

| To | In `layout.html` | In `screens/courtroom.html` |
|---|---|---|
| Have another panel in front at first | Move its `panel` line to the top | Nothing |
| Change the order of the tabs | Move the `panel` line, so that both have the same order | Move the tab, the line with `id="panel-…"` |
| Close a panel at first | Add `start="closed"` | The `if=` of its tab needs `&& !closed.music`, as that of Pairing has it. It also needs a button that opens it, such as `on-click="window(music)"` |
| Give a tab another name | Change `title`, for its window | Change the text of the tab |
| Remove a panel | Remove its `panel` line | Remove its tab, its `<module>` and its name in `drop=` |
| Join two panels | Remove one of the lines | Put both modules under the same `if`, and remove the tab of the other. The same in `screens/panel.html` |
| Add a panel | A new line | [All that belongs to it](#everything-that-belongs-to-a-panel) |

[Example: other tabs](#example-other-tabs) does the first two and removes a panel. One that you have already moved with the
mouse stays where it is until you join the server again.

#### When a panel does not show

| What you see | Why |
|---|---|
| The tab can be clicked, but nothing is below it | There is no `<module … if="panel.…">` below the tabs, or its name is written differently there |
| The window is empty | The module is missing in `screens/panel.html` |
| A button does nothing | Its panel opens in a place that your HTML does not have, such as `over(music)` without `if="over.music"` |
| A panel is there twice | One of its modules has no `if`, or the wrong one |
| Its tab is gone, and there is no way back | It is closed. Without a button for it, it stays so |
| *there are two panels with the name …* | Two `panel` lines have the same `content` |
| The `class` of a `<module>` has no effect | A module leaves no element behind. Put a box around it, and give that one the class |
| *this module has no use for …=* | The `<module>` has an attribute that its file does not ask for, or a `style`. Take it away |
| *the page gives this module no …=* | The file asks for `{module.…}`. Give the `<module>` this attribute |
| *there is no file …* | `src` starts at the folder of the theme. Capital letters count on Linux |

#### The attributes of a panel

| Attribute | |
|---|---|
| `content` | Its name, for `panel(talk)`, `window.talk` and so on |
| `title` | The title of its window, and its name among the hotkeys |
| `start` | Where it is at the beginning: `tab`, `window`, `over` (the scene) or `closed`. Without it, a tab |
| `opens` | Where it goes when it is shown while it is closed: `window` or `over`. Without it, a window |
| `size` | The width and height of its window at first |
| `shown-by` | The actions that also show it, such as `evidence.open` when the player clicks the evidence on the stage |

### A theme is whole

Nothing comes from another theme. A screen, a button or a style that yours leaves out is not there. That makes small
themes possible, and it means that a theme needs a `settings` screen if players are to change anything while using it.
When a player opens a screen that the theme does not have, AsyncAO says so and offers the default theme.

So begin with a copy, and take away what you do not want.

## Building blocks

What a screen is made of, one part after the other. [Panels and modules](#panels-and-modules) are explained further up.

### Screens

A screen fills the window. AsyncAO opens it by its name, and shows one at a time. Each has a file of its own, which begins
and ends like this:

```html
<link rel="stylesheet" href="screens/settings.css">
<screen name="settings" class="settings-screen">
  what is on it
  <module src="modules/server-notices.html"></module>
</screen>
```

- **The names are fixed.** `<screen name="lobby">` does no harm, but nothing opens it. A page of your own is a
  [panel](#example-a-dialog-of-your-own) instead.
- **`class` is for your CSS.** Write the rules inside `.settings-screen { … }`, or they count for the other screens, too.
- **The file has to be named in `layout.html`** with a `<module>`.
- **`open(settings)` goes there,** from any screen, and `back` returns.

| Screen | Without it |
|---|---|
| `servers` | Nobody can join a server |
| `courtroom` | Nobody can play |
| `settings` | Players cannot choose another theme, nor anything else |
| `wardrobe` | Players cannot choose a character |
| `panel` | Panels cannot be pulled out into windows |
| `demo`, `logs`, `about` | Only this page is missing |
| `recording` | Demos cannot be made into videos |
| `update` | Players do not hear of new versions by themselves |

**What several screens have in common belongs into a module.** The scene is the best example: `modules/stage.html` is in
`courtroom`, `demo` and `recording`. Change the chatbox there, and it is the same in all three. The other way round: what
you put into `screens/courtroom.html` does not show in demos and videos.

Each screen says for itself how large the scene is, with `--stage`. See [the size of the scene](#the-size-of-the-scene).

### Lists

`<repeat>` writes its contents once for every entry of a list. AsyncAO has the lists; the tables under [Screens, values
and actions](#screens-values-and-actions) say what each entry has.

```html
<repeat model="players" as="p">
  <div class="player" on-click="players.choose({p.id})">{p.name}</div>
</repeat>
```

`model` is the name of the list. `p` is your own name for an entry, and `{p.name}` is its name. With three players, there
are three `<div>`. Like a module, `<repeat>` leaves no element behind: put a box around it for a grid or a row.

**When the list is empty,** nothing is there, not even a hint. Most lists have a value for that:

```html
<div class="hint" if="areas.none">This server has no areas.</div>
<div class="hint" if="areas.unfound">No area has that name.</div>
<repeat model="areas" as="a"> … </repeat>
```

**When the entries are not all alike,** `if` tells them apart. The songs and the headings of their folders are one list:

```html
<repeat model="music" as="s">
  <div class="music-heading" if="s.heading" on-click="music.folder({s.id})">{s.name}</div>
  <div class="music-entry" if="!s.heading" on-click="music.play({s.id})">{s.name}</div>
</repeat>
```

**A list inside a list** has the entry around it in its name. A message in the log is made of parts with different colors:

```html
<repeat model="log" as="l">
  <div>
    {l.name}: <repeat model="log.{l.id}" as="part"><span style="color: {part.color}">{part.text}</span></repeat>
  </div>
</repeat>
```

Each needs its own name after `as`. Inside, both can be used. [A log with names above](#example-a-log-with-names-above)
does this.

**How an entry looks** depends on its values, with [classes that come and go](#classes-that-come-and-go), or with a value
in the name of a class: `class="area status-{a.status.class}"` becomes `area status-casing`, for `.status-casing` in your
CSS.

**Long lists** need two things to stay fast:

```html
<div lazy="yes" class="player">…</div>
```

```css
.player { height: 46px; }
```

`lazy="yes"` leaves an entry empty while it is far from the view. Without a fixed `height`, an empty entry is flat, so the
scrollbar jumps when the entries fill. Leave `lazy` out for short lists.

**An `id` in a list** has to be different for each entry: `id="player-{p.id}"`.

### Elements that AsyncAO fills

Most of what you see is made of values. The scene, the text of a message and some others are not: AsyncAO draws them, into
the element with the right `id`. The element itself stays empty.

```html
<div id="viewport" class="viewport"></div>
```

| `id` | Screen | What comes into it |
|---|---|---|
| `viewport` | `courtroom`, `demo`, `recording` | Background, characters, desk and shouts |
| `message` | the same | The message, letter by letter |
| `effect`, `sticker` | the same | What belongs over the chatbox |
| `comment-picture`, `comment-message` | the same | A comment of a pair group |
| `testimony-picture`, `announcement-picture` | the same | *Testimony*, *Witness testimony* and the like, from the server |
| `clock-0` to `clock-4` | the same | The clocks |
| `emote-preview` | `courtroom`, `panel` | The emote under the mouse |
| `pairing-preview`, `pairing-place` | the same | Where the player stands in the pair |
| `style-preview`, `style-path` | the same | The player's own style |
| `demo-video-picture` | `demo` | The video while it is made |

The rules are few, but nothing warns you when one is broken:

- **Keep the `id`.** The `class` is yours to change.
- **Use it only once on a screen.** The scene cannot be in two places; only one of them gets it.
- **Give it a size.** It is empty, so without `width` and `height`, or `flex: 1` in a box that has them, it is 0 pixels
  high, and nothing shows. What AsyncAO draws is as large as the element.
- **Give text its looks from outside.** `font-size`, `color` and `font-family` of `message` and the clocks come from your
  CSS.
- **Keep its `if`.** `clock-0` has `if="clock.0"`, so that there is no empty box while the server shows no clock.

Other fields only get the keyboard by their `id`, such as `say`. See [Compatibility](#compatibility).

[The chosen emote, always in view](#example-the-chosen-emote-always-in-view) moves one of them.

### Menus

The menus of the shouts, the effects, the position and the color are all made in the same way, of three parts in one box:

```html
<div class="text-color">
  <div class="pill" on-click="color.list">Color</div>
  <div class="cover-all" if="color.open" on-click="color.list"></div>
  <div class="menu" if="color.open"> the entries </div>
</div>
```

```css
.text-color { position: relative; }
.text-color .cover-all { position: fixed; left: 0; top: 0; right: 0; bottom: 0; z-index: 10; }
.text-color .menu { position: absolute; left: 0; bottom: 40px; z-index: 11; width: 210px; }
```

1. **The button.** Its action `color.list` opens the menu, and closes it the next time. AsyncAO turns the value
   `color.open` on and off.
2. **The cover.** It lies over the whole window, and nobody sees it. A click next to the menu hits it, and closes the
   menu. Without it, only the button closes the menu.
3. **The menu.** `bottom: 40px` puts it above the button, counted from the box with `position: relative`.

So move all three together, with the box around them. **At the top of the window there is no room above the button:**
write `bottom: auto; top: 40px`, and the menu opens downwards. At the right edge, `left: auto; right: 0` keeps it inside.
[The line to write in at the top](#example-the-line-to-write-in-at-the-top) does this for all of them.

| Menu | Is open while | Opened and closed by | File |
|---|---|---|---|
| Shouts | `shouts.open` | `shouts.list` | `modules/shouts.html` |
| Effects | `effects.open` | `effects.list` | `modules/effects.html` |
| Sounds | `sounds.open` | `sounds.list` | `modules/sounds.html` |
| Position | `position.open` | `position.list` | `modules/position.html` |
| Color of the text | `color.open` | `color.list` | `modules/text-color.html` |
| The **+** | `marks.more.open` | `marks.more.list` | `modules/insert.html` |

The last one, and the popup for selected words, find their place by themselves: they have `next-to` instead of `left` and
`bottom`. See [More attributes](#more-attributes).

**A menu of your own** needs something that remembers whether it is open. A panel does: with `start="closed"
opens="over"`, `over(more)` opens and closes it, and `over.more` says so. [A menu of your
own](#example-a-menu-of-your-own) shows it.

**A list to choose from** can also be a `<select>`, which opens by itself. It works for values with *(bind)* in the
tables.

### Dialogs and messages

Some parts are only there when something happens. They stand at the end of a screen, each in a module, and lie over
everything else:

| Module | Shows | When |
|---|---|---|
| `connection.html` | *Trying to connect again…* | `server.away` |
| `notice.html` | What the server has to tell the player | `notice` |
| `pair-invitation.html` | Somebody wants to pair | `invitation` |
| `login.html` | The window to log in | `login.open` |
| `server-notices.html` | *Leave?*, and why a player could not join | `server.leaving`, `server.players.problem` |

**Do not leave them out without a reason.** Nobody notices at first, since they show so rarely. Then a server refuses
something, and the player never learns why. Without `login.html`, the button to log in does nothing.

They need no place in the grid, because they have `position: absolute`. Where they are is in `styles/notice.css`,
`styles/connection.css` and `styles/server-notices.css`.

**The ready-made window** is in `styles/controls.css`. It has a head, a body and a foot, and `cover` makes everything
behind it darker, and cannot be clicked through:

```html
<div class="cover" if="over.rules">
  <div class="window">
    <div class="window-head"><div class="window-title">Rules</div></div>
    <div class="window-body"> the contents </div>
    <div class="window-foot"><div class="space"></div><button on-click="over(rules)">Close</button></div>
  </div>
</div>
```

Always give it a button that closes it. The body does not scroll by itself: write `overflow: auto` for it when the
contents can be long. [A dialog of your own](#example-a-dialog-of-your-own) is complete.

### What lies over what

Usually, what comes later in the HTML lies over what comes before. An element with `position: relative` or `absolute`, and
one that is moved or see-through, lies over its plain neighbors. `z-index` changes the order: the higher number is on top.

**`z-index` only counts among neighbors,** which are the elements directly in the same box. This is stricter than in a
browser. A menu
with `z-index: 1000` inside `.banner` is still below `.court`, when `.banner` itself is below `.court`. Then `.banner` needs the
`z-index`:

```css
.courtroom-screen .banner { position: relative; z-index: 6; }
```

These numbers are taken in the default courtroom, among the elements directly in the `<screen>`:

| `z-index` | What |
|---|---|
| none | `.banner`, `.court`, `.side`, `.write` |
| 5 | The buttons of hotkeys |
| 10 | The cover of the **+** menu |
| 19, 20 | The lost connection, and messages of the server |
| 40 | Questions: log in, invitations, *Leave?* |

So a part of the courtroom can have 1 to 4, or 6 to 9 to be over the hotkeys, and a dialog of yours 30.

**`overflow: hidden` and `auto` cut off everything that sticks out,** also menus, whatever their `z-index` is. When a menu
is cut off, move it out of that box, or take the `overflow` away.

### Small windows

`@media` has rules that only count while the window is small. Put them at the end, so that they win over the usual ones:

```css
@media (max-width: 800px) {
  .courtroom-screen .message-options { display: none; }
}
```

- `max-width: 800px` means up to 800 pixels wide, and `min-width: 1600px` from 1600 on. `max-height` works in the same
  way.
- `(orientation: portrait)` is on while the window is higher than wide.
- In the window of a panel, the size of that window counts.
- With the interface at 125 %, a window of 1000 pixels counts as 800.
- `@container` asks for the size of a box instead. The evidence does that, since its panel can be small in a large window:
  the box has `container-type: inline-size`, and the rules are in `@container (min-width: 480px) { … }`.

The default courtroom has no such rules: the side only becomes narrower. [The courtroom in a narrow
window](#example-the-courtroom-in-a-narrow-window) puts the panels below the scene instead.

### When a building block does not work

| What you see | Why |
|---|---|
| A menu does not show at all | It is below its neighbor, or a box with `overflow` cuts it off. See [What lies over what](#what-lies-over-what) |
| A menu goes out of the window | It opens upwards at the top, or to the right at the right edge. See [Menus](#menus) |
| A menu cannot be closed by clicking elsewhere | Its cover is missing, or below something |
| Nothing can be clicked | A cover lies over everything, and its `if` is missing or wrong |
| The scene or the message is empty | The `id` is gone, it is there twice, or the element has no height |
| A list shows nothing | The name after `model` is wrong, or `if` has the name of another entry. `asyncao.log` lists names that do nothing |
| A list shows `{p.name}` or empty lines | The name in the braces is not the one after `as` |
| A list jumps while it scrolls | Its entries have `lazy="yes"` and no fixed `height` |
| A page does not open | Its screen is missing in `layout.html`, or has another name |
| Rules in `@media` do nothing | The usual rule comes later, or is more exact |

## How the HTML works

Every element needs its end tag, except `<img>`, `<input>`, `<br>`, `<link>` and `<meta>`. A mistake is never guessed
around: AsyncAO names the file and the line.

### Elements

| Element | What for |
|---|---|
| `<screen name="…">` | One screen. The names are fixed; see [Screens, values and actions](#screens-values-and-actions) |
| `<div>`, `<span>` and other tags | Boxes and text. `span`, `a`, `b`, `strong`, `i`, `em`, `u`, `s`, `small`, `sub`, `sup`, `code`, `mark` and `label` stand in the line, all others are blocks |
| `<button>` | Something to click. Any other element with `on-click` can be clicked, too |
| `<input>` | A line to write in; `type="password"`, `type="checkbox"` and `type="range"` (with `min`, `max`, `step`) |
| `<textarea>` | Several lines to write in |
| `<select>` with `<option value="…">` | A list to choose from |
| `<label>` | A click on it is a click on the control inside |
| `<img src="…">` | A picture of the theme |
| `<img asset="{…}">` | A picture that AsyncAO finds: a character, an emote, a piece of evidence. The address is a single `{value}`, and only the servers the player has joined are asked for it |
| `<module src="…">` | The elements of another file |
| `<repeat model="…" as="…">` | Its contents once for each entry of a list |

### Values

`{name}` is replaced by the value of that name, in text and in attributes, and follows it when it changes:

```html
<div class="count">{list.count}</div>
```

A value that counts as *on* is `true`, or any other text. *Off* is empty.

What the player writes is not such a value. See [What a theme cannot see](#what-a-theme-cannot-see).

### Showing something only sometimes

```html
<div if="music.loading">Loading…</div>
<div if="music.by && !music.loading">Played by {music.by}</div>
<div if="row.kind == 'server'">…</div>
```

`&&`, `||`, `!`, `==`, `!=` and parentheses work. `if=` also works on `<module>` and `<repeat>`.

`found-by="{settings.search}"` leaves an element out unless every word of that value is somewhere in the text that your
theme gives it. An empty value finds everything. It takes one of the texts for searching, such as `log.search`, and
nothing else. `settings.search.any` is on while something is searched for, and every other search has the same.

### Classes that come and go

```html
<div class="player {p.color}" class.on="{p.on}">…</div>
```

`class.on="{p.on}"` adds the class `on` while the value is on.

### Lists and other blocks

`<repeat model="players" as="p">` writes its contents once for each entry of a list. The name of a list can contain a value, as in
`model="log.{l.id}"`. [Lists](#lists) explains them, and [Building blocks](#building-blocks) has screens, menus and dialogs.

### Modules with values of their own

```html
<module src="modules/search.html" of="servers" hint="Search servers" submit="join-marked"></module>
```

In that file, `{module.hint}` becomes `Search servers`. It can also be the name of a value: with `value="audio.music"`,
`bind="{module.value}"` becomes `bind="audio.music"`, and `{{module.value}}` in a text becomes `{audio.music}`, which shows
the number. [Example: one module, three sliders](#example-one-module-three-sliders) does this.

A module has to get every value it asks for, and none that it has
no use for.

The styles that a module links count for every screen. Give its outermost element a class that no screen uses for
something else.

This module is every search field of the default theme. All of them work alike: the one of `areas` has the text as
`areas.search`, the action `areas.search.clear`, and an element with the id `areas-search`, which gets the keyboard. What
is typed can be several words, in any order.

### What the player does

| Attribute | When |
|---|---|
| `on-click`, `on-double-click` | The element is clicked. The first of two clicks also counts as one |
| `on-right-click` | The same with the right button. In an `<input>` the cursor goes there first, unless that is in the selected words |
| `on-submit` | Enter in a line to write in |
| `scroll-through="position"` | The mouse wheel turns over the element: runs `position.next`, or `position.previous` for up. It works for `emote`, `position`, `color`, `effects`, `sounds` and everything else that has both actions |
| `preview="{e.id}"` | The mouse is on the element. AsyncAO shows what the entry is, for emotes and evidence |
| `bind="…"` | What is written, ticked, moved or chosen here is this value, in both directions |
| `readonly="yes"` | An `<input>` that shows its text and cannot be written in |
| `disabled="{…}"` | While the value is on, the control cannot be used, nor anything inside the element |

The first three have the name of an action, some with something in parentheses: `on-click="open(settings)"`.

### What a theme cannot see

Themes come from anywhere, so none can find out what the player writes, or send it to anybody:

- The text of an `<input>` or `<textarea>` shows only in fields with its name in `bind`. As `{ooc.text}`, in `if=` or
  in a class it is empty. To show it somewhere else, use an `<input readonly="yes" bind="…">`.
- An action gets words that you have written, as in `open(settings)`, or one value of an entry, as in
  `players.choose({p.id})`. Anything put together, such as `open({a}{b})`, is a mistake in the theme. The same goes for
  the `value` of an `<option>`.
- An action takes only the values that are meant for it, which are those in the tables below. With another one it does
  nothing, and the log says so.
- `say` and `ooc-say` send what is in their field. They take no words from the theme.
- Only a click or a key makes an action run.
- `sound`, `click-sound`, `resize` and `drag` have no `{value}` in them.
- AsyncAO shows the address of a link that somebody has written, and asks before it opens.

### More attributes

| Attribute | What it does |
|---|---|
| `placeholder="…"` | Text in an empty field |
| `colors="say.colors"` | Colors the text in an `<input>` as the list says: each entry colors the next `length` letters in its `color` |
| `sound="sfx-guilty"` | Plays that sound of the server when the element comes |
| `click-sound="sfx-selectblip"` | Plays with every click on it |
| `key="{…}"` | With another key it is a new element: its animations begin again and its sound plays again |
| `stays-at-end="yes"` | What scrolls stays at its end when more is added, as in a chat |
| `resize="--side-width" edge="left"` | The mouse can pull at that edge of the element around it, which sets the variable. AsyncAO keeps the size in the player's `user.css`; a double click takes it back. Give the element a smallest size, as in `clamp(240px, var(--side-width, 360px), 60vw)`, or the edge can vanish with it |
| `next-to="say"` | A small window next to the element with that `id`, or next to the words that are selected in that field, or its cursor: above it, or below where there is no room. It lies over everything else and never leaves the window. `--distance: 8px` in its CSS keeps it that far away |
| `avoid="viewport write"` | For an element with `next-to`: the `id`s of what it should not cover. It moves to the closest free place, and covers as little as possible where there is none. Without it, only the field or element that it belongs to stays free |
| `move="{b.id}"` | The mouse can put the element anywhere in the element around it, and AsyncAO keeps the place. For the buttons of `hotkeys.buttons`. Once it is `placed`, its CSS needs `position: absolute`, and `left`, `top` and `translate` as in `modules/hotkey-buttons.html` |
| `drag="log"`, `drop="log ooc"` | For the panels of the courtroom: what can be pulled out, and where it can be dropped again |

## Which CSS works

AsyncAO reads CSS as browsers do, as far as listed here. A property it does not know is a
mistake with file and line. A value it cannot use is left out, and `asyncao.log` in the data folder says where.

| Area | Works |
|---|---|
| Selectors | Tags, classes, `#id`, attributes, ` `, `>`, `+`, `~`; `:hover`, `:active`, `:focus`, `:focus-visible`, `:focus-within`, `:checked`, `:disabled`, `:open`, `:placeholder-shown`, `:empty`, `:first-child`, `:last-child`, `:nth-child()` and its relatives, `:not()`, `:is()`, `:where()`, `:has()`, `:root` |
| Generated boxes | `::before`, `::after`, `::placeholder`, `::selection`, `::thumb` (the knob of a slider), `::scrollbar`, `::scrollbar-thumb`, `::scrollbar-x`, `::scrollbar-x-thumb` |
| Rules | Nesting, `@media` (width, height, orientation, `prefers-color-scheme`, `prefers-reduced-motion`), `@container`, `@supports`, `@layer`, `@keyframes`, `@font-face`, `!important` |
| Variables | `--name` and `var(--name, instead)` |
| Sizes | `px`, `%`, `em`, `rem`, `ch`, `ex`, `vw`, `vh`, `vmin`, `vmax`, `calc()`, `min()`, `max()`, `clamp()` |
| Colors | `#rrggbb`, `#rrggbbaa`, names, `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklab()`, `oklch()`, `color-mix()`, `light-dark()`, `currentcolor` |
| Boxes | `width`, `height` and their limits, `margin`, `padding`, `border`, `border-radius`, `border-image`, `outline`, `box-shadow`, `aspect-ratio`, `overflow`, `box-sizing` (`border-box` from the start) |
| Placing | `display: block`, `inline`, `inline-block`, `flex`, `grid`, `none`; `position: relative`, `absolute`, `fixed`, `sticky` (with `top`); `z-index`, `order`, `gap` and everything around flex and grid except subgrid |
| Backgrounds | Colors, pictures, linear, radial and conic gradients, several at once, with size, position and repeat; `background-clip: text` |
| Text | `font-family`, `font-size`, `font-weight`, `font-style`, `line-height`, `letter-spacing`, `text-align`, `text-transform`, `text-decoration`, `text-shadow`, `text-overflow: ellipsis`, `line-clamp`, `white-space`, `overflow-wrap`, `-webkit-text-stroke` |
| Pictures | `object-fit`, `object-position`, `image-rendering: pixelated` |
| Motion | `transition`, `animation`, `translate`, `rotate`, `scale`, `transform` |
| Effects | `opacity`, `filter`, `backdrop-filter`, `mix-blend-mode`, `clip-path` (`circle`, `ellipse`, `inset`, `polygon`), `mask` |
| Mouse | `cursor` (keywords), `pointer-events`, `user-select` (`text` or `none`) |

Does not work: `float`, tables, `subgrid`, `cqw` and other container units, relative colors (`from`), `color()`, pictures
in `cursor`, WOFF2 fonts, `perspective` as a property, pictures in `var()`.

Different from a browser:

- A word that is too long for its line is broken, unless `overflow-wrap: normal` says otherwise.
- Spaces and line breaks between two tags are not kept.
- Text can only be marked and copied where `user-select: text` says so, in the shipped themes in the logs. The elements
  inside inherit it. What the mouse marks stays inside the outermost element that has it.
- `@media (width)` asks for the size of the window that shows the screen, `vw` and `vh` as well.
- `z-index`, `overflow` and rounded corners work, but `overflow: hidden` cuts straight, not along the round corner.
- A page has the scrollbar of the first element with `overflow: auto`; the others scroll while the mouse is over them.

**Pictures** can be PNG, WebP, JPEG and GIF; animated PNG, WebP and GIF move. AVIF is not supported. **Fonts** can be
TrueType, OpenType and WOFF.

### The variables of the shipped themes

They are in `styles/tokens.css`, each with a remark. The names are not known to AsyncAO, they are only this theme's, except
these:

| Variable | What AsyncAO does with it |
|---|---|
| `--chat-green`, `--chat-red`, `--chat-orange`, `--chat-blue`, `--chat-yellow`, `--chat-pink`, `--chat-cyan`, `--chat-grey` | The colored words of messages |
| `--chat-code` | The codes in the line to write in, such as `\s` and `{`; without it they look like the words around them |
| `--selection-bg`, `--selection-color` | Marked text, in fields and in logs |
| `--caret-width` | The line that shows where you write |
| `--font`, `--font-size` | The usual letters of every screen |
| `--message-size`, `--speaker-size`, `--log-size` | How large they are in messages, in the names above them and in logs |

A chatbox that a character brings has its own font and sizes, which win over those of the theme. The size of the
interface, which players choose in the settings, needs nothing from you: at 125 % one pixel is that much larger, and
`@media (width)` counts in such pixels.

These set sizes that players may pull, or that you may want to change: `--side-width`, `--emotes-height`,
`--record-height`, `--drawer-width`, `--chatbox-height` (a part of the scene, `30%` unless you say otherwise).

## Layout

Each part shows the HTML, the CSS and what AsyncAO makes of them. To try one, put the HTML into a file in `my/`, the CSS into
`my/changes.css`, and name the file with a `<module>` where it should be, as in
[a part of your own](#example-a-part-of-your-own).

The boxes in the pictures look like this:

```css
.box { padding: 8px 12px; background-color: var(--tinted); border: 1px solid var(--tinted-line); border-radius: 6px; color: var(--tinted-text); }
```

### In a row

```html
<div class="row">
  <div class="box">One</div>
  <div class="box">Two</div>
  <div class="box">Three</div>
</div>
```

```css
.row { display: flex; align-items: center; gap: 8px; }
```

![Three boxes next to each other](guide/layout-row.png)

`gap` is the room between them. `align-items: center` puts low and high ones on one middle line.

### Below each other

```html
<div class="column">
  <div class="box">One</div>
  <div class="box">Two</div>
  <div class="box">Three</div>
</div>
```

```css
.column { display: flex; flex-direction: column; gap: 8px; }
```

![Three boxes below each other, as wide as there is room](guide/layout-column.png)

### One takes the room that is left

```html
<div class="row">
  <div class="box">Name</div>
  <div class="box wide">Takes the rest</div>
  <div class="box">Send</div>
</div>
```

```css
.row { display: flex; gap: 8px; }
.row .wide { flex: 1; min-width: 0; }
```

![The box in the middle is stretched](guide/layout-rest.png)

This is how the line to write in works. `min-width: 0` lets it become smaller than its text.

### At both ends, or in the middle

```html
<div class="ends">
  <div class="box">Left</div>
  <div class="box">Right</div>
</div>
<div class="middle">
  <div class="box">In the middle</div>
</div>
```

```css
.ends { display: flex; justify-content: space-between; }
.middle { display: flex; justify-content: center; align-items: center; height: 90px; margin-top: 8px; background-color: var(--inset); }
```

![Two boxes at the ends of a row, and one in the middle of an area](guide/layout-ends.png)

### As many in a row as fit

```html
<div class="cards">
  <div class="box">1</div><div class="box">2</div><div class="box">3</div><div class="box">4</div>
  <div class="box">5</div><div class="box">6</div><div class="box">7</div>
</div>
```

```css
.cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(100px, 1fr)); gap: 8px; }
```

![Seven boxes in two rows of equal columns](guide/layout-cards.png)

The emotes and the characters are laid out like this. In a wider window, more of them stand next to each other.

### A whole screen

```html
<div class="page">
  <div class="box top">top</div>
  <div class="box main">main</div>
  <div class="box side">side</div>
  <div class="box bottom">bottom</div>
</div>
```

```css
.page {
  display: grid; height: 240px; gap: 6px;
  grid-template-columns: 1fr 140px;
  grid-template-rows: auto 1fr auto;
  grid-template-areas: "top    top"
                       "main   side"
                       "bottom bottom";
}
.page .top { grid-area: top; }
.page .main { grid-area: main; }
.page .side { grid-area: side; }
.page .bottom { grid-area: bottom; }
```

![Top and bottom over the whole width, main and side between them](guide/layout-page.png)

To put the side on the left, write `"side main"` and swap the two columns. No HTML changes.

### On top of something

```html
<div class="picture-area">
  <div class="box corner">In the corner</div>
  <div class="box across">Across the bottom</div>
</div>
```

```css
.picture-area { position: relative; height: 160px; background-color: var(--inset); }
.picture-area .corner { position: absolute; right: 8px; top: 8px; }
.picture-area .across { position: absolute; left: 0; right: 0; bottom: 0; }
```

![One box in the top right corner, one along the bottom](guide/layout-over.png)

The chatbox lies on the scene in this way. `left`, `right`, `top` and `bottom` count from the nearest box around it that has a
`position`.

### Room inside and outside

```html
<div class="frame"><div class="box">No room</div></div>
<div class="frame inside"><div class="box">padding of the frame</div></div>
<div class="frame"><div class="box outside">margin of the box</div></div>
```

```css
.frame { margin-bottom: 8px; border: 1px dashed var(--dim); }
.inside { padding: 16px; }
.outside { margin: 4px 40px; }
```

![A box without room around it, one with room on all sides, and one with more on the left and right](guide/layout-room.png)

### Text that is too long

```html
<div class="box cut">A very long name of a character that nobody has room for in a small box like this one</div>
<div class="box">A very long name of a character that nobody has room for in a small box like this one</div>
```

```css
.box { width: 300px; margin-bottom: 8px; }
.cut { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
```

![The first text ends in dots, the second goes on in a second line](guide/layout-text.png)

### A list that scrolls

```html
<div class="scrolls">
  <div class="line-of">Phoenix</div><div class="line-of">Maya</div><div class="line-of">Edgeworth</div>
  <div class="line-of">Franziska</div><div class="line-of">Gumshoe</div><div class="line-of">Apollo</div>
</div>
```

```css
.scrolls { height: 110px; overflow: auto; background-color: var(--inset); }
.line-of { height: 30px; padding: 0 12px; line-height: 30px; border-bottom: 1px solid var(--line); }
```

![Four of six names, with a scrollbar](guide/layout-scroll.png)

It needs a height, or `flex: 1; min-height: 0` inside a column that has one.

### Lines, shadows and gradients

```html
<div class="row">
  <div class="look line">border</div>
  <div class="look round">border-radius</div>
  <div class="look shadow">box-shadow</div>
  <div class="look fade">gradient</div>
</div>
```

```css
.row { display: flex; gap: 16px; padding: 8px; }
.look { flex: 1; height: 70px; line-height: 70px; text-align: center; background-color: var(--card); color: var(--text); }
.line { border: 2px solid var(--gold); line-height: 66px; }
.round { border-radius: 20px; }
.shadow { box-shadow: 0 6px 16px #000000c0; }
.fade { background-image: linear-gradient(90deg, #4a3a8c, #a04a7c); }
```

![Four boxes, one with each of these looks](guide/look-boxes.png)

## Ready-made parts

A copy of Default, Square or Starter has these in `styles/controls.css` and `styles/icons.css`. Use the classes, and your
own parts match the others.

### Buttons

```html
<div class="row">
  <button>Usual</button>
  <button class="strong">Most important</button>
  <button class="danger">Cannot be undone</button>
  <button disabled="yes">Not now</button>
</div>
```

```css
.row { display: flex; gap: 8px; }
```

![A gray, a blue, a red and a faint button](guide/parts-buttons.png)

### Fields

```html
<div class="column">
  <input placeholder="A line to write in">
  <select bind="log.filter"><option value="">A list to choose from</option></select>
  <label class="tick"><input type="checkbox">Something to tick</label>
  <input type="range" min="0" max="100">
</div>
```

```css
.column { display: flex; flex-direction: column; gap: 10px; width: 260px; }
```

![A text field, a list, a box to tick and a slider](guide/parts-fields.png)

With `bind="…"`, each of them shows and changes a value.

### A switch, a search and a face

```html
<div class="row">
  <div class="pills"><div class="pill on">Log</div><div class="pill">OOC</div><div class="pill">Music</div></div>
  <div class="search"><div class="icon icon-find"></div><input placeholder="Search"></div>
  <div class="picture"><img asset="phoenix"><div class="initials">Ph</div></div>
</div>
```

```css
.row { display: flex; align-items: center; gap: 12px; }
.row .search { width: 180px; }
.row .picture { --icon: 40px; }
```

![Three choices with one marked, a search field, and the first letters of a name](guide/parts-switch.png)

In a real part, `class.on="{…}"` marks the choice, and `on-click` makes it. The picture gets its address from a value, as in
`asset="{p.icon}"`; until it is there, the letters show.

### Icons

```html
<div class="icons">
  <div class="icon icon-star"></div><div class="icon icon-heart"></div><div class="icon icon-note"></div>
  <div class="icon icon-gear"></div><div class="icon icon-person"></div><div class="icon icon-picture"></div>
  <div class="icon icon-hammer"></div><div class="icon icon-scales"></div><div class="icon icon-shield"></div>
  <div class="icon icon-lock"></div><div class="icon icon-edit"></div><div class="icon icon-delete"></div>
</div>
```

```css
.icons { display: flex; gap: 18px; font-size: 22px; }
```

![A star, a heart, a note, a gear, a person, a picture, a hammer, scales, a shield, a lock, a pen and a bin](guide/parts-icons.png)

An icon is a letter of a font, so `font-size` and `color` change it. `styles/icons.css` has all of them.

## Subthemes

A subtheme is another look of the same theme, such as a night version or the colors of one case. The player picks one
in the settings under **Variant**. Otherwise the server decides: in AO2 servers, `/subtheme night` asks everyone in the
area for the subtheme `night`.

```html
<link rel="subtheme" href="subthemes/night/" title="Night">
```

The name of the folder is the name that servers ask for. In the folder can be:

- `subtheme.css`, which comes after all styles of the theme. Addresses in it count from the folder of the theme:
  `url("fonts/Court.ttf")`;
- files in the same places as those of the theme, which replace them. `subthemes/night/images/logo.png` stands in for
  `images/logo.png`, and so does a style sheet or a font.

A subtheme changes looks only. It cannot have HTML files, because then a screen could miss something in one variant only.
To hide or rearrange something, use CSS; every screen has the attribute `subtheme` for that:

```css
screen[subtheme=night] .banner { display: none; }
```

Starter has a light one to look at. If a server asks for a subtheme that your theme does not have, nothing changes.

## Examples

Each example works in a new copy of Default, Square or Starter, except the last one, which is a theme of its own. A block
shows the whole file that is named above it. Where it says *under* or *in place of* a line, only that line of the file
matters. *Without* means to cut these lines out of the file.

Every other file that an example names in `my/` or `subthemes/` is new, except `my/changes.css`: make it yourself, with
exactly that name, and its folder if there is none yet. The folder `my` is there already.

### Example: other colors and rounder corners

Everything uses the variables in `styles/tokens.css`, so a few of them change every screen.

![The courtroom in violet and pink](guide/example-colors.png)

`my/changes.css`:

```css
screen {
  /* Backgrounds, from the lowest to the highest. */
  --inset: #141019; --drawer: #1a1521; --panel: #201a29; --card: #2a2236; --hover: #30273e; --raised: #463a5a;
  --line: #3a3049; --line-strong: #54466b;

  /* What is chosen, and the text on it. */
  --accent: #ff8fc7; --accent-light: #ffb3d9; --accent-ink: #2a1020; --chosen: #56364a;

  --radius: 10px; --radius-inner: 8px;
}
```

### Example: a chatbox of glass and gold

![A blue chatbox with a gold frame, and the name in the middle of its edge](guide/example-chatbox.png)

`my/changes.css`:

```css
.stage { --chatbox-height: 34%; }

.stage .chatbox {
  left: 2%; right: 2%; bottom: 2%;
  background-image: linear-gradient(#24345ce0, #0c1226f0);
  border: 2px solid #d8b060; border-radius: 12px;
}
.stage .chatbox .name {
  left: 50%; translate: -50% 50%; border-radius: 999px;
  background-color: #d8b060; color: #20160a;
}
.stage .chatbox .message { top: 26px; }
.stage .chatbox .more { background-color: #d8b060; }

/* The words that players color. */
.stage { --chat-green: #7dff9a; --chat-red: #ff7d8c; }
```

A chatbox that a character brings has the class `own` as well, and rules of its own in `styles/stage.css` that win over
these. To see yours, speak as a character without one, or turn off the chatboxes of characters in the settings.

### Example: the panels on the left

The courtroom is a grid of two columns. This changes their places, and with them all that belongs to that edge.

![The emotes and the log on the left, the scene on the right](guide/example-left.png)

`my/changes.css`:

```css
.courtroom-screen {
  grid-template-columns: var(--side) minmax(0, 1fr);

  .side { grid-column: 1; border-left: none; border-right: 1px solid var(--line); }
  .court { grid-column: 2; }

  /* The emote under the mouse shows beside the panels, over the scene. */
  .emote-preview { right: auto; left: calc(100% + 8px); }
}
```

The edge that the mouse can pull is an element, so it moves in the HTML.

`screens/courtroom.html`, in place of `<div id="size-side" class="grip" resize="--side-width" edge="left"></div>`:

```html
<div id="size-side" class="grip" resize="--side-width" edge="right"></div>
```

### Example: the emotes below the scene

The emotes leave the side for a row of their own, and the panels get their room. This is the third of the
[ways to move something](#three-ways-to-move-something): the lines go to another box.

![The emotes in a row below the scene, and the log over the whole height of the side](guide/example-emotes.png)

First cut the emotes out of the side. `screens/courtroom.html`, without:

```html
    <div class="emotes-part">
    <div class="emotes">
      <div class="no-emotes" if="!playing">You are watching. Pick a character in the Wardrobe to speak.</div>
      <repeat model="emotes" as="e">
        <div id="emote-{e.id}" class="emote" class.on="{e.on}" on-click="emote({e.id})" on-right-click="emote.hold({e.id})" preview="{e.id}">
          <img asset="{e.icon}"><div class="text">{e.name}</div>
          <img if="e.on" asset="{e.icon.on}">
        </div>
      </repeat>
    </div>
      <module src="modules/emote-preview.html" if="emote.preview && !window.emote"></module>
      <div id="size-emotes" class="grip" resize="--emotes-height" edge="bottom"></div>
    </div>
```

Then paste them below the scene, directly in the screen. They come right before the side.

`screens/courtroom.html`, in place of `<div class="side">`:

```html
    <div class="emotes-part">
    <div class="emotes">
      <div class="no-emotes" if="!playing">You are watching. Pick a character in the Wardrobe to speak.</div>
      <repeat model="emotes" as="e">
        <div id="emote-{e.id}" class="emote" class.on="{e.on}" on-click="emote({e.id})" on-right-click="emote.hold({e.id})" preview="{e.id}">
          <img asset="{e.icon}"><div class="text">{e.name}</div>
          <img if="e.on" asset="{e.icon.on}">
        </div>
      </repeat>
    </div>
      <module src="modules/emote-preview.html" if="emote.preview && !window.emote"></module>
      <div id="size-emotes" class="grip" resize="--emotes-height" edge="bottom"></div>
    </div>
  <div class="side">
```

The grid needs a row for them, and the scene has to leave it free. `my/changes.css`:

```css
.courtroom-screen {
  /* The new row is 130 pixels high: 76 + 130 = 206. */
  --stage: min(100vh - 206px, (100vw - var(--side)) * 3 / 4);
  grid-template-rows: 30px minmax(0, 1fr) 130px 46px;

  .emotes-part { grid-column: 1; grid-row: 3; height: auto; max-height: none; min-height: 0; border-top: 1px solid var(--line); }
  .side { grid-row: 2 / 4; }
  .write { grid-row: 4; }

  /* The row has a fixed height, so there is nothing to pull. */
  #size-emotes { display: none; }

  /* The emote under the mouse shows above the row, over the scene. */
  .emote-preview { right: auto; left: 8px; top: auto; bottom: calc(100% + 8px); }
}
```

`height`, `max-height` and `min-height` take back what `screens/courtroom.css` says for the emotes in the side.

### Example: a log that is always there

The log gets a column on the left, and the tabs are for the other panels.

![The log on the left, the scene in the middle, the emotes and the OOC chat on the right](guide/example-log.png)

It is no panel any more, so its line goes. `layout.html`, without:

```html
<meta name="panel" content="log" title="Log">
```

Its tab goes as well. `screens/courtroom.html`, without:

```html
        <div id="panel-log" class="pill" class.on="{panel.log}" if="!window.log" on-click="panel(log)" drag="log">Log</div>
```

The module with its contents moves out of the tabs. `screens/courtroom.html`, without:

```html
      <module src="modules/log.html" if="panel.log"></module>
```

It comes back in a box of its own, right before the scene, and without the `if`, so that it always shows.

`screens/courtroom.html`, in place of `<div class="court">`:

```html
<div class="log-column">
    <module src="modules/log.html"></module>
  </div>
  <div class="court">
```

Nothing can be dropped on the tabs under this name any more.

`screens/courtroom.html`, in place of `drop="log ooc areas players evidence music sound pairing style commands server"`:

```html
drop="ooc areas players evidence music sound pairing style commands server"
```

`my/changes.css`:

```css
.courtroom-screen {
  --log-column: 280px;
  --stage: min(100vh - 76px, (100vw - var(--side) - var(--log-column)) * 3 / 4);
  grid-template-columns: var(--log-column) minmax(0, 1fr) var(--side);

  /* Everything moves on by one column. */
  .banner, .write { grid-column: 1 / 4; }
  .log-column { grid-column: 1; grid-row: 2; display: flex; flex-direction: column; min-width: 0; min-height: 0; background-color: var(--drawer); border-right: 1px solid var(--line); }
  .court { grid-column: 2; }
  .side { grid-column: 3; }

  .log-tools { flex-wrap: wrap; border-top: none; }
  .log-tools .search { flex: 1 0 100%; }
}
```

### Example: other tabs

**Players** comes first and is in front, and **Sound** is gone: the settings have the volume, too.

![The tabs begin with Players, which is in front](guide/example-tabs.png)

`layout.html` says which panel is in front, and which there are. `layout.html`, without:

```html
<meta name="panel" content="players" title="Players">
```

`layout.html`, without:

```html
<meta name="panel" content="sound" title="Sound">
```

`layout.html`, in place of `<meta name="panel" content="log" title="Log">`:

```html
<meta name="panel" content="players" title="Players">
<meta name="panel" content="log" title="Log">
```

The tabs themselves are in the courtroom. `screens/courtroom.html`, without:

```html
        <div id="panel-players" class="pill" class.on="{panel.players}" if="!window.players" on-click="panel(players)" drag="players">Players</div>
```

`screens/courtroom.html`, under `<div class="pills panels">`:

```html
        <div id="panel-players" class="pill" class.on="{panel.players}" if="!window.players" on-click="panel(players)" drag="players">Players</div>
```

`screens/courtroom.html`, without:

```html
        <div id="panel-sound" class="pill" class.on="{panel.sound}" if="!window.sound" on-click="panel(sound)" drag="sound">Sound</div>
```

`screens/courtroom.html`, without:

```html
      <module src="modules/volume.html" if="panel.sound"></module>
```

`screens/courtroom.html`, in place of `drop="log ooc areas players evidence music sound pairing style commands server"`:

```html
drop="log ooc areas players evidence music pairing style commands server"
```

### Example: the smallest panel

A window with the rules of your case, and a button that opens it. It is never a tab, so it needs only three things: its line,
a button and its contents. They are short, so there is no module.

The panel. `layout.html`, under `<meta name="panel" content="ooc" title="OOC">`:

```html
<meta name="panel" content="rules" title="Rules" start="closed" size="320 220">
```

The button. A second click closes the window.

`screens/courtroom.html`, under `<div class="line-between"></div>`:

```html
<button id="open-rules" class.on="{window.rules}" on-click="window(rules)">Rules</button>
```

The contents, in the screen for windows.

`screens/panel.html`, under `<screen name="panel" class="panel-screen">`:

```html
<div class="rules" if="panel.rules">
  <div>1. No objections before the first testimony.</div>
  <div>2. Evidence needs a picture.</div>
  <div>3. Be kind to the judge.</div>
</div>
```

`my/changes.css`:

```css
.rules { display: flex; flex-direction: column; gap: 8px; padding: 14px; }
```

To see what each line does, take one away at a time: without the first, the window is called *rules* and has the usual size;
without the last, it is empty.

### Example: the music over the scene

The music leaves the tabs and lies over the scene, where a button opens and closes it. The module `modules/music.html` stays as
it is. Only the place that names it is another one.

![The list of songs over the left half of the scene, and no tab for it](guide/example-music.png)

`layout.html`, in place of `<meta name="panel" content="music" title="Music">`:

```html
<meta name="panel" content="music" title="Music" start="over" opens="over">
```

With `start="closed"` it waits for the button. With `start="over"`, as here, it is open at first.

It has no tab any more. `screens/courtroom.html`, without:

```html
        <div id="panel-music" class="pill" class.on="{panel.music}" if="!window.music" on-click="panel(music)" drag="music">Music</div>
```

`screens/courtroom.html`, without:

```html
      <module src="modules/music.html" if="panel.music"></module>
```

`screens/courtroom.html`, in place of `drop="log ooc areas players evidence music sound pairing style commands server"`:

```html
drop="log ooc areas players evidence sound pairing style commands server"
```

Instead, it gets a place in the scene, which shows while `over.music` is on.

`screens/courtroom.html`, under `<module src="modules/stage.html"></module>`:

```html
<div class="music-over" if="over.music"><module src="modules/music.html"></module></div>
```

`screens/courtroom.html`, under `<div class="line-between"></div>`:

```html
<button id="open-music" class.on="{over.music}" on-click="over(music)">Music</button>
```

`my/changes.css`:

```css
.courtroom-screen .music-over {
  position: absolute; left: 2%; top: 3%; width: 48%; height: 60%; z-index: 5; display: flex; flex-direction: column; overflow: hidden;
  background-color: var(--drawer); border: 1px solid var(--line-strong); border-radius: var(--radius);
}
```

The box around the module is needed: a module has no place and no size of its own.

### Example: one module, three sliders

A small module that is used three times, each time for another value. The sliders are always at the top of the side, so they need
no panel.

![Three sliders for all sound, the music and the blips above the emotes](guide/example-sliders.png)

`my/slider.html`:

```html
<div class="my-slider">
  <div class="my-slider-name">{module.name}</div>
  <input type="range" min="0" max="100" bind="{module.value}">
  <div class="my-slider-number">{{module.value}}</div>
</div>
```

`name` and `value` are names that this file has chosen. Whoever uses it has to give both.

`my/sliders.html`:

```html
<link rel="stylesheet" href="my/sliders.css">
<div class="my-sliders">
  <module src="my/slider.html" name="Everything" value="audio.master"></module>
  <module src="my/slider.html" name="Music" value="audio.music" if="music.song"></module>
  <module src="my/slider.html" name="Blips" value="audio.blips"></module>
</div>
```

The one for the music is only there while a song plays.

`my/sliders.css`:

```css
.my-sliders {
  display: flex; flex-direction: column; flex-shrink: 0; gap: 4px; padding: 10px 12px; border-bottom: 1px solid var(--line);

  .my-slider { display: flex; align-items: center; gap: 10px; height: 22px; }
  .my-slider-name { width: 80px; color: var(--dim); }
  .my-slider input { flex: 1; min-width: 0; }
  .my-slider-number { width: 30px; text-align: right; }
}
```

`screens/courtroom.html`, under `<div id="size-side" class="grip" resize="--side-width" edge="left"></div>`:

```html
<module src="my/sliders.html"></module>
```

### Example: a log that can be pulled

The log is below the scene, and its upper edge can be pulled. The scene makes room.

![The log below the scene, with a line on its upper edge](guide/example-pull.png)

As in [a log that is always there](#example-a-log-that-is-always-there), it is no panel any more.

`layout.html`, without:

```html
<meta name="panel" content="log" title="Log">
```

`screens/courtroom.html`, without:

```html
        <div id="panel-log" class="pill" class.on="{panel.log}" if="!window.log" on-click="panel(log)" drag="log">Log</div>
```

`screens/courtroom.html`, without:

```html
      <module src="modules/log.html" if="panel.log"></module>
```

`screens/courtroom.html`, in place of `drop="log ooc areas players evidence music sound pairing style commands server"`:

```html
drop="ooc areas players evidence music sound pairing style commands server"
```

The log comes back in a box with an edge. `screens/courtroom.html`, in place of `<div class="side">`:

```html
<div class="log-row">
    <module src="modules/log.html"></module>
    <div id="size-log" class="grip" resize="--log-row-height" edge="top"></div>
  </div>
  <div class="side">
```

`my/changes.css`:

```css
.courtroom-screen {
  /* At least 100 pixels, 160 at first, and never more than 40 % of the window. */
  --log-row: clamp(100px, var(--log-row-height, 160px), 40vh);
  --stage: min(100vh - 76px - var(--log-row), (100vw - var(--side)) * 3 / 4);
  grid-template-rows: 30px minmax(0, 1fr) var(--log-row) 46px;

  .log-row {
    position: relative; grid-column: 1; grid-row: 3; display: flex; flex-direction: column; min-width: 0; min-height: 0;
    background-color: var(--drawer); border-top: 1px solid var(--line);
  }
  .side { grid-row: 2 / 4; }
  .write { grid-row: 4; }

  /* Always a little visible, so that players find it. */
  #size-log { opacity: 0.4; }
  #size-log:hover { opacity: 0.8; }
}
```

### Example: a layout that is locked in

Everything has its size in pixels, and nothing can be pulled. In a larger window, the courtroom is in the middle.

![The courtroom in the middle of the window, with room around it](guide/example-locked.png)

`my/changes.css`:

```css
.courtroom-screen { .grip { display: none; } }

/* Only where there is room for all of it. In a smaller window, the usual sizes count, so nothing is cut off. */
@media (min-width: 1140px) and (min-height: 616px) {
  .courtroom-screen {
    --side: 420px; --stage: 540px;
    grid-template-columns: 720px 420px; grid-template-rows: 30px 540px 46px;
    justify-content: center; align-content: center;

    .emotes-part { height: 138px; }
  }
}
```

The numbers belong together: 720 is 540 × 4 / 3, for the scene. 720 and 420 are 1140, and 30, 540 and 46 are 616.

### Example: the line to write in at the top

The line goes between the buttons and the scene. That is easy; the menus are what needs care. They open upwards, where
there is no room any more, and they would be below the side.

![The line to write in right below the buttons at the top](guide/example-line.png)

`my/changes.css`:

```css
.courtroom-screen {
  grid-template-rows: 30px 46px minmax(0, 1fr);

  /* Over the scene and the side, since its menus lie over them. */
  .write { grid-row: 2; position: relative; z-index: 3; border-top: none; border-bottom: 1px solid var(--line); }
  .court, .side { grid-row: 3; }

  /* All its menus open downwards. */
  .write .menu { bottom: auto; top: 40px; }
}
```

`--stage` stays as it is: the rows are only in another order. The **+** and the popup for selected words look for room by
themselves.

### Example: a menu of your own

**Pairing** and **Style** leave the top for a menu **More**. A panel remembers whether the menu is open; see
[Menus](#menus).

![An open menu with two entries below the button More](guide/example-menu.png)

`layout.html`, under `<meta name="panel" content="ooc" title="OOC">`:

```html
<meta name="panel" content="more" title="More" start="closed" opens="over">
```

`screens/courtroom.html`, without:

```html
    <button id="open-pairing" class.on="{window.pairing}" on-click="window(pairing)">Pairing</button>
    <button id="open-style" class.on="{window.style}" on-click="window(style)">Style</button>
```

The button, the cover and the menu, in one box.

`screens/courtroom.html`, under `<div class="line-between"></div>`:

```html
<div class="more-menu">
  <button id="open-more" class.on="{over.more}" on-click="over(more)">More</button>
  <div class="more-cover" if="over.more" on-click="over(more)"></div>
  <div class="more-entries" if="over.more">
    <div class="more-entry" class.on="{window.pairing}" on-click="window(pairing)">Pairing</div>
    <div class="more-entry" class.on="{window.style}" on-click="window(style)">Style</div>
  </div>
</div>
```

`my/changes.css`:

```css
/* The scene comes later in the HTML, so the menu would be below it. */
.courtroom-screen .banner { position: relative; z-index: 6; }

.more-menu {
  position: relative;

  .more-cover { position: fixed; left: 0; top: 0; right: 0; bottom: 0; z-index: 10; }
  .more-entries {
    position: absolute; right: 0; top: 28px; z-index: 11; width: 160px; padding: 5px;
    background-color: var(--card); border: 1px solid var(--line-strong); border-radius: var(--radius-large); box-shadow: 0 8px 24px #00000088;
  }
  .more-entry { height: 28px; padding: 0 8px; line-height: 28px; border-radius: var(--radius-inner); }
  .more-entry:hover { background-color: var(--raised); color: var(--text); }
  .more-entry.on { color: var(--accent); }
}
```

The menu stays open after a click on an entry, until the player clicks somewhere else. An element has only one `on-click`.

### Example: a dialog of your own

The rules of the case once more, this time over the whole courtroom, in the [ready-made window](#dialogs-and-messages).

![A window with three rules in the middle of the darkened courtroom](guide/example-dialog.png)

`layout.html`, under `<meta name="panel" content="ooc" title="OOC">`:

```html
<meta name="panel" content="rules" title="Rules" start="closed" opens="over">
```

`screens/courtroom.html`, under `<div class="line-between"></div>`:

```html
<button id="open-rules" on-click="over(rules)">Rules</button>
```

At the end of the screen, next to the other dialogs. `screens/courtroom.html`, under `<module src="modules/login.html"></module>`:

```html
<module src="my/rules.html" if="over.rules"></module>
```

`my/rules.html`:

```html
<link rel="stylesheet" href="my/rules.css">
<div class="cover rules">
  <div class="window">
    <div class="window-head"><div class="window-title">Rules of this case</div></div>
    <div class="window-body">
      <div>1. No objections before the first testimony.</div>
      <div>2. Evidence needs a picture.</div>
      <div>3. Be kind to the judge.</div>
    </div>
    <div class="window-foot"><div class="space"></div><button class="strong" on-click="over(rules)">Close</button></div>
  </div>
</div>
```

`my/rules.css`:

```css
/* Over the scene and the hotkeys, below the questions of the program. */
.rules {
  z-index: 30;
  .window { width: 420px; }
  .window-body { overflow: auto; }
}
```

### Example: a log with names above

A list inside a list: `log` has the lines, and `log.` with the `id` of a line has the parts of its message.

![The log, with each name in a line of its own above the message](guide/example-names.png)

`modules/log-lines.html`:

```html
<link rel="stylesheet" href="my/log-lines.css">
<repeat model="log" as="l">
  <div id="log-{l.id}" class="my-line" class.own="{l.own}" class.called="{l.called}" class.waiting="{l.waiting}">
    <div class="my-line-head"><div class="my-line-name">{l.name}</div><div class="log-time">{l.time}</div></div>
    <div if="l.message">
      <repeat model="log.{l.id}" as="part">
        <span class="log-words" if="!part.link" class.bold="{part.bold}" class.italic="{part.italic}" style="color: {part.color}">{part.text}</span>
        <a class="link log-words" if="part.link" on-click="link.open({part.link})">{part.text}</a>
      </repeat>
    </div>
    <div class="log-shout" if="l.shout">{l.text}</div>
    <div if="l.evidence">Evidence: {l.text}</div>
    <div class="log-song" if="l.song">♪ {l.text}</div>
    <div class="log-song" if="l.silence">♪ Silence</div>
  </div>
</repeat>
```

`my/log-lines.css`:

```css
.my-line {
  flex-shrink: 0; padding: 6px 10px; overflow-wrap: anywhere; background-color: var(--card); border-left: 3px solid var(--line-strong);

  .my-line-head { display: flex; align-items: center; gap: 8px; }
  .my-line-name { flex: 1; min-width: 0; font-weight: 700; color: var(--text); }
}
.my-line.own { border-left-color: var(--accent); }
```

The entries of `log` are of different kinds, so each kind has an `if`. Keep the `id` and the classes `own`, `called` and
`waiting`: the styles of the default theme use them.

### Example: the chosen emote, always in view

`emote-preview` is one of the [elements that AsyncAO fills](#elements-that-asyncao-fills). In the default theme it only
comes with the mouse. Here it has a place in the side, and shows the chosen emote while the mouse is elsewhere.

![The character large at the top of the side, above the small pictures of the emotes](guide/example-emote.png)

The `id` can only be there once, so the old place goes.

`screens/courtroom.html`, in place of `<module src="modules/emote-preview.html" if="emote.preview && !window.emote"></module>`:

```html
<!-- The preview is at the top of the side. -->
```

`screens/courtroom.html`, under `<div id="size-side" class="grip" resize="--side-width" edge="left"></div>`:

```html
<div class="my-emote" if="playing"><div id="emote-preview" class="my-emote-picture" scroll-through="emote"></div></div>
```

`my/changes.css`:

```css
/* The scene is 4 by 3, and so is the preview. Without a height it would not show. */
.my-emote { flex-shrink: 0; padding: 10px 10px 0; }
.my-emote-picture { width: 100%; aspect-ratio: 4 / 3; overflow: hidden; background-color: var(--inset); border-radius: var(--radius); }
```

`scroll-through="emote"` lets the player scroll through the emotes on the picture.

### Example: the courtroom in a narrow window

Up to 800 pixels, the scene is as wide as the window, and the panels are below it.

![A narrow window: the scene at the top, the emotes and the log below, and the line to write in in two rows](guide/example-narrow.png)

`my/changes.css`:

```css
@media (max-width: 800px) {
  .courtroom-screen {
    /* The scene may take half of the height. */
    --stage: min(50vh, 100vw * 3 / 4);
    grid-template-columns: minmax(0, 1fr); grid-template-rows: 30px var(--stage) minmax(0, 1fr) auto;

    .banner, .court, .side, .write { grid-column: 1; }
    .side { grid-row: 3; border-left: none; }
    .write { grid-row: 4; flex-wrap: wrap; gap: 6px 8px; padding: 8px 10px; }
    .line-to-say { flex: 1 1 40%; }

    /* There is no side to pull any more. */
    #size-side { display: none; }
    .emote-preview { right: 8px; }
  }
}
```

Pull the window of AsyncAO smaller, and the courtroom changes at once.

### Example: places as in AO2

Every part has its place in pixels, as in `courtroom_design.ini`, and the whole courtroom grows with the window. A line of
AO2 such as `ic_chatlog = 512, 0, 448, 240` becomes `--x: 512; --y: 0; --width: 448; --height: 240` here. The courtroom of
this example is 960 by 640.

![A courtroom with fixed places: the scene at the top left, log, chat and areas on the right, the emotes below](guide/example-ao2.png)

`layout.html`, in place of `<module src="screens/courtroom.html"></module>`:

```html
<module src="my/ao2.html"></module>
```

`my/ao2.html`:

```html
<link rel="stylesheet" href="screens/courtroom.css">
<link rel="stylesheet" href="my/ao2.css">
<screen name="courtroom" class="courtroom-screen ao2-screen">
  <div class="ao2">
    <div class="at" style="--x: 0; --y: 0; --width: 512; --height: 384">
      <div class="stage">
        <module src="modules/stage.html"></module>
        <div if="shown.evidence && !shown.again" sound="sfx-evidenceshoop"></div>
        <div id="shown-evidence" class="shown-evidence" class.left="{shown.left}" class.beside="{comment}" class.right-of-comment="{comment.left}" class.again="{shown.again}" if="shown.evidence" on-click="evidence.open">
          <img asset="{shown.picture}"><div class="shown-name">{shown.name}</div>
        </div>
        <div class="over-stage" if="over.evidence"><module src="modules/evidence.html"></module></div>
      </div>
    </div>
    <div class="at" style="--x: 512; --y: 0; --width: 448; --height: 240"><module src="modules/log.html"></module></div>
    <div class="at" style="--x: 512; --y: 240; --width: 448; --height: 160"><module src="modules/ooc.html"></module></div>
    <div class="at" style="--x: 512; --y: 400; --width: 448; --height: 148"><module src="modules/areas.html"></module></div>
    <div class="at" style="--x: 0; --y: 384; --width: 512; --height: 128">
      <div class="emotes">
        <div class="no-emotes" if="!playing">You are watching. Pick a character in the Wardrobe to speak.</div>
        <repeat model="emotes" as="e">
          <div id="emote-{e.id}" class="emote" class.on="{e.on}" on-click="emote({e.id})" on-right-click="emote.hold({e.id})" preview="{e.id}">
            <img asset="{e.icon}"><div class="text">{e.name}</div>
            <img if="e.on" asset="{e.icon.on}">
          </div>
        </repeat>
      </div>
    </div>
    <div class="at row" style="--x: 0; --y: 512; --width: 512; --height: 36">
      <label class="tick"><input type="checkbox" id="preanimation" bind="preanimation">Preanimation</label>
      <div class="space"></div>
      <button on-click="judge.testimony" if="judge">Testimony</button>
      <button on-click="judge.examination" if="judge">Cross-exam</button>
    </div>
    <div class="at row" style="--x: 0; --y: 548; --width: 960; --height: 46">
      <module src="modules/shouts.html"></module>
      <module src="modules/effects.html"></module>
      <module src="modules/sounds.html"></module>
      <input id="showname" bind="showname" placeholder="{showname.usual}" if="shownames">
      <module src="modules/position.html"></module>
      <module src="modules/text-color.html"></module>
      <module src="modules/insert.html"></module>
      <div class="line-to-say">
        <input id="say" bind="say" colors="say.colors" disabled="{muted}{server.away}" placeholder="Say something" on-submit="say" on-right-click="marks.here">
        <div id="muted" class="muted" if="muted">The server has muted you.</div>
      </div>
      <module src="modules/marks.html"></module>
      <button id="send" disabled="{muted}{server.away}" on-click="say">Send</button>
    </div>
    <div class="at row" style="--x: 0; --y: 594; --width: 960; --height: 46">
      <button on-click="open(wardrobe)">Change character</button>
      <button class.on="{over.evidence}" on-click="over(evidence)">Evidence</button>
      <button class.on="{window.music}" on-click="window(music)">Music</button>
      <button class.on="{window.players}" on-click="window(players)">Players</button>
      <button class.on="{window.pairing}" on-click="window(pairing)">Pair</button>
      <div class="space"></div>
      <button on-click="open(settings)">Settings</button>
      <button on-click="leave">Back to lobby</button>
    </div>
  </div>
  <module src="modules/hotkey-buttons.html"></module>
  <module src="modules/connection.html"></module>
  <module src="modules/notice.html"></module>
  <module src="modules/pair-invitation.html"></module>
  <module src="modules/login.html"></module>
  <module src="modules/server-notices.html"></module>
</screen>
```

`my/ao2.css`:

```css
.ao2-screen {
  /* As high as the window, or as its width allows. The scene is 384 of the 640 pixels. */
  --ao2: min(100vh, 100vw * 640 / 960); --stage: calc(var(--ao2) * 384 / 640);
  display: flex; align-items: center; justify-content: center;

  .ao2 { position: relative; height: var(--ao2); aspect-ratio: 960 / 640; background-color: var(--drawer); }
  .at {
    position: absolute; display: flex; flex-direction: column;
    left: calc(var(--x) * 100% / 960); top: calc(var(--y) * 100% / 640); width: calc(var(--width) * 100% / 960); height: calc(var(--height) * 100% / 640);
  }
  .row { flex-direction: row; align-items: center; gap: 8px; padding: 0 10px; }
  .emotes { flex: 1; }
  #showname { width: 110px; flex: none; }
}
```

To take over a theme, change 960 and 640 to the size in its line `courtroom`, and 384 to the height of its `viewport`.
Then copy the four numbers of each part. [The names](#the-names) says which module belongs to which.

Letters and buttons keep their size when the window grows. The panels that have no place here open in windows; one of your
own place needs only its module in another `at`.

### Example: a panel of your own

A panel can have anything in it, also what other panels have. This one, `talk`, has the OOC chat and the volume. Every value and
action of the courtroom works in every panel, as a tab and in a window.

`my/talk.html`:

```html
<link rel="stylesheet" href="my/talk.css">
<div class="talk">
  <module src="modules/ooc.html"></module>
  <module src="modules/volume.html"></module>
</div>
```

`my/talk.css`:

```css
.talk { display: flex; flex-direction: column; flex: 1; min-height: 0; }
```

`layout.html`, under `<meta name="panel" content="ooc" title="OOC">`:

```html
<meta name="panel" content="talk" title="Talk and sound" size="420 600">
```

It needs a tab, a place below the tabs, and one in the screen for windows. [Everything that belongs to a
panel](#everything-that-belongs-to-a-panel) says what each of them is for.

`screens/courtroom.html`, under `<div class="pills panels">`:

```html
<div id="panel-talk" class="pill" class.on="{panel.talk}" if="!window.talk" on-click="panel(talk)" drag="talk">Talk</div>
```

`screens/courtroom.html`, under `<module src="modules/ooc.html" if="panel.ooc"></module>`:

```html
<module src="my/talk.html" if="panel.talk"></module>
```

`screens/panel.html`, under `<module src="modules/ooc.html" if="panel.ooc"></module>`:

```html
<module src="my/talk.html" if="panel.talk"></module>
```

So that its window can be dropped on the tabs again:

`screens/courtroom.html`, in place of `drop="log ooc areas players evidence music sound pairing style commands server"`:

```html
drop="log ooc talk areas players evidence music sound pairing style commands server"
```

Only the pictures of the scene cannot be in a window: `viewport`, `effect`, `sticker` and `comment-picture`.

### Example: a part of your own

The song that plays, with a slider and a button, at the top of the courtroom. The names `music.song`, `audio.music` and
`music.stop` are in the tables under [courtroom](#courtroom).

![A song, a slider and a button at the top left](guide/example-playing.png)

`my/now-playing.html`:

```html
<link rel="stylesheet" href="my/now-playing.css">
<div class="now-playing" if="music.song">
  <div class="icon icon-note"></div>
  <div class="song">{music.song}</div>
  <input type="range" min="0" max="100" bind="audio.music">
  <button on-click="music.stop">Stop</button>
</div>
```

`my/now-playing.css`:

```css
.now-playing {
  display: flex; align-items: center; gap: 8px; min-width: 0; padding: 0 10px; color: var(--dim);

  .song { max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text); }
  input { width: 90px; flex: none; }
  button { height: 22px; line-height: 20px; }
}
```

`screens/courtroom.html`, under `<module src="modules/server-tabs.html"></module>`:

```html
<module src="my/now-playing.html"></module>
```

### Example: a list

The players that the server lists, as a row of small pictures over the scene. The name shows under the mouse, and a click marks the
player in the panel **Players**.

![Pictures of the players at the top of the scene](guide/example-people.png)

`my/people.html`:

```html
<link rel="stylesheet" href="my/people.css">
<div class="people">
  <repeat model="players" as="p">
    <div class="person" class.own="{p.own}" class.marked="{p.on}" on-click="players.choose({p.id})">
      <div class="picture"><module src="modules/face.html" name="person-{p.id}" icon="{p.icon}" initials="{p.initials}"></module></div>
      <div class="person-name">{p.name}</div>
    </div>
  </repeat>
</div>
```

`my/people.css`:

```css
.people {
  position: absolute; left: 0; right: 0; top: 7%; display: flex; flex-wrap: wrap; justify-content: center; gap: 6px;

  .person { position: relative; --icon: 34px; }
  .picture { border: 2px solid #ffffff60; }
  .own .picture { border-color: var(--gold); }
  .marked .picture { border-color: var(--accent); }
  .person-name {
    position: absolute; left: 50%; top: 100%; translate: -50% 4px; padding: 2px 8px; white-space: nowrap; pointer-events: none;
    background-color: #000000c0; border-radius: var(--radius); color: #ffffff; opacity: 0; transition: opacity 120ms;
  }
  .person:hover .person-name { opacity: 1; }
}
```

`screens/courtroom.html`, under `<module src="modules/stage.html"></module>`:

```html
<module src="my/people.html"></module>
```

`modules/face.html` belongs to the theme: it shows a picture, and the first letters of the name while there is none. It
gets the three values that it asks for.

### Example: something that moves

The name over the chatbox comes in from the left whenever somebody else speaks. With another `key`, AsyncAO makes the
element anew, and its animation begins again.

`modules/stage.html`, in place of `<div id="chat-name" class="name" class.sized="{box.name.sized}" if="chat.name">{chat.name}</div>`:

```html
<div id="chat-name" class="name" class.sized="{box.name.sized}" if="chat.name" key="{chat.name}">{chat.name}</div>
```

`my/changes.css`:

```css
@keyframes name-comes { from { opacity: 0; translate: -40px 0; } to { opacity: 1; translate: 0 0; } }

@media (prefers-reduced-motion: no-preference) {
  .stage .chatbox .name { animation: name-comes 220ms ease-out; }
}
```

For a sound at the same moment, put `sound="sfx-blink"` or another sound of the server into the element.

### Example: a night version

A [subtheme](#subthemes) with other colors. Players find it in the settings under **Variant**, and servers can ask for it by
the name of its folder, `night`.

![The courtroom in dark blue, with a darker scene](guide/example-night.png)

`layout.html`, under `<link rel="subtheme" href="subthemes/opendyslexic/" title="OpenDyslexic">`:

```html
<link rel="subtheme" href="subthemes/night/" title="Night">
```

`subthemes/night/subtheme.css`:

```css
screen {
  --inset: #05060a; --drawer: #0a0c14; --panel: #0d101a; --card: #141826; --hover: #1a2032; --raised: #28304a;
  --line: #1c2234; --line-strong: #2e3854;
  --accent: #8f9dff; --accent-light: #b0baff; --chosen: #262e52;
}
.stage .viewport { filter: brightness(0.75) saturate(0.8); }
```

### Example: a whole theme from nothing

Six small files that you can play with: a server list, the characters, the courtroom and the settings. It has no windows, no
evidence and no music list, because [what a theme leaves out is not there](#a-theme-is-whole). Make a folder `tiny` in your
`themes` folder, put these files into it, and choose **Tiny** in the settings.

![The server list of the small theme](guide/example-tiny-servers.png)

![Its courtroom](guide/example-tiny.png)

`layout.html`:

```html
<html>
<head>
<title>Tiny</title>
<meta name="format" content="3">
<meta name="version" content="1.0">
<meta name="author" content="You">
<meta name="description" content="As little as possible.">
<link rel="stylesheet" href="look.css">
</head>
<body>
<module src="servers.html"></module>
<module src="wardrobe.html"></module>
<module src="courtroom.html"></module>
<module src="settings.html"></module>
</body>
</html>
```

`servers.html`: the list `rows` has more than servers in it, so the `if` picks them out.

```html
<screen name="servers">
  <div class="bar">
    <h1>Servers</h1>
    <input id="servers-search" bind="servers.search" placeholder="Search">
    <button on-click="reload">Reload</button>
    <button on-click="open(settings)">Settings</button>
  </div>
  <div class="problem" if="problem.text">{problem.text}</div>
  <div class="page">
    <div if="list.busy">Loading…</div>
    <div class="problem" if="list.error">{list.error}</div>
    <repeat model="rows" as="r">
      <div class="entry" if="r.kind == 'server' && !r.old" on-double-click="join({r.id})">
        <div class="grow">{r.name}</div>
        <div>{r.players}</div>
        <button on-click="join({r.id})">{r.label}</button>
      </div>
    </repeat>
  </div>
</screen>
```

`wardrobe.html`: this screen opens after joining a server.

```html
<screen name="wardrobe">
  <div class="bar">
    <h1>Characters</h1>
    <input id="servers-search" bind="servers.search" placeholder="Search">
    <button if="can.watch" on-click="watch">Spectate</button>
    <button on-click="leave">Leave</button>
  </div>
  <div class="page cards">
    <repeat model="cards" as="c">
      <div lazy="yes" class="card" class.taken="{c.taken}" if="c.kind == 'card'" on-click="use({c.character})">
        <img asset="{c.icon}">
        <div class="card-name">{c.name}</div>
      </div>
    </repeat>
  </div>
</screen>
```

`courtroom.html`: AsyncAO puts the scene into `viewport` and the text into `message`.

```html
<screen name="courtroom">
  <div class="bar">
    <h1>{server}</h1>
    <button on-click="open(wardrobe)">Characters</button>
    <button on-click="open(settings)">Settings</button>
    <button on-click="leave">Leave</button>
  </div>
  <div class="problem" if="server.away">{server.problem} <button on-click="server.reconnect">Try again</button></div>
  <div class="problem" if="notice">{notice} <button on-click="notice.close">OK</button></div>
  <div class="room">
    <div class="scene">
      <div id="viewport" class="viewport"></div>
      <div class="chatbox" if="chat.shown">
        <div class="speaker">{chat.name}</div>
        <div id="message" class="message"></div>
      </div>
    </div>
    <div class="log" stays-at-end="yes">
      <repeat model="log" as="l">
        <div>
          <span class="speaker">{l.name}: </span><span if="!l.message">{l.text}</span>
          <repeat model="log.{l.id}" as="part"><span class="words" style="color: {part.color}">{part.text}</span></repeat>
        </div>
      </repeat>
    </div>
  </div>
  <div class="emotes">
    <repeat model="emotes" as="e">
      <button class.on="{e.on}" on-click="emote({e.id})">{e.name}</button>
    </repeat>
  </div>
  <div class="bar">
    <button class.on="{shouts.objection}" on-click="shouts.choose(objection)">Objection!</button>
    <input id="say" class="grow" bind="say" placeholder="Say something" on-submit="say">
    <button on-click="say">Send</button>
  </div>
</screen>
```

`settings.html`: without this screen, players of the theme could not choose another one.

```html
<screen name="settings">
  <div class="bar"><h1>Settings</h1><button on-click="back">Back</button></div>
  <div class="page">
    <label class="entry"><div class="grow">Theme</div>
      <select bind="theme.name"><repeat model="themes" as="t"><option value="{t.id}">{t.title}</option></repeat></select>
    </label>
    <label class="entry"><div class="grow">Volume</div><input type="range" min="0" max="100" bind="audio.master"></label>
    <label class="entry"><div class="grow">Showname</div><input bind="chat.showname"></label>
  </div>
</screen>
```

`look.css`: here the scene is as large as the window allows, and always 4 by 3.

```css
screen {
  --accent: #ffcf70;
  --chat-green: #7dff9a; --chat-red: #ff7d8c; --chat-orange: #ffae70; --chat-blue: #80c8ff;
  --chat-yellow: #fff27a; --chat-pink: #ff9cf0; --chat-cyan: #8af0f0; --chat-grey: #a8b4c4;
  display: flex; flex-direction: column; height: 100vh; background-color: #1d1a24; color: #e8e4f0;
  font-family: "Segoe UI", "Noto Sans", sans-serif; font-size: 15px;
}
h1 { flex: 1; min-width: 0; font-size: 18px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
button, input, select {
  height: 30px; padding: 0 12px; line-height: 28px; white-space: nowrap; color: #e8e4f0; background-color: #35304a;
  border: 1px solid #4b4566; border-radius: 6px;
}
button:hover, button.on { border-color: var(--accent); }
input[type=range] { width: 160px; height: 4px; padding: 0; color: var(--accent); }
input[type=range]::thumb { width: 14px; height: 14px; border-radius: 7px; background-color: var(--accent); }
options { background-color: #35304a; border: 1px solid #4b4566; }
option { padding: 0 12px; line-height: 28px; }
option:hover { background-color: #4b4566; }

.grow { flex: 1; min-width: 0; }
.bar { display: flex; align-items: center; gap: 8px; flex-shrink: 0; padding: 8px 12px; background-color: #28233a; }
.problem { flex-shrink: 0; padding: 8px 12px; background-color: #5a2630; }
.page { flex: 1; min-height: 0; overflow: auto; padding: 12px; }
.entry { display: flex; align-items: center; gap: 12px; min-height: 42px; margin-bottom: 4px; padding: 6px 12px; background-color: #28233a; border-radius: 6px; }

.cards { display: grid; grid-template-columns: repeat(auto-fill, 90px); gap: 8px; align-content: start; }
.card { height: 90px; text-align: center; background-color: #28233a; border-radius: 6px; overflow: hidden; }
.card:hover { background-color: #35304a; }
.card.taken { opacity: 0.4; }
.card img { width: 60px; height: 60px; }
.card-name { font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

.room { display: flex; flex: 1; min-height: 0; }
.scene { position: relative; height: min(100vh - 146px, 66vw * 3 / 4); aspect-ratio: 4 / 3; background-color: #000000; }
.viewport { position: absolute; left: 0; top: 0; width: 100%; height: 100%; }
.chatbox { position: absolute; left: 0; right: 0; bottom: 0; height: 30%; padding: 8px 14px; background-color: #000000c0; }
.message { height: calc(100% - 22px); overflow: hidden; font-size: 20px; }
.speaker { font-weight: 700; color: var(--accent); }
.log { flex: 1; min-width: 0; overflow: auto; padding: 8px 12px; }
.words { white-space: pre-wrap; }
.emotes { display: flex; gap: 6px; flex-shrink: 0; padding: 6px 12px; overflow: auto; }
```

## Recipes

Shorter ones, for `my/changes.css` or a style sheet of your own.

### Your own font

The font is yours to bring: put its file into `fonts/`, here as `Court.ttf`.

```css
@font-face { font-family: "Court"; src: url("../fonts/Court.ttf"); }
screen { font-family: "Court", "Inter"; }
```

In a theme that has the `styles/tokens.css` of the default one, `screen { --font: "Court"; }` does the same. A subtheme can
have another font, as `subthemes/opendyslexic/` does. Chatboxes that characters bring name their own fonts.

### A chatbox from a picture

`border-image` keeps the corners as they are and stretches what is between them. The numbers are pixels of the picture.
The picture is yours to make: put it into `images/`, here as `chatbox.png`.

```css
.courtroom-screen .chatbox {
  background: none; border: 24px solid transparent; border-top-width: 24px;
  border-image: url("../images/chatbox.png") 24 fill / 24px / 0 stretch;
}
```

### A button that shows only under the mouse

```css
.tools { opacity: 0; transition: opacity 120ms; }
.row:hover .tools { opacity: 1; }
```

## Screens, values and actions

The file in the default theme that shows a value or uses an action is the best example of it. The default theme is inside the
program; to see its files, choose **Default** in the settings and click **Copy this theme**. A name that AsyncAO does
not know does nothing, and the log says so.

Every screen can use:

| Name | |
|---|---|
| action `open(…)` | Goes to a screen: `servers`, `settings`, `logs`, `about`; `wardrobe` and `courtroom` while on a server; `demo` while one plays |
| action `back` | To the courtroom, or to the server list while on no server |
| action `leave` | Leaves the server in front |
| list `servers.open` | The servers the player is on: `id`, `name`, `character`, `on` (in front), `away` (tries to connect again), `lost`, `unread` (number of new messages), `added` (another player on the connection of the one before it) |
| `servers.any` | On while there is one |
| actions `server(id)`, `server.leave(id)` | Brings one to the front, or leaves it |
| `server.players.can`, `server.players.waiting`, `server.players.problem`; action `server.add-player` | The server in front takes several players from one connection; it has not answered yet; why it did not take one, for a few seconds |
| `server.leaving`, `server.leaving.too`; actions `server.leave.sure`, `server.leave.cancel` | The server that the player is about to leave, and the characters they have there that would leave as well. Without `server.leave.sure` on a screen nobody is asked |
| `server.away`, `server.problem`; action `server.reconnect` | The connection to the server in front is lost and the program tries to get another one, and why it was lost; tries at once |
| action `sizes.reset` | Every size that was pulled goes back |
| action `about.open(address)` | Opens a page in the browser: one of the links of the screen `about`, or one that is written out in the theme. The player is asked before one of the theme opens |

### servers

The list of servers. Everything in it is an entry of one list, `rows`, so that headings, servers and forms can stand
between each other.

| List | Entries |
|---|---|
| `rows` | `kind` says what the entry is: `saved-head`, `public-head`, `visited-head`, `old-head`, `loading-head`, `server`, `tools`, `address`, `edit`, `loading`, `failed`, `no-match`, `hidden`. All have `first` and `last` (of their group). Headings have `after`. A server has `id`, `element` (for an `id=`), `name`, `about`, `players`, `busy`, `secure`, `plain`, `old`, `saved`, `marked`, `open`, `address`, `security`, `visit`, `editable`, `joining` and `label` (for its button) |
| `words` | The text of the marked server: `text`, `link` (an address), `starts` (begins a line) |

| Values | |
|---|---|
| `list.count`, `list.busy`, `list.error` | How many servers; loading; why not loaded |
| `list.old`, `list.showsold` (bind) | Text for the incompatible servers, and whether they show |
| `servers.search` (bind) | The search |
| `last.name` | The last server, while it can be joined again |
| `problem.text`, `problem.again` | Why the connection ended, and whether joining again makes sense |
| `address.text`, `address.name`, `address.secure` (bind), `address.wrong`, `address.label` | Connecting by address |
| `edit.text`, `edit.name`, `edit.secure` (bind), `edit.wrong` | Changing a saved server |
| `saved.any` | There are saved servers |
| `hint`, `hint.isnote` | Help, or what has just happened |

| Actions | |
|---|---|
| `press(id)`, `join(id)`, `star(id)`, `edit(id)` | Mark, join, save, change a server |
| `join-marked`, `join-last`, `join-again` | |
| `reload`, `servers.search.clear`, `show-old`, `problem-close` | |
| `address-open`, `address-join`, `address-save`, `address-close` | |
| `edit-save`, `edit-cancel`, `edit-remove` | |
| `export`, `import` | The saved servers as text |
| `browse(address)`, `fanat` | Opens the `link` of one of the `words` in the browser, after a question; Phone Fanat |

### courtroom

Elements with these ids are filled by AsyncAO. The CSS says where they are and how large, and gives the text its font
and color:

| `id` | |
|---|---|
| `viewport` | The scene. It should be 4 by 3: `aspect-ratio: 4 / 3` |
| `message` | The text of the message, while it is written letter by letter |
| `clock-0` … `clock-4` | The time on the clocks of the server |
| `announcement-picture`, `testimony-picture` | Pictures of the server for *Witness testimony* and the like |

| Values | |
|---|---|
| `server`, `character`, `playing` | The name of the server, the player's character; on while they have one |
| `say` (bind), action `say` | What the player writes; sends it |
| `showname` (bind), `showname.usual`, `shownames` | The name over the message; the usual one; whether the server allows it |
| `preanimation` (bind) | |
| `immediate` (bind), `immediate.can`, `immediate.off` | The text appears while the preanimation plays; whether the server knows that; there is no preanimation to play |
| `additive` (bind), `additive.can` | The text goes on after that of the player's last message; whether the server knows that |
| `color`, `color.<name>`, `color.open`, `color.selected`; actions `color.pick(name)`, `color.list`, `color.next`, `color.previous` | The color of the text: `white` for the usual one, `green`, `red`, `orange`, `blue`, `yellow`, `pink`, `cyan`, `grey`. While words are selected, picking one colors only them |
| list `say.colors`: `length`, `color` | The colors of what is written so far, for `colors` of the field |
| `marks.shown` | Words are selected in `say`, and the popup for them was not closed |
| `marks.bold`, `marks.italic`, `marks.shake`, `marks.flash`, `marks.pause`; actions with the same names | What the selected words have; gives it to them, or takes it back. Shaking, flashing and waiting happen right before the words, or at the cursor while nothing is selected. Only AsyncAO shows bold and italic |
| `marks.slower`, `marks.faster`; actions with the same names | By how many steps the selected words are slower or faster, up to 3; one step more. The two undo each other |
| action `marks.line` | A new line at the cursor |
| `marks.color`, `marks.color.<name>`, `marks.color.open`; actions `marks.color(name)`, `marks.color.list` | The color of the selected words, with the names of `color`; `white` takes it back |
| `marks.letters`, `marks.letters.<name>`, `marks.letters.open`; actions `marks.letters(name)`, `marks.letters.list` | The letter effect of the selected words; the name is `none` without one, and `marks.letters()` takes it back. Offer it only `if="look.known"` |
| `marks.here.open`; actions `marks.here`, `marks.here.list` | For the `on-right-click` of the field: shows the popup again while words are selected, and opens another menu at the cursor while none are. The second action closes that menu |
| `marks.more.open`; action `marks.more.list` | For a menu of what can happen at the cursor |
| list `hotkeys.buttons`: `id`, `name`, `key`, `left`, `top`, `placed`; `hotkeys.buttons.any`; action `hotkey.run(id)` | Hotkeys that the player has given a name, as buttons. `left` and `top` are where they belong, in percent, and `placed` says that the player has put it there with `move="{b.id}"` |
| `muted` | The server takes nothing from the player |
| `notice`; action `notice.close` | What the server has to tell the player; closing it brings the next one |
| `clock.0` … `clock.4`, `clock.0.running` …, `clocks.any` | Which clocks the server shows, and which of them run |
| list `emotes`: `id`, `name`, `icon`, `icon.on`, `on`; actions `emote(id)`, `emote.next`, `emote.previous` | |
| `emote.preview`, `emote.preview.name`, `emote.preview.missing` | The player looks at an emote, with the mouse or because it is held, and `emote.preview.name` is its name. For the mouse, its button needs `preview="{e.id}"`. The character appears in the element with the id `emote-preview`. Where the element is shown all the time, it has the chosen emote while the player looks at none |
| `emote.preview.held`; actions `emote.hold(id)`, `emote.preview.close` | The preview of this emote stays, for example after a right click, until it is closed. It changes to the emote that the player chooses. |
| `emote.preview.preanimation`, `.idle`, `.talking`, `.after`; `emote.preview.can.preanimation`, `.idle`, `.talking`, `.after`; action `emote.preview.play(name)` | Which picture of the held emote plays: before the text, without it, during it or after it; and which of them the emote has |
| `chat.shown`, `chat.name`, `chat.finished` | The chatbox: there is a message, whose, and all of it is there |
| `box` | The picture of the chatbox that the speaker's character brings, for `asset`; empty for the theme's own |
| `box.left`, `.top`, `.width`, `.height`; `box.name.left` … and `box.text.left` … | Where it belongs on the scene, and the name and the text in it: numbers, in percent |
| `box.name.size`, `.sized`, `.color`, `.weight`, `.font` and the same for `box.text`; `box.name.align`, `box.name.outline` | How its letters look. The size is in percent of the height of the scene. `.sized` is off when the chatbox does not say one, so that yours can stay. `box.text.placed`: it says where the text belongs |
| `box.green`, `.red`, `.orange`, `.blue`, `.yellow`, `.pink`, `.cyan`, `.grey` | Its colours for `--chat-green` and so on; `inherit` for those of the theme |
| `chat.shaking` | The scene shakes. The program moves the pictures; the chatbox is yours |
| `flash` | A flash that nobody has a picture for. It is a number that counts up: use it as `key` so that it starts again |
| `effect`; element `effect` | There is an effect that belongs before the chatbox; the program shows it in the element with this id |
| `sticker`; element `sticker` | The speaker's character has a picture to lie over the chatbox; the program shows it in the element with this id |
| `comment`, `comment.name`, `comment.shown`, `comment.again`, `comment.left`; elements `comment-picture`, `comment-message` | A member of a pair group comments while another one speaks: a number for each of them, so use it as `key`; whose comment it is; there is something to read; they have commented before; it belongs on the left, as the speaker stands on the right. The program shows the character and the text in the elements with these ids |
| `shown.evidence`, `shown.name`, `shown.picture`, `shown.left`, `shown.again`; action `evidence.open` | The evidence shown with a message, on which side, and whether it has shown before. The action opens it in the court record |
| `judge` | The player may use the controls of a judge |
| `invitation`, `invitation.group`, `invitation.members`, `invitation.commentary`, `invitation.seconds`; actions `pair.accept`, `pair.decline` | Who invites the player to a pair group; the name of the group, which can be empty; how many are in it; the player would comment from the corner; how long the invitation can still be answered |

**Panels.** The panels are those that `layout.html` names. In the default theme they are `log`, `ooc`, `areas`, `players`,
`evidence`, `music`, `sound`, `pairing`, `style`, `commands`, `server` and `emote`.

| Name | |
|---|---|
| `panel`, and `panel.<name>` | Which tab is in front |
| `window.<name>`, `over.<name>`, `closed.<name>` | Where the panel is |
| `dragged`, `dragged.<name>`, `dropping.<name>` | The mouse holds it; it would be dropped here |
| actions `panel(name)`, `window(name)`, `over(name)` | Choose the tab; open and close the window; lay over the scene and take away |

**Court.**

| Name | |
|---|---|
| `health.defense`, `health.prosecution` | From 0 to 100, for a width in `%` |
| `health.defense.known`, `health.defense.empty`, `health.defense.lost`, `health.defense.gained`, `health.defense.change` | Told by the server; at 0; the part just lost or won; a new number with each change. The same for `health.prosecution.known`, `health.prosecution.empty`, `health.prosecution.lost`, `health.prosecution.gained`, `health.prosecution.change` |
| `testimony`, `testimony.picture` | One is being recorded; the server has a picture for that |
| `announced`, `announced.<what>`, `announced.picture`, `announced.sound` | What is announced now: `testimony`, `examination`, `guilty`, `notguilty` |
| actions `judge.testimony`, `judge.examination`, `judge.guilty`, `judge.notguilty`, `judge.defense(1)`, `judge.prosecution(-1)` | |

**Shouts and position.**

| Name | |
|---|---|
| `shouts.holdit`, `shouts.objection`, `shouts.takethat`, `shouts.custom` | The one that goes with the next message |
| `shouts.name`, `shouts.any`, `shouts.several`, `shouts.off`, `shouts.open` | The custom one; there is one; several; none can be used; the list is open |
| list `shouts.list`: `id`, `name`, `on`; actions `shouts.choose(name)`, `shouts.pick(id)`, `shouts.list` | |
| `effects.flash`, `effects.shake`, `effects.slide` (bind), `effects.can.shake`, `effects.can.slide` | What the next message does to the scene, and whether the server takes it |
| list `effects.list`: `id`, `name`, `on`; `effects.chosen`, `effects.any`, `effects.off`, `effects.open`; actions `effects.list`, `effects.pick(id)`, `effects.next`, `effects.previous` | Effects of the character and the server |
| `sounds.changed`, `sounds.usual`, `sounds.chosen`, `sounds.silenced`, `sounds.off`, `sounds.open`; actions `sounds.list`, `sounds.usual`, `sounds.silent`, `sounds.pick(sound)`, `sounds.next`, `sounds.previous`, `sounds.play(sound)` | The sound of the player's messages: another one than the emote's, its title, or none. `sounds.play` is only for the player to hear |
| list `sounds.list`: `id`, `sound`, `title`, `on` | Those of the character and the server, while the menu is open |
| `sounds.search` (bind); actions `sounds.search.clear`, `sounds.pick-text`, `sounds.play-text` | Searches the list, and can be the name of any other sound. |
| `sounds.always` (bind) | The chosen sound also plays without a preanimation |
| `position`, `position.usual`, `position.changed`, `position.any`, `position.off`, `position.open`, `position.searching` | |
| list `position.list`: `name`, `picture`, `on`; actions `position.list`, `position.pick(name)`, `position.next`, `position.previous` | |

**Log and out-of-character chat.**

| Name | |
|---|---|
| `log.search` (bind), `log.filter` (bind), `log.unfound`; action `log.search.clear` | What the log shows. The filter is empty, `messages`, `songs`, `evidence`, `called`, `own` or the name of a text color, such as `green` |
| `log.reversed` | The newest line comes first, in this log and in `ooc` |
| list `log`: `id`, `name`, `time` (empty unless the player wants it), `own`, `waiting`, `called`, `message`, `text`, `shout`, `song`, `silence`, `evidence` | One entry for each thing that has happened; `called` when one of the player's call words is in it |
| list `log.<id>`: `text`, `color`, `bold`, `italic`, `link`; action `link.open(address)` | The parts of its message; those of a web address have `link`, and only these can be opened, after a question |
| list `ooc`: `id`, `name`, `time`, `server`; list `ooc.<id>`: `text`, `link` | |
| `ooc.name`, `ooc.text` (bind); actions `ooc-say`, `link.open(address)` | |
| list `ooc.hints`: `id`, `text`, `detail`, `on`; `ooc.hints.any`; action `ooc.hint.take(id)` | What can follow in the command that is being written in the field `ooc-text`. Up, Down and Tab choose one; give each the id `ooc-hint-{h.id}` so that the list scrolls to it |
| list `ooc.usages`: `text`, `detail`; `ooc.usages.any` | How that command is used |

**Commands.** Only some servers list theirs.

| Name | |
|---|---|
| `commands.any`, `commands.unfound`, `commands.unstarred`, `commands.search` (bind); action `commands.search.clear` | Whether there are any; nothing matches the search; the favorites are empty |
| list `commands.groups`: `id`, `title`, `icon`, `color`, `section`, `favorites`, `count`, `on`; action `commands.group(id)` | The first one with a `section` begins it. `icon` is the server's name for the picture, such as `hammer`; give it the class `icon-any` too, which is for names that the theme does not know. `color` is 1 to 6 and the same in a section, 0 for the favorites |
| list `commands`: `id`, `description`, `star`, `ready`, `on`, `first`, `last`, `group`, `icon`, `color`, `favorites`, `count`; actions `command.open(id)`, `command.star(id)`, `command.run(id)` | Those of the group, or all that match the search. The `first` of each group has what its heading shows, from `group` to `count`. A `ready` one needs nothing filled in |
| list `command.forms`: `id`, `usage`, `on`; action `command.form(id)` | The ways to use the open command, when there are several |
| list `command.arguments`: `id`, `name`, `description`, `usual`, `optional`, `secret`, `picked`; `command.value.<id>` (bind) | What it needs. A `picked` one has no field, only values. The field `command-value-0` gets the keyboard |
| list `command.values.<id>`: `id`, `place`, `text`, `detail`, `on`; action `command.pick(place)` | Values for one of them |
| `command.aliases`, `command.line`, `command.missing`; actions `command.run`, `command.reset` | Its other names, the line it makes (bind, for an `<input readonly="yes">`), and what is still needed |
| `command.sent`, `command.sent.line` (bind, readonly), list `command.answers`: `text` | Whether a line ran, which one, and what the server has said since |

**Server settings.** Those of the server and of the area, on servers that send them.

| Name | |
|---|---|
| `server.settings.any`, `server.settings.unfound`, `server.settings.nameless`, `server.settings.search` (bind); action `server.settings.search.clear` | Whether there are any that the player may see; nothing matches the search; the player has no OOC name, which every change needs |
| list `server.settings.groups`: `id`, `title`, `page`, `icon`, `color`, `count`, `on`; action `server.settings.group(id)` | The first group of each page has its `page`. `icon` and `color` are like those of the commands |
| list `server.settings`: `id`, `name`, `title`, `description`, `kind`, `refusal`, `restart`, `secret`, `set`, `clearable`, `first`, `last`, `group`, `page`, `icon`, `color` | Those of the group, or all that match the search. `kind` is `switch`, `choice`, `text`, `long`, `color`, `list` or `table`. With a `refusal` the player cannot change it. A `secret` has no value, only `set` |
| the same list: `draft`, `problem`, `saved`, `answer`, `shade` | It is written but not saved; what is wrong with it; the server has just saved it; why the server has not. `shade` is the color of a `color` |
| `server.setting.value.<id>` (bind); action `server.setting.clear(id)` | A `switch` and a `choice` count at once, the others wait to be saved |
| list `server.setting.choices.<id>`: `id`, `title` | For a `choice` |
| list `server.setting.rows.<id>`: `id`, `head`; list `server.setting.cells.<id>.<row>`: `text` | For a `table`, which is only to look at |
| `server.settings.drafts`, `server.settings.wrong`; actions `server.settings.save`, `server.settings.undo` | How many are written and not saved; one of them cannot be saved |

**Areas and players.**

| Name | |
|---|---|
| list `areas`: `id`, `name`, `players`, `status`, `status.class`, `manager`, `lock`, `lock.class`; action `areas.go(id)` | |
| `areas.search` (bind), `areas.none`, `areas.unfound`; action `areas.search.clear` | |
| list `players`: `id`, `name`, `character`, `ooc`, `area`, `icon`, `initials`, `ipid`, `own`, `on`; action `players.choose(id)` | |
| `players.total` | How many players are on the whole server, for example `<div if="players.total">{players.total} online</div>`. Empty when the server does not say it. The default theme does not show it |
| `players.count`, `players.none`, `players.unfound`, `players.search` (bind); action `players.search.clear` | |
| list `players`: `invitable`; action `pair.invite(id)` | Whether the chosen player can be invited to a pair group |
| list `players`: `mutable`, `muted`; action `players.mute` | Whether the chosen player has a character to mute, and is muted. Their messages do not show then |
| list `players.muted`: `id`, `name`; `players.muted.any`; action `players.unmute(id)` | The muted characters |
| `players.mute.name` (bind), `players.mute.unknown`; action `players.mute.add` | Muting a character by its name, for servers that do not tell who is there |
| `players.moderator`, `players.task`, `players.reporting`, `players.kicking`, `players.banning` | What the player may do, and is about to do |
| `players.reason`, `players.length`, `players.unit`, `players.forever` (bind) | The form for it |
| `players.reason.long`, `players.length.wrong`, `players.unready`, `players.sure`, `players.sure.reason`, `players.sure.forever` | What is wrong with the form; the last question before it is sent |
| `players.calling`, `players.calling.reason` | The player is about to call a moderator; the server wants to know why |
| `login.can`, `login.open`, `login.named`; actions `login`, `login.send`, `login.cancel` | The player can log in, as a moderator or to an account; the window for it is open; the server wants a username too |
| `login.username`, `login.password`, `login.remember`, `login.automatic` (bind), `login.unready` | What the player types and ticks, and that something is missing. A remembered login can be used without asking when the player joins |
| `login.refused`, `login.unencrypted`, `login.forgotten` | The server has refused the last login; the connection is not encrypted; a remembered password is gone when the program quits |
| `login.unsupported` | The program does not know how to log in on this server. Its commands may still work |
| actions `players.call`, `players.report`, `players.kick`, `players.ban`, `players.send`, `players.cancel` | |

**Music and sound.**

| Name | |
|---|---|
| list `music`: `id`, `name`, `heading`, `open`, `on`, `favorite`; actions `music.play(id)`, `music.folder(id)`, `music.favorite(id)` | `favorites` marks the heading of the favorites, which has no `name` |
| `music.song`, `music.by`, `music.loading`, `music.missing`, `music.none`, `music.unfound` | |
| `music.search`, `music.fadein`, `music.fadeout`, `music.sync`, `music.once` (bind) | |
| actions `music.stop`, `music.any`, `music.open`, `music.close`, `music.search.clear`, `music.submit` | `music.any` plays one of the songs listed right now. Open and close mean all folders |
| `audio.master`, `audio.music`, `audio.sounds`, `audio.blips`, `audio.background` (bind) | From 0 to 100. The first one is for everything, on top of the others, and the last one is what is left of all that while the player does something else |

**Evidence.**

| Name | |
|---|---|
| list `evidence`: `id`, `name`, `picture`, `on`; action `evidence.choose(id)` | |
| `evidence.chosen`, `evidence.name`, `evidence.description`, `evidence.picture`, `evidence.shown`, `evidence.new` | The one in front |
| `evidence.search` (bind), `evidence.search.clear` (action), `evidence.searching`, `evidence.none`, `evidence.playing`, `evidence.own`, `evidence.area` | The player's own collection, or that of the area |
| `evidence.open`, `evidence.modified`, `evidence.changed`, `evidence.copied`, `evidence.asks` | The form is open, has changes, somebody else has changed the piece, it was copied, it asks before it closes |
| `evidence.draft.name`, `evidence.draft.description`, `evidence.draft.image` (bind) | The form |
| `evidence.presented` | Goes with the next message |
| list `evidence.pictures`: `name`, `picture`, `own`, `on`; `evidence.picking`, `evidence.pictures.any`, `evidence.pictures.count`, `evidence.unpicked` | Choosing a picture |
| list `evidence.files`: `name`, `on`; `evidence.file` (bind), `evidence.file.known`, `evidence.file.failed`, `evidence.files.any` | Saved collections |
| actions `evidence.examine(id)`, `evidence.present`, `evidence.show(own)`, `evidence.close` | `preview="{e.id}"` shows a piece while the mouse is on it |
| actions `evidence.add`, `evidence.save`, `evidence.discard`, `evidence.keep-writing`, `evidence.newer`, `evidence.delete`, `evidence.copy` | |
| actions `evidence.pictures`, `evidence.pictures.pick(name)` | |
| actions `evidence.files`, `evidence.files.load(name)`, `evidence.files.save`, `evidence.files.folder` | |

**Pairing.**

| Name | |
|---|---|
| list `pairing`: `id`, `name`, `icon`, `initials`, `own`, `on`; action `pairing.choose(id)` | The characters of the server, or on servers with pair groups the players in the area who can be invited |
| `pairing.players`, `pairing.alone` | The list has players; nobody else can be invited |
| `pairing.partner`, `pairing.partners`, `pairing.self`, `pairing.none`, `pairing.unfound`, `pairing.search` (bind) | |
| `pairing.x`, `pairing.y`, `pairing.flipped` (bind), `pairing.offsets`, `pairing.vertical`, `pairing.flip`, `pairing.place` | Where the player stands, and what the server allows |
| `pairing.x.locked`, `pairing.y.locked`; actions `pairing.lock(x)`, `pairing.lock(y)` | Whether the player has locked how far they are to the side, or up |
| `pairing.order`, `pairing.front`, `pairing.behind` | |
| actions `pairing.order(front)`, `pairing.center`, `pairing.stop`, `pairing.search.clear` | |

On servers with pair groups, a pair is a group of two. The admin of a group decides about it.

| Name | |
|---|---|
| `group.can`, `group.any`, `group.more`, `group.admin` | The server has groups; the player is in one; it has more than two players; they are its admin |
| `group.name`; `pair.name` (bind), `pair.name.changed`; action `pair.rename` | The name of the group, which can be empty; what its admin types, or anybody for the next group that they start, and whether that is another name; gives the group that name. The first invitation takes it along |
| list `group`: `id`, `name`, `own`, `admin`, `focus`, `invited`, `first`, `last` | The members, the nearest first. `focus` has the stage while the others comment; one who is `invited` has not answered yet |
| `group.together`, `group.follow`, `group.commentary`, `group.wide`; `group.can.follow`, `group.can.commentary`, `group.can.wide`; action `pair.layout(name)` | How the group is shown, and which other ways the server has |
| actions `pair.focus(id)`, `pair.up(id)`, `pair.down(id)`, `pair.remove(id)`, `pair.leave` | |

The element with the id `pairing-preview` shows the player and their partner on the stage. Put one with the id
`pairing-place` over it, of the same size, and the player can be pulled to another place there or moved with the arrow keys.

**Style** is how the player's own character and letters look to others. The elements with the ids `style-preview` and
`style-path` are filled by AsyncAO.

| Name | |
|---|---|
| `look.scale`, `look.rotate`, `look.opacity`, `look.brightness`, `look.mirror`, `look.shadow` (bind) | |
| `look.motion`, `look.wobble`, `look.spin`, `look.filter`, `look.rainbow`, `look.glow`, `look.paint` (bind), `look.painted` | |
| `look.tint.hue`, `look.split`, `look.split.from`, `look.split.hue`, `look.glitch` (bind) | |
| `look.tint.<color>`, `look.outline.<color>`, `look.split.color.<color>`, `look.glitch-colors.<colors>` | The chosen color, written like `ff4646`, or `none` |
| actions `look.tint(color)`, `look.outline(color)`, `look.split.color(color)`, `look.glitch-colors(colors)` | |
| `look.letters`, `look.words` (bind), `look.selected`, `look.words.any`; list `look.words`: `id`, `effect`, with the words in `look.word.<id>` (bind, readonly); action `look.words.remove(id)` | Effects of the letters: of all, and of the selected words. `look.selected` is on while there are some |
| list `look.path`: `x`, `y`, `length`, `angle`; action `look.path.clear` | The way the character moves |
| `look.usual`, `look.known`; action `look.reset` | Nothing is changed; the server passes styles on |

### panel

A panel in a window of its own. It has all the values and actions of the courtroom, and `panel.<name>` is on for the one
it shows. Without this screen, panels cannot leave the courtroom.

### wardrobe

| Name | |
|---|---|
| list `cards`: `id`, `element`, `name`, `real`, `character`, `icon`, `initials`, `kind`, `badge`, `count`, `folders`, `color`, `selected`, `starred`, `saved`, `taken`, `worn`; actions `press(id)`, `use(id)`, `star(id)` | The characters. `press` selects one, and plays it when it is a free one of the server; `use` plays or wears it, which is what a double click is for |
| list `drawer`: `kind`, `id`, `element`, `name`, `icon`, `color`, `count`, `row`, `open`, `own`, `here`, `filled`, `with`; action `drawer(row)` | The folders on the left. `kind` is `head`, `row`, `look`, `delete`, `new` or `create`; the action opens a row |
| list `sorts`: `id`, `name`, `on`, `reversed`; action `sort(id)` | |
| `wardrobe.search` (bind), `source`, `count`, `empty`, `hint`, `note`, `shows.taken` (bind); action `wardrobe.search.clear` | |
| `as.grid`, `as.list`; action `layout(grid)` | |
| `selected.name`, `selected.character`, `selected.real`; list `actions`: `id`, `name`, `main`, `risky`; action `do(id)` | What can be done with the selected character |
| `bar`; actions `bar-close`, `remove` | What the bar asks for: `nickname` or `remove` |
| `nickname` (bind), `nickname.has`; actions `nickname-save`, `nickname-clear` | |
| `menu`, `menu.empty`; list `choices`: `id`, `name`, `icon`, `color`; `in-folder.<id>` (bind) | In which folders it is |
| `you.shown`, `you.name`, `you.text`, `you.icon`, `you.initials`, `you.worn`, `entered`, `can.watch`; actions `take-off`, `watch` | The player |
| `folder.name` (bind), `folder.problem`; lists `icons`, `colors`: `id`, `on`; actions `folder-new`, `folder-save`, `folder-cancel`, `folder-look(id)`, `folder-icon(id)`, `folder-color(id)`, `folder-delete(id)`, `folder-delete-all`, `folder-delete-keep` | |
| `add`, `add.text`, `add.folder` (bind), `add.fresh`, `add.label`, `add.import`; list `names`: `id`, `about`, `icon`, `saved`, with the name in `add.name.<id>` (bind, readonly); list `targets`: `id`, `name`; actions `add-open`, `add-save`, `add-close` | Adding characters |

### settings

The settings are in parts that your theme names itself: `settings.tab(sound)` opens one, `settings.tab` says which is
open, and `settings.tab.sound` is on for that one. The first one a player sees is `general`.

| Name | |
|---|---|
| `theme.name`, `theme.subtheme` (bind); list `themes`: `id`, `title`, `problem`; list `theme.subthemes`: `id`, `title` | |
| `theme.author`, `theme.version`, `theme.license`, `theme.description`, `theme.subthemes.any`; actions `theme.copy`, `theme.folder` | |
| `theme.locked` (bind) | Whether the player has locked the layout of this theme: `resize=` and `drag=` do nothing then, and a `resize=` element is `:disabled` |
| `theme.font` | The font that the theme and its variant write in; of several names, the first that the computer or the theme has |
| `audio.master`, `audio.music`, `audio.sounds`, `audio.blips`, `audio.background` (bind) | |
| `audio.device` (bind), `audio.device.missing`; list `audio.devices`: `id`, `name` | What plays the sound; empty for the system's own. The chosen one can be missing |
| `text.interfaceSize` (bind) | The size of everything in percent, from 75 to 200 |
| `settings.search` (bind); action `settings.search.clear` | What the player looks for. No part of the settings is on meanwhile |
| list `hotkeys`: `id`, `key`, `waiting`, `refused`, `placed`; `hotkey.<id>.name` (bind); `hotkeys.any`; actions `hotkey.add`, `hotkey.change(id)`, `hotkey.remove(id)`, `hotkey.first-place(id)` | The keys that the player has given something to do. While one is waiting, the next key becomes its key; one that is needed for writing is refused. With a name, it has a button in the courtroom; `placed` when the player has moved that, and `hotkey.first-place` takes this back |
| list `hotkey.<id>`: `id`, `place`, `number`, `first`, `hint`; `hotkey.<id>.<step>.do`, `hotkey.<id>.<step>.text` (bind); actions `hotkey.step.add(id)`, `hotkey.step.remove(place)`, `hotkey.step.up(place)` | What one does, step by step. With a `hint`, the step needs a text |
| list `hotkey.actions`: `id`, `title` | What a step can do. This comes from the program and is the same in every theme |
| `chat.showname`, `chat.oocName` (bind) | The names that the player goes by |
| `media.useFolders`, `media.usePackages`, `media.useWeb` (bind) | Where pictures and sounds may come from |
| list `media.folders`: `id`, `path`, `missing`; `media.folders.none`, `media.folder` (bind), `media.folder.unusable`; actions `media.folder.add`, `media.folder.remove(id)`, `media.folder.browse` | The player's folders; the path that is typed in. With `media.folder.browsable`, the system has a dialog for it |
| `media.hosts.server` (bind), list `media.hosts.servers`: `id`, `title`; list `media.hosts`: `id`, `address`, `first`; actions `media.host.up(id)`, `media.host.remove(id)` | More addresses for the files of a server; empty while no server is known |
| `media.host` (bind), `media.host.unusable`, `media.host.problem`; action `media.host.add` | The address that is typed in. The problem is empty, `address`, `known` or `full` |
| `chat.shakes`, `chat.effects`, `chat.frameEffects`, `chat.slides` (bind) | Whether the scene shakes, flashes and shows effects; effects on single frames; slides |
| `alerts.words`, `alerts.wordSound` (bind) | Words that call the player, with commas between them, and their sound |
| `alerts.notifications` (bind) | Whether calls also show on the desktop |
| `alerts.moderatorCalls`, `alerts.moderatorCallSound` (bind) | Whether a call for a moderator does so too, and its sound |
| `chat.objectionStopsMusic` (bind) | Whether the player's own "Objection!" stops the music |
| `chat.ownChatboxes` (bind) | Whether the chatboxes that characters bring show |
| `chat.stickers` (bind) | Whether the pictures that characters have over the chatbox show |
| `chat.comments`, `chat.groupsAsCommentary` (bind) | Whether comments of pair groups show on the scene or only in the log; whether every group is shown as commentary |
| `chat.scaling` (bind) | How pictures are made larger that do not say it: empty to go by their size, `smooth`, or `pixel` |
| `chat.soundWithoutPreanimation`, `chat.keepsSound` (bind) | The sound that the player chose for their messages also plays without a preanimation, and stays for the next ones |
| `chat.emotePreview` (bind) | Whether the emote under the mouse is shown large |
| `chat.commandHints` (bind) | Whether there is help while a command is written in the OOC chat |
| `chat.shownames` (bind) | Whether the names that others have chosen show |
| `chat.letterTime`, `chat.textStay` (bind) | Milliseconds for one letter, and before the next message |
| `audio.lettersPerBlip`, `audio.blipsOnSpaces` (bind) | How often blips are heard |
| `chat.styles` (bind) | Off: the styles that others give their characters and letters (MEX) do not show |
| `log.length`, `log.times`, `log.timeFormat`, `log.newestFirst`, `log.saves`, `log.savesDemos` (bind) | The logs of both chats, and whether visits are recorded as demos |
| list `accounts`: `id`, `name`, `address`, `automatic`, `unencrypted`, `forgotten`, `changing`; `accounts.none`, `accounts.automatic.<id>` (bind); actions `accounts.change(id)`, `accounts.forget(id)` | The servers with a remembered login; whether the program logs in there by itself |
| `accounts.method`, `accounts.username`, `accounts.password` (bind), `accounts.unready`; actions `accounts.save`, `accounts.cancel` | The login of the server that is `changing`, and that something is missing. The `method` is `password`, or `basic` for a username and a password; saving with `password` drops the username |
| `accounts.proxy`; action `accounts.proxy.forget` | There is a password for the proxy |
| `network.reconnects` (bind) | Whether a lost connection is made again |
| `network.proxy.mode` (`System`, `Direct`, `Manual`), `network.proxy.address`, `network.proxy.user`, `network.proxy.password`, `network.proxy.bypass` (bind) | |
| `network.proxy.problem`, `network.proxy.password.forgotten` | |
| `servers.listAddress` (bind), `servers.listAddress.wrong` | Another master server for the public list; what is typed is no web address |
| `discord.presence`, `discord.server`, `discord.character`, `discord.showname`, `discord.area` (bind) | Whether the player's Discord profile shows that they play, and what of it |
| `updates.check`, `updates.prereleases` (bind) | |
| `update.version`, `update.kind`, `update.prerelease`, `update.development`, `update.checking`, `update.check.label`, `update.status`, `update.status.failed`; action `update.check` | |
| `update.offer`, `update.offer.version`, `update.offer.kind`, `update.offer.prerelease`; action `update.open` | There is a new version |

### update

*What's new*, over any other screen. Without it, players of your theme do not hear of new versions by themselves.

| Name | |
|---|---|
| `update.title`; list `update.notes`: `text`, `heading`, `item`, `plain` | |
| `update.running`, `update.percent`, `update.line`, `update.line.failed`, `update.page` | |
| `update.install.label`, `update.later.label`; actions `update.install`, `update.later`, `update.page` | |

### logs

The servers with the visits to them, and what was said there, from the files in the folder `logs`.

| Name | |
|---|---|
| list `logs.servers`: `id`, `name`, `last` (visit), `visits` (how many), `on`; action `logs.server(id)` | Opens a server, or closes it again |
| list `logs.visits`: `id`, `name`, `on`, `demo` (it was recorded); action `logs.visit(id)` | The visits to the open server, the newest first |
| `logs.open`, `logs.title`; action `logs.close` | Something was chosen or searched for, so there are lines; whose they are |
| list `logs.lines`: `id`, `text`, `server`, `ooc`; action `logs.copy(id)` | Up to 300 lines, one page of them |
| `logs.page`, `logs.pages`, `logs.page.first`, `logs.page.last`; actions `logs.page.previous`, `logs.page.next` | |
| `logs.search` (bind); action `logs.search.clear` | |
| `logs.reading`, `logs.count`, `logs.none`, `logs.unfound`, `logs.cut` | `cut` when there was too much to read all of it |
| action `logs.folder` | Shows the files |
| action `logs.demo.play(id)` | Plays a visit that was recorded on the screen `demo` |
| `logs.demo.browsable`; action `logs.demo.open` | The system can ask for a file; plays any `.demo` file, also those of AO2-Client |

### demo

Plays a recorded visit. The scene is the one of the courtroom: `modules/stage.html` shows it on both screens, with the
values `chat.*`, `box`, `sticker`, `comment.*`, `effect`, `flash`, `shown.*`, `health.*`, `testimony`, `announced.*` and
`clock.*` of
[courtroom](#courtroom), and the embedded `viewport`, `message`, `sticker`, `effect`, `comment-picture` and `comment-message`.

| Name | |
|---|---|
| `demo.name` | The name of the file |
| `demo.reading`, `demo.unready`, `demo.problem` | It is being read, it cannot be played (yet), and why not |
| `demo.playing`; actions `demo.play`, `demo.stop` | `demo.play` starts and pauses; `demo.stop` also goes back to the beginning |
| actions `demo.previous`, `demo.next` | To the message before or after. In a pause its whole text is there at once |
| `demo.position` (bind), `demo.length` | In milliseconds, for a slider |
| `demo.time`, `demo.length.time` | The same as text |
| list `demo.lines`: `id`, `time`, `name`, `text`, `message`, `song`, `ooc`, `on`; action `demo.line(id)` | The transcript. `on` is the line that plays; the page scrolls to the element `demo-line-` with its `id`. A song without `text` stops the music. Demos are long, so these need `lazy="yes"` |
| `demo.search` (bind), `demo.unfound`; action `demo.search.clear` | `demo.lines` has only the lines with these words; there are none |
| `demo.skipsPauses` (bind) | Leaves out the time in which nothing happens |
| `demo.assets.wanted`, `demo.assets` (bind); action `demo.assets.use` | The file does not say where its pictures and sounds are, so the player can |
| `demo.edit.on`; action `demo.edit` | The player changes the demo; begins and ends that. What was changed stays |
| `demo.edit.line`, `demo.edit.name`, `demo.edit.text` (bind), `demo.edit.text.any` | There is a line to change: the one that is `on` in the transcript. Its name, empty for that of the character, and its text with all codes. A song has none |
| `demo.edit.pause` (bind), `demo.edit.pause.wrong` | How many seconds it comes after the line before, and whether that is no number |
| action `demo.edit.apply` | The demo gets what was written. Going to another line does the same |
| actions `demo.edit.up`, `demo.edit.down`; `demo.edit.first`, `demo.edit.last` | The line changes places with the one before or after it; it is the first or last |
| action `demo.edit.rename`; `demo.edit.name.same` | The name that was written goes to every line that shows the same one as this line did; it is still that one |
| action `demo.edit.delete`; `demo.edit.only` | The line goes, with the pause before it; it is the only one left and has to stay |
| actions `demo.edit.delete.earlier`, `demo.edit.delete.later`, `demo.edit.delete.ooc`; `demo.edit.ooc.none` | Everything before the line goes, except what still counts there, such as the background and the music; everything after it; the out-of-character chat, of which there is none, or nothing else |
| actions `demo.edit.undo`, `demo.edit.redo`; `demo.edit.undo.none`, `demo.edit.redo.none` | On while there is nothing to undo or redo |
| action `demo.edit.save`; `demo.edit.unsaved`, `demo.edit.file`, `demo.edit.problem` | Asks for a new file and writes the demo there; something is not saved yet; where it was saved; what did not work |
| `demo.edit.leaving`; actions `demo.edit.stay`, `demo.edit.discard` | The player is about to leave or to close the program, and something is not saved. `discard` leaves without saving, and `demo.edit.save` leaves afterwards. Without an element for `demo.edit.discard`, nobody is asked and the changes are lost |
| `demo.video.width`, `demo.video.height` (bind); action `demo.video.start` | Makes an MP4 file of the whole demo in this size, in pixels |
| list `demo.video.rates`: `rate`, `on`; `demo.video.rate` (bind), `demo.video.rate.last` | How many pictures a second can have. A slider from 0 to `last` chooses the place in the list |
| `demo.video.sound` (bind) | Whether the file has audio |
| `demo.video.running`, `demo.video.percent`; action `demo.video.cancel` | How far it is. Meanwhile only `demo.video.cancel` does anything, and no other screen opens; `demo.unready` is set too. `demo.position`, `demo.time` and the marked line follow the video |
| `id="demo-video-picture"` | Gets the pictures of the video while it is made |
| `demo.video.done`, `demo.video.file`, `demo.video.problem` | It is complete and where it is, or why it could not be made |

### recording

What is in the video of a demo. Nobody sees this screen; it is only drawn into the file, in the size that the player
chose. It has the same names as the scene on [demo](#demo), and nothing on it can be clicked. It is always 640 pixels
high, whatever the size of the video is, so texts are as large in a video as in a window.

### about

`about.version`, and the lists `about.links.asyncao`, `about.links.ao`, `about.links.art`, `about.links.framework`,
`about.links.libraries` and `about.links.qt`, each with `label` and `url`. If you share your theme, please leave the
credits in.

## Coming from an AO2 theme

AsyncAO does not read `courtroom_design.ini`, but nearly everything in it has a counterpart. In AO2, a theme gives every
part a place in pixels. Here, parts are in boxes that grow with the window, which is why the default theme fits every
size. You can have both: [places as in AO2](#example-places-as-in-ao2) takes over numbers as they are.

### The files

| AO2 | AsyncAO |
|---|---|
| `courtroom_design.ini` | `screens/courtroom.html` and the CSS |
| `courtroom_fonts.ini` | `--font`, `--message-size`, `--speaker-size` and `--log-size` in `styles/tokens.css`, and `color` and `font-weight` in the CSS |
| `courtroom_stylesheets.css` | `my/changes.css`. The names are other ones, and QSS is not CSS: write the rules anew |
| `courtroom_sounds.ini` | `sound=` and `click-sound=`, with the names of sounds that the server has |
| `chat_config.ini` | `--chat-green`, `--chat-red` and so on |
| `lobby_design.ini` | `screens/servers.html` |
| `penalty/` | `styles/court-state.css`, or [pictures](#recipes-for-ao2-pictures) |
| `misc/` | Comes from the server, together with its characters |
| `effects/` | Comes from the server |
| A subtheme | A [subtheme](#subthemes), with the same name, so that `/subtheme` finds it |

### The names

| In `courtroom_design.ini` | In AsyncAO |
|---|---|
| `courtroom` | The window; players choose its size |
| `viewport` | `#viewport` in `.stage` |
| `ao2_chatbox`, `showname`, `message`, `chat_arrow` | `.chatbox`, `.chatbox .name`, `#message`, `.chatbox .more` |
| `showname_align` | `text-align`, and a `width` for the name |
| `showname_extra_width` | Not needed: the name is as wide as its text |
| `chatbox_always_show` | `.stage .chatbox { visibility: visible; }` |
| `ic_chatlog` | The module `log.html` |
| `ms_chatlog`, `server_chatlog`, `ooc_toggle` | The module `ooc.html`. There is only one chat, that of the server |
| `ooc_chat_name`, `ooc_chat_message` | `bind="ooc.name"`, `bind="ooc.text"` |
| `ao2_ic_chat_name`, `ao2_ic_chat_message` | `bind="showname"`, `bind="say"` |
| `music_list`, `music_search`, `music_name`, `music_display` | The module `music.html`, and `{music.song}` |
| `area_list`, `switch_area_music` | The module `areas.html`, and two tabs instead of a switch |
| `player_list` | The module `players.html` |
| `emotes`, `emote_left`, `emote_right` | The list `emotes`. It scrolls, so there are no pages |
| `emote_button_size`, `emote_button_spacing` | `width` and `height` of `.emote`, `gap` of `.emotes` |
| `emote_dropdown` | The list `emotes`, with `{e.name}` |
| `pos_dropdown`, `pos_remove` | The module `position.html` |
| `iniswap_dropdown`, `iniswap_remove`, `change_character` | The Wardrobe: `open(wardrobe)` |
| `text_color` | The module `text-color.html` |
| `sfx_dropdown`, `effects_dropdown` | The modules `sounds.html` and `effects.html` |
| `hold_it`, `objection`, `take_that`, `custom_objection` | `shouts.choose(holdit)` and so on, in `modules/shouts.html` |
| `realization`, `screenshake`, `slide_enable` | `bind="effects.flash"`, `bind="effects.shake"`, `bind="effects.slide"` |
| `pre`, `immediate`, `additive` | `bind="preanimation"`, `bind="immediate"`, `bind="additive"` |
| `flip`, `pair_button`, `pair_list`, `pair_offset_spinbox`, `pair_order_dropdown` | The module `pairing.html` |
| `evidence_button`, `evidence_…` | `over(evidence)`, and the module `evidence.html` |
| `defense_bar`, `prosecution_bar` | `{health.defense}`, `{health.prosecution}`, in `modules/court-state.html` |
| `witness_testimony`, `cross_examination`, `guilty`, `not_guilty`, `defense_plus` … | `judge.testimony` and so on, in `modules/judge.html` |
| `testimony`, `clock_0` … | `.testimony`, `#clock-0` …, in `modules/court-state.html` |
| `mute_button`, `mute_list`, `call_mod` | The module `players.html` |
| `music_slider`, `sfx_slider`, `blip_slider` | `bind="audio.music"`, `bind="audio.sounds"`, `bind="audio.blips"` |
| `settings`, `back_to_lobby` | `open(settings)`, `leave` |
| `reload_theme` | Not needed: what you save shows at once |
| `char_select`, `char_buttons`, `char_search` | The screen `wardrobe` |
| `area_free_color`, `area_casing_color` … | `.status-casing` and so on, in `styles/areas.css` |

### Recipes for AO2 pictures

The pictures of an AO2 theme can go into `images/`, if you may use them. A path in HTML starts at the folder of the theme,
and one in `my/changes.css` at `my/`.

**A button with pictures,** one for each state. This is the *Objection!* of `modules/shouts.html`:

```css
.courtroom-screen #shout-objection {
  width: 76px; height: 28px; padding: 0; font-size: 0px; border-radius: 0;
  background: url("../images/objection.png") center / 100% 100% no-repeat;
}
.courtroom-screen #shout-objection.on { background-image: url("../images/objection_selected.png"); }
```

`font-size: 0px` hides the words.

**The background of the courtroom:**

```css
.courtroom-screen { background: url("../images/courtroombackground.png") center / cover no-repeat; }
.courtroom-screen :is(.banner, .court, .side, .write) { background-color: transparent; }
```

**The arrow after a message,** also a moving one, in `modules/stage.html` in place of the element with the class `more`:

```html
<img class="arrow" src="images/chat_arrow.gif" if="chat.finished">
```

```css
.stage .chatbox .arrow { position: absolute; right: 10px; bottom: 8px; width: 12px; height: 12px; }
```

**Health in eleven pictures.** `health.defense` goes from 0 to 100 in steps of 10, and AO2 names its pictures from 0 to 10. In
`modules/court-state.html`, one line for each, in place of the element with the id `health-defense`:

```html
<img class="bar-picture" src="images/defensebar0.png" if="health.defense == '0'">
<img class="bar-picture" src="images/defensebar1.png" if="health.defense == '10'">
```

```css
.stage .bar-picture { position: absolute; left: 2%; top: 2%; width: 26%; aspect-ratio: 84 / 14; }
```

Use the size of your pictures for `aspect-ratio`. The prosecution has `right: 2%` instead.

**A picture while a song plays,** as `music_display` has it: `<img src="images/music_name.gif" if="music.song">`.

**A name with an outline:** `-webkit-text-stroke: 1px #000000`, or four shadows as `styles/stage.css` has them.

**A hint under the mouse.** There is none that comes by itself, but a small box can do it:

```html
<div class="has-hint"><button on-click="open(wardrobe)">W</button><div class="hint-box">Wardrobe</div></div>
```

```css
.has-hint { position: relative; }
.has-hint .hint-box { display: none; position: absolute; left: 0; top: 100%; padding: 3px 8px; white-space: nowrap; pointer-events: none; background-color: #000000d0; }
.has-hint:hover .hint-box { display: block; }
```

In the bar at the top, the hint is below the scene until `.banner` gets a `z-index`; see [What lies over
what](#what-lies-over-what).

### What a theme cannot do yet

AO2 can do these, and AsyncAO cannot:

| Missing | In AO2 | Until then |
|---|---|---|
| Sounds of the theme | `courtroom_sounds.ini`, `sounds/` | `sound=` and `click-sound=` play sounds that the server has |
| Shouts of the theme: bubbles and their sounds | `holdit_bubble`, `objection_bubble` … | They come from the character or the server |
| Speed lines and effects of the theme | `defense_speedlines`, `effects/` | They come from the character or the server. *Witness testimony* and *Guilty* can be yours: take the `announced.picture` lines out of `modules/court-state.html` |
| A wider picture of the theme's own chatbox for long names | `chatmed`, `chatbig`, `showname_extra_width` | Give the name a background of its own, which grows with the text. Chatboxes that characters bring have their wider pictures |
| Letters without smooth edges | `showname_sharp`, `message_sharp` … | Nothing |
| Hints under the mouse with one attribute | Every button has one | The hint in [Recipes for AO2 pictures](#recipes-for-ao2-pictures) |
| Not hearing when somebody calls a moderator | `guard` | Turn the volume down |

Letters do not grow with the window by themselves, in AO2 neither. Sizes in `vw` or `vh` do: `--message-size: 2.8vh`.

## Good habits

- **Change variables before rules.** One line in `tokens.css` or `my/changes.css` changes every screen in the same way. A
  color written into twenty rules has to be found twenty times.
- **Keep your changes in `my/`.** You can then take over the files of a newer AsyncAO, see
  [Compatibility](#compatibility).
- **Prefer CSS to HTML.** `display: none`, `order` and `grid-area` hide and move things. An HTML file that you change is
  yours to look after from then on.
- **Give a module a class of its own.** Style sheets count for all screens, whichever file names them. Put a class around
  each part and write the rules inside it: `.hello { .title { … } }`.
- **Leave out `!important`.** A rule in a later file already wins over one with the same selector.
- **Try narrow windows, long names and empty lists.** Names of servers, characters and songs can be very long:
  `min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap` keeps them in place. Make the window small,
  and pull a panel out of the courtroom.
- **Let sizes have limits.** `clamp(240px, var(--side-width, 360px), 60vw)` keeps a side usable, whatever the player pulls. See
  [Layouts that can be resized](#layouts-that-can-be-resized).
- **Keep text readable.** Aim for a contrast of at least 4.5 to 1 between text and what is behind it. Show what is chosen
  by more than the color alone.
- **Think of players who do not want motion.** Put large movements in `@media (prefers-reduced-motion: no-preference)`.
- **Use only pictures and fonts that you may share,** and say in `license` what others may do with yours.

## Speed

AsyncAO draws a new picture only when something changes, and only works out again what the change can reach. A theme can
help with that or stand in its way.

| Cheap | Costs more |
|---|---|
| `translate`, `rotate`, `scale`, `opacity`, colors in an animation | `width`, `height`, `margin`, `font-size` in an animation: everything around it is placed again in every frame |
| Colors, borders, gradients, `box-shadow` | `filter: blur()`, `backdrop-filter`, `mask` and `mix-blend-mode`: drawn into a picture of its own first. A few are fine; in every entry of a long list they are not |
| An animation that ends | One with `infinite`: while it can be seen, the window is drawn again and again, which costs power |
| Lists with `lazy="yes"` and a fixed `height` | Lists of hundreds of entries without them |
| `.card.on` | `:has()` and long selectors, which are looked at again whenever something inside changes |

- `opacity` on an element with many others in it draws them together first. For one text or one picture, a color with
  transparency is cheaper: `#ffffff80`.
- **Pictures** are kept in memory unpacked: four bytes for every pixel. One of 1920 by 1080 takes 8 MB, and an animated one
  that much for each of its frames. Make pictures as large as they show, not larger.
- Everything the theme names is read when it starts, whether it shows or not. Leave out what is not used.

## Compatibility

- **A theme that began as a copy of an older version** may not name its panels in [layout.html](#layouthtml). Then all of
  them are tabs and none is in front at the beginning. Take the `panel` lines from a new copy of
  Default.
- **Themes of AO2 and of the older AsyncAO** (`courtroom_design.ini`, `asyncao_theme.ini`) do not work. Their pictures and
  their places can be used in a new theme: see [Coming from an AO2 theme](#coming-from-an-ao2-theme).
- **Chatboxes of characters** come with the character (`misc/` in AO2), so a theme only says how they fit into the scene:
  `.chatbox.own` in `styles` of the courtroom does it with the values `box.…`. Leave the class out and all chatboxes are
  yours; players can also turn them off.
- **A newer AsyncAO** may bring new parts of screens. Your theme goes on working without them, since it is whole; players
  just do not see them. To add them, make a new copy of the theme that yours began with, and
  copy its files over yours, but not `my/` and the files that you have changed. Or take over only the module that you miss.
  The list of changes in each release names new values and actions.
- **The number in `format`** goes up only when old themes would no longer work. Since 3, a theme no longer sees what the
  player writes: `on-enter`, `on-leave` and `<output>` are gone, and actions take no values that are put together. See
  [What a theme cannot see](#what-a-theme-cannot-see).
- **Windows, Linux and macOS** show the same picture as long as the theme brings its fonts. A font such as `"Segoe UI"` is
  only there on some systems, so name another one after it.
- **Capital letters in file names count** on Linux, not on Windows. Write `Logo.png` the same way everywhere, or better use
  small letters only.
- **The scale of the display** (125 %, 150 %) is taken care of: 1 `px` is then larger than a point of the screen, and
  every edge and border is moved to the nearest whole point. A border of `1px` stays one point wide at 150 %. Pictures
  that should stay sharp need twice the size; pixel art wants `image-rendering: pixelated`.
- **What the ids of elements are for.** `viewport`, `message`, `effect`, `sticker`, `comment-picture`, `comment-message`,
  `announcement-picture`,
  `testimony-picture`, `emote-preview`, `pairing-preview`, `pairing-place`, `style-preview` and `style-path` are where AsyncAO puts something. Fields such as `say`, `servers-search` and `address` get the
  keyboard by their id. Everything else works without its id, and nothing breaks when an element is missing.

## When something does not work

| What you see | Why |
|---|---|
| *There is a mistake in the theme* | The file and line are in the notice. AsyncAO goes on as soon as you save a version without it |
| There is no `my/changes.css` | See step 2 of [Your first theme](#your-first-theme) |
| A change does not show | Another rule wins. Put yours in `my/changes.css`, and make its selector as exact as the other one |
| A button does nothing | Its action has a name that AsyncAO does not know. `asyncao.log` in the data folder lists those: *names that do nothing* |
| Something does not go where it should | See [the list for that](#when-it-does-not-go-where-it-should) |
| Sizes do not change | You have pulled them before, and your `user.css` wins. **Reset UI** in the settings takes that back |
| *The theme has no such screen* | A button leads to a screen that your theme leaves out |
| Nothing works any more | Start AsyncAO with `--theme default`. Or close it, and write `"default"` for `name` under `theme` in `settings.json` in the data folder |

`user.css` is for players: it comes after all styles of the theme and can have rules of its own, but no pictures. AsyncAO
reads it when it starts and whenever the theme changes, and only ever writes the block that it marks as its own.
