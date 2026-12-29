# SPDX-FileCopyrightText: 2026 SyntaxNyah
# SPDX-License-Identifier: GPL-3.0-or-later

"""Makes src/app/themes/default/fonts/icons.ttf from the shapes below.

Needs fonttools and skia-pathops (pip install fonttools skia-pathops). Run it from the repository root after changing a shape.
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
CUT = 1.2  # the same, for lines that are taken out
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

LOCK = [(3.4, 7.2), (12.6, 7.2), (12.6, 13.8), (3.4, 13.8)]
FOLDER = [(2, 4), (6.2, 4), (7.8, 5.8), (14, 5.8), (14, 12.8), (2, 12.8)]
HEART = (curve((8, 13.6), (2, 9.6), (1.4, 6.6), (2.6, 4.6)) + curve((2.6, 4.6), (4, 2.6), (7, 2.8), (8, 5.2))
         + curve((8, 5.2), (9, 2.8), (12, 2.6), (13.4, 4.6)) + curve((13.4, 4.6), (14.6, 6.6), (14, 9.6), (8, 13.6)))

# letter: (name, side of the square, [(kind, points)]); a kind is "line", "loop" (a closed line), "fill" or "cut" (a
# line that is taken out of what is there).
ICONS = {
    "s": ("star", 16, [("loop", STAR)]),
    "S": ("star-full", 16, [("fill", STAR), ("loop", STAR)]),
    "e": ("shield", 16, [("loop", SHIELD)]),
    "E": ("shield-full", 16, [("fill", SHIELD), ("loop", SHIELD)]),
    "v": ("shield-checked", 16, [("fill", SHIELD), ("loop", SHIELD), ("cut", [(5.6, 8.2), (7.2, 9.8), (10.4, 6.2)])]),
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
    "F": ("folder", 16, [("loop", FOLDER)]),
    "H": ("heart", 16, [("loop", HEART)]),
    "P": ("person", 16, [("loop", arc(8, 5.2, 2.8)),
                         ("line", curve((2.8, 13.6), (3, 8.6), (13, 8.6), (13.2, 13.6)))]),
    "b": ("scales", 16, [("line", [(8, 2.2), (8, 13.6)]), ("line", [(5, 13.6), (11, 13.6)]),
                         ("line", [(3, 4.4), (13, 4.4)]),
                         ("loop", [(3.6, 5), (1.4, 9.6), (5.8, 9.6)]), ("loop", [(12.4, 5), (10.2, 9.6), (14.6, 9.6)])]),
    "g": ("grid", 16, [("loop", [(2.5, 2.5), (6.5, 2.5), (6.5, 6.5), (2.5, 6.5)]),
                       ("loop", [(9.5, 2.5), (13.5, 2.5), (13.5, 6.5), (9.5, 6.5)]),
                       ("loop", [(2.5, 9.5), (6.5, 9.5), (6.5, 13.5), (2.5, 13.5)]),
                       ("loop", [(9.5, 9.5), (13.5, 9.5), (13.5, 13.5), (9.5, 13.5)])]),
    "l": ("list", 16, [("line", [(2.5, 4), (13.5, 4)]), ("line", [(2.5, 8), (13.5, 8)]),
                       ("line", [(2.5, 12), (13.5, 12)])]),
    "w": ("pencil", 16, [("loop", [(3, 13), (3.8, 9.8), (10.8, 2.8), (13.2, 5.2), (6.2, 12.2)])]),
    "d": ("bin", 16, [("line", [(2.8, 4.6), (13.2, 4.6)]), ("line", [(6.2, 4.4), (6.2, 2.6), (9.8, 2.6), (9.8, 4.4)]),
                      ("line", [(4.2, 4.8), (4.9, 13.4), (11.1, 13.4), (11.8, 4.8)])]),
    "k": ("lock", 16, [("fill", LOCK), ("loop", LOCK),
                       ("line", [(5.2, 7.2)] + arc(8, 5, 2.8, math.pi, 2 * math.pi) + [(10.8, 7.2)])]),
    "K": ("lock-open", 16, [("loop", LOCK), ("line", [(5.2, 7.2)] + arc(8, 3.6, 2.8, math.pi, 2 * math.pi))]),
    "o": ("gear", 16, [("loop", arc(8, 8, 4.1)), ("loop", arc(8, 8, 1.4))]
          + [("line", [(8 + 4.1 * math.cos(i * math.pi / 4), 8 + 4.1 * math.sin(i * math.pi / 4)),
                       (8 + 6.2 * math.cos(i * math.pi / 4), 8 + 6.2 * math.sin(i * math.pi / 4))]) for i in range(8)]),
    "C": ("chat", 16, [("loop", [(2.5, 3), (13.5, 3), (14.2, 3.7), (14.2, 10.3), (13.5, 11), (7.8, 11), (4.8, 13.8),
                                 (4.8, 11), (2.5, 11), (1.8, 10.3), (1.8, 3.7)])]),
    "m": ("note", 16, [("line", [(6, 12), (6, 3.6), (13, 2.2), (13, 10.6)]), ("fill", arc(4.3, 12, 1.9)),
                       ("fill", arc(11.3, 10.6, 1.9))]),
    "D": ("dice", 16, [("loop", [(3.2, 2.2), (12.8, 2.2), (13.8, 3.2), (13.8, 12.8), (12.8, 13.8), (3.2, 13.8),
                                 (2.2, 12.8), (2.2, 3.2)]),
                       ("fill", arc(5.3, 5.3, 1.1)), ("fill", arc(8, 8, 1.1)), ("fill", arc(10.7, 10.7, 1.1))]),
    "G": ("globe", 16, [("loop", arc(8, 8, 6)), ("line", [(2, 8), (14, 8)]),
                        ("line", curve((8, 2), (4.6, 5), (4.6, 11), (8, 14))),
                        ("line", curve((8, 14), (11.4, 11), (11.4, 5), (8, 2)))]),
    "a": ("disk", 16, [("loop", curve((2.8, 4), (2.8, 1.6), (13.2, 1.6), (13.2, 4))
                        + curve((13.2, 4), (13.2, 6.4), (2.8, 6.4), (2.8, 4))),
                       ("line", [(2.8, 4)] + curve((2.8, 12), (2.8, 14.4), (13.2, 14.4), (13.2, 12)) + [(13.2, 4)]),
                       ("line", curve((2.8, 8), (2.8, 10.4), (13.2, 10.4), (13.2, 8)))]),
    "A": ("page", 16, [("loop", [(3.5, 1.8), (9.4, 1.8), (12.5, 4.9), (12.5, 14.2), (3.5, 14.2)]),
                       ("line", [(6, 8), (10, 8)]), ("line", [(6, 11), (10, 11)])]),
    "i": ("picture", 16, [("loop", [(1.8, 2.8), (14.2, 2.8), (14.2, 13.2), (1.8, 13.2)]),
                          ("line", [(1.8, 11), (5.6, 7.2), (8.6, 10.2), (10.8, 8), (14.2, 11.4)]),
                          ("loop", arc(10.8, 5.6, 1))]),
    "j": ("home", 16, [("line", [(2, 7.5), (8, 2.5), (14, 7.5)]),
                       ("line", [(3.8, 6.5), (3.8, 13.5), (12.2, 13.5), (12.2, 6.5)]),
                       ("line", [(6.5, 13.5), (6.5, 9.5), (9.5, 9.5), (9.5, 13.5)])]),
    "J": ("hammer", 16, [("loop", [(3, 6.5), (8, 2), (11, 5), (6, 9.5)]), ("line", [(8, 7.5), (13.5, 13)])]),
    "q": ("gag", 16, [("loop", [(2, 6), (4.5, 6), (8, 3), (8, 13), (4.5, 10), (2, 10)]),
                      ("line", [(10.5, 6), (14.5, 10)]), ("line", [(14.5, 6), (10.5, 10)])]),
    "<": ("slower", 16, [("line", [(7.5, 3.5), (3, 8), (7.5, 12.5)]), ("line", [(13, 3.5), (8.5, 8), (13, 12.5)])]),
    ">": ("faster", 16, [("line", [(3, 3.5), (7.5, 8), (3, 12.5)]), ("line", [(8.5, 3.5), (13, 8), (8.5, 12.5)])]),
    "Z": ("shake", 16, [("loop", [(5, 3.5), (11, 3.5), (11, 12.5), (5, 12.5)]), ("line", [(2.2, 5.6), (2.2, 10.4)]),
                        ("line", [(13.8, 5.6), (13.8, 10.4)])]),
    "z": ("flash", 16, [("loop", [(9, 1.8), (3.6, 9), (7.4, 9), (6.8, 14.2), (12.4, 6.6), (8.4, 6.6)])]),
    "y": ("pause", 16, [("line", [(5.6, 3.8), (5.6, 12.2)]), ("line", [(10.4, 3.8), (10.4, 12.2)])]),
    "n": ("down", 10, [("line", [(2, 3.6), (5, 6.6), (8, 3.6)])]),
    "u": ("up", 10, [("line", [(2, 6.4), (5, 3.4), (8, 6.4)])]),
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
        if kind in ("line", "cut"):
            pen.endPath()
        else:
            pen.closePath()
        if kind != "fill":
            path.stroke((CUT if kind == "cut" else LINE) * scale, pathops.LineCap.ROUND_CAP, pathops.LineJoin.ROUND_JOIN, 4)
            path.convertConicsToQuads()
        whole = pathops.op(whole, path, pathops.PathOp.DIFFERENCE if kind == "cut" else pathops.PathOp.UNION)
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
