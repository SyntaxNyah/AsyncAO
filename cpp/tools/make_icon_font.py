"""Makes src/app/themes/default/fonts/icons.ttf from the shapes below.

Needs fonttools and skia-pathops (pip install fonttools skia-pathops). Run it from cpp/ after changing a shape.
Every icon is a letter of the font: its shapes are drawn in a square with y pointing down, and lines have round ends.
"""

import math

import pathops
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.cu2quPen import Cu2QuPen
from fontTools.pens.ttGlyphPen import TTGlyphPen

OUTPUT = "src/app/themes/default/fonts/icons.ttf"
UNITS = 1024
LINE = 1.5  # in units of the square
STEPS = 24
ERROR = 1.0


def arc(x, y, r, start=0.0, end=2 * math.pi):
    return [(x + r * math.cos(start + (end - start) * i / STEPS), y + r * math.sin(start + (end - start) * i / STEPS))
            for i in range(STEPS + 1)]


def curve(a, b, c, d):
    points = []
    for i in range(STEPS + 1):
        t = i / STEPS
        u = 1 - t
        points.append(tuple(u**3 * a[k] + 3 * u * u * t * b[k] + 3 * u * t * t * c[k] + t**3 * d[k] for k in (0, 1)))
    return points


STAR = [(8, 1.8), (9.9, 5.8), (14.2, 6.2), (11, 9.1), (11.9, 13.4), (8, 11.2), (4.1, 13.4), (5, 9.1), (1.8, 6.2),
        (6.1, 5.8)]
SHIELD = ([(8, 1.8), (13, 3.6), (13, 7.6)] + curve((13, 7.6), (13, 10.8), (10.8, 13), (8, 14.2))
          + curve((8, 14.2), (5.2, 13), (3, 10.8), (3, 7.6)) + [(3, 3.6)])

# letter: (name, side of the square, [(kind, points)]); a kind is "line", "loop" (a closed line) or "fill".
ICONS = {
    "s": ("star", 16, [("loop", STAR)]),
    "S": ("star-full", 16, [("fill", STAR), ("loop", STAR)]),
    "e": ("shield", 16, [("loop", SHIELD)]),
    "E": ("shield-full", 16, [("fill", SHIELD), ("loop", SHIELD)]),
    "c": ("check", 10, [("line", [(2, 5.2), (4, 7.2), (8, 2.8)])]),
    "x": ("cross", 12, [("line", [(2.5, 2.5), (9.5, 9.5)]), ("line", [(9.5, 2.5), (2.5, 9.5)])]),
    "p": ("plus", 14, [("line", [(7, 2), (7, 12)]), ("line", [(2, 7), (12, 7)])]),
    "f": ("search", 14, [("loop", arc(6, 6, 4.2)), ("line", [(9.2, 9.2), (12.5, 12.5)])]),
    "r": ("refresh", 16, [("line", arc(8, 8, 5, 0.2, 2 * math.pi - 0.9)),
                          ("line", [(13, 1.8), (13, 5.3), (9.5, 5.3)])]),
    "h": ("help", 16, [("loop", arc(8, 8, 6)),
                       ("line", arc(8, 6.6, 1.8, math.pi, 2 * math.pi + 0.9) + [(8, 9.3)]),
                       ("fill", arc(8, 11.4, 0.8))]),
    "t": ("share", 16, [("line", [(5, 13), (5, 3)]), ("line", [(2.5, 5.5), (5, 3), (7.5, 5.5)]),
                        ("line", [(11, 3), (11, 13)]), ("line", [(8.5, 10.5), (11, 13), (13.5, 10.5)])]),
}


def outline(side, shapes):
    scale = UNITS / side
    whole = pathops.Path()
    for kind, points in shapes:
        path = pathops.Path()
        pen = path.getPen()
        placed = [(x * scale, (side - y) * scale) for x, y in points]
        pen.moveTo(placed[0])
        for point in placed[1:]:
            pen.lineTo(point)
        if kind == "line":
            pen.endPath()
        else:
            pen.closePath()
        if kind != "fill":
            path.stroke(LINE * scale, pathops.LineCap.ROUND_CAP, pathops.LineJoin.ROUND_JOIN, 4)
            path.convertConicsToQuads()
        whole = pathops.op(whole, path, pathops.PathOp.UNION)
    glyph = TTGlyphPen(None)
    whole.draw(Cu2QuPen(glyph, ERROR, reverse_direction=True))
    return glyph.glyph()


glyphs = {".notdef": TTGlyphPen(None).glyph()}
glyphs.update({name: outline(side, shapes) for name, side, shapes in ICONS.values()})
builder = FontBuilder(UNITS, isTTF=True)
builder.setupGlyphOrder(list(glyphs))
builder.setupCharacterMap({ord(letter): icon[0] for letter, icon in ICONS.items()})
builder.setupGlyf(glyphs)
builder.setupHorizontalMetrics({name: (UNITS, getattr(glyph, "xMin", 0)) for name, glyph in builder.font["glyf"].glyphs.items()})
builder.setupHorizontalHeader(ascent=UNITS, descent=0)
builder.setupNameTable({"familyName": "AsyncAO Icons", "styleName": "Regular"})
builder.setupOS2(sTypoAscender=UNITS, sTypoDescender=0, usWinAscent=UNITS, usWinDescent=0)
builder.setupPost()
builder.updateHead(created=0, modified=0)
builder.font.recalcTimestamp = False
builder.save(OUTPUT)
