"""Writes the banner of the README: docs/assets/banner.svg, and
banner-narrow.svg for a phone, where the terminal would be too small to read.

The terminal shows docs/assets/banner.ansi, the output of examples/untracked
with its colors. A test in that package fails when the two differ, or when
banner.svg was not made from the current banner.ansi.

After a change to the example or to the art, run from the root:

    go test ./examples/untracked -update
    DEJAVU=<folder> uv run --no-project --with fonttools python scripts/banner.py

When the output changed, the first command fails until the second one has run.

DEJAVU is the folder with the .ttf files of DejaVu Sans Mono 2.37
(https://dejavu-fonts.github.io, free license). Every letter becomes a path, so
a reader needs no font.

site/og.png is banner-narrow.svg, 1200 pixels wide, on a card of 1200 by 630.

The finished frame is the default. Motion runs only under
prefers-reduced-motion: no-preference, and all of it stops within 5 seconds
(WCAG 2.2.2). Do not edit the SVG files by hand.
"""
import hashlib
import os
import re
import sys

from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont

ASSETS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "docs", "assets")
FONTS = os.environ.get("DEJAVU", "/usr/share/fonts/truetype/dejavu")
MOTION_END = 4.95

BG, PANEL, LINE = "#07090d", "#0d1117", "#1b2330"
FG, DIM, GREEN, BLUE, PURPLE, RED = "#e6edf3", "#8b96a5", "#38f5b0", "#5b8cff", "#c084fc", "#ff7b86"
SGR = {"31": RED, "33": "#f2cc60", "36": "#56d4dd"}  # the colors that the example uses

TAGLINE = "Safe text for a terminal, in Go"
HOSTILE = ["ESC", "U+009B", "U+202E", "U+2028"]
LABEL = ("termtext banner. A terminal runs an example that lists three files. "
         "release notes.txt gets the command git add -- 'release notes.txt'. "
         "The names of the other two hold a text direction override and escape sequences: "
         "each of those characters is shown as a replacement character, and instead of a command there is the reason and the exact name.")


class Font:
    def __init__(self, name):
        self.f = TTFont(os.path.join(FONTS, name))
        self.gs, self.cmap = self.f.getGlyphSet(), self.f.getBestCmap()
        self.em = self.f["hmtx"]["M"][0] / self.f["head"].unitsPerEm  # monospace

    def path(self, text, x, y, size):
        """The outline of text with its baseline at (x, y)."""
        s = size / self.f["head"].unitsPerEm
        pen = SVGPathPen(self.gs, ntos=lambda v: f"{v:.1f}".rstrip("0").rstrip("."))
        for ch in text:
            if ch != " ":
                if ord(ch) not in self.cmap:
                    sys.exit(f"banner: the font has no glyph for {ch!r}")
                self.gs[self.cmap[ord(ch)]].draw(TransformPen(pen, (s, 0, 0, -s, x, y)))
            x += self.em * size
        return pen.getCommands()

    def width(self, text, size):
        return len(text) * self.em * size


reg, bold = Font("DejaVuSansMono.ttf"), Font("DejaVuSansMono-Bold.ttf")


def spans(line):
    """Yields (text, color, bold, underline) for a line with SGR codes."""
    color, strong, under = FG, False, False
    for part in re.split(r"(\x1b\[[0-9;]*m)", line):
        if not part.startswith("\x1b["):
            if part:
                yield part, color, strong, under
            continue
        for code in part[2:-1].split(";"):
            if code in SGR:
                color = SGR[code]
            elif code == "39":
                color = FG
            elif code in ("1", "22"):
                strong = code == "1"
            elif code in ("4", "24"):
                under = code == "4"
            else:
                sys.exit(f"banner: no look for the code {code}")


def card(w, h, label, style=""):
    """The start of the SVG: definitions, background, grid and light."""
    return [f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}" role="img" aria-label="{label.replace("'", "&#39;")}">
{style}<defs>
<linearGradient id="word" x1="0" x2="1"><stop offset="0" stop-color="{GREEN}"/><stop offset=".5" stop-color="{BLUE}"/><stop offset="1" stop-color="{PURPLE}"/></linearGradient>
<radialGradient id="g1" cx=".08" cy=".05" r=".6"><stop offset="0" stop-color="{GREEN}" stop-opacity=".15"/><stop offset="1" stop-color="{GREEN}" stop-opacity="0"/></radialGradient>
<radialGradient id="g2" cx=".95" cy="1" r=".7"><stop offset="0" stop-color="{PURPLE}" stop-opacity=".15"/><stop offset="1" stop-color="{PURPLE}" stop-opacity="0"/></radialGradient>
<pattern id="grid" width="32" height="32" patternUnits="userSpaceOnUse"><path d="M32 0H0V32" fill="none" stroke="{LINE}" opacity=".55"/></pattern>
<clipPath id="card"><rect width="{w}" height="{h}" rx="22"/></clipPath>
</defs>
<g clip-path="url(#card)">
<rect width="{w}" height="{h}" fill="{BG}"/>
<rect width="{w}" height="{h}" fill="url(#grid)"/>
<rect width="{w}" height="{h}" fill="url(#g1)"/>
<rect width="{w}" height="{h}" fill="url(#g2)"/>"""]


def brand(out, x, y):
    """The wordmark, the tagline, and the characters that become U+FFFD."""
    out.append(f'<path d="{bold.path("termtext", x, y, 104)}" fill="url(#word)"/>')
    out.append(f'<path d="{reg.path(TAGLINE, x + 4, y + 52, 24)}" fill="{FG}"/>')
    cx, top, size = x + 4, y + 88, 16
    for i, text in enumerate(HOSTILE):
        w = reg.width(text, size) + 20
        out.append(f'<g class="h" style="animation-delay:{.3 + i * .25:.2f}s">'
                   f'<rect x="{cx:.1f}" y="{top}" width="{w:.1f}" height="32" rx="7" fill="{RED}" fill-opacity=".1" stroke="{RED}" stroke-opacity=".6"/>'
                   f'<path d="{reg.path(text, cx + 10, top + 21.5, size)}" fill="{RED}"/></g>')
        cx += w + 9
    cx += 3
    out.append(f'<path d="M{cx:.1f} {top + 16}h22m-7 -6l7 6l-7 6" fill="none" stroke="{DIM}" stroke-width="2"/>')
    cx += 34
    out.append(f'<g class="h" style="animation-delay:1.5s"><rect x="{cx:.1f}" y="{top}" width="40" height="32" rx="7" fill="{GREEN}" fill-opacity=".12" stroke="{GREEN}" stroke-opacity=".7"/>'
               f'<path d="{reg.path("�", cx + 20 - reg.width("�", 22) / 2, top + 24, 22)}" fill="{GREEN}"/></g>')
    return cx + 40


def close(out, w, h, name):
    out.append(f'</g>\n<rect x=".5" y=".5" width="{w - 1}" height="{h - 1}" rx="22" fill="none" stroke="{LINE}"/>\n</svg>\n')
    svg = "\n".join(out)
    with open(os.path.join(ASSETS, name), "w", encoding="utf-8", newline="\n") as f:
        f.write(svg)
    print(f"{name}: {len(svg.encode()) // 1024} KiB")


def wide():
    with open(os.path.join(ASSETS, "banner.ansi"), "rb") as f:
        raw = f.read().replace(b"\r\n", b"\n")
    w, h = 1280, 400
    tx, ty, tw, th, size, lh = 636, 36, 604, 328, 16, 22
    term, x0, y, t = [], tx + 24, ty + 66, 0.4

    def put(text, x, color, strong=False, under=False):
        d = (bold if strong else reg).path(text, x, y, size)
        term.append(f'<path class="t" style="animation-delay:{t:.2f}s" d="{d}" fill="{color}"/>')
        if under:
            term.append(f'<path class="t" style="animation-delay:{t:.2f}s" d="M{x:.1f} {y + 3.5}h{reg.width(text, size):.1f}" stroke="{color}" stroke-width="1.3"/>')

    for line in raw.decode("utf-8").rstrip("\n").split("\n"):
        if not line:
            y += lh * 0.5
            continue
        if line.startswith("$ "):
            put("$", x0, GREEN)
            x, t = x0 + reg.width("$ ", size), t + 0.15
            for ch in line[2:]:
                if ch != " ":
                    put(ch, x, FG)
                x, t = x + reg.width(ch, size), t + 0.045
            t += 0.3
            y += lh * 0.35
        else:
            x = x0
            for text, color, strong, under in spans(line):
                put(text, x, color, strong, under)
                x += reg.width(text, size)
            t += 0.16
        if x > tx + tw - 16:
            sys.exit(f"banner: {line!r} is wider than the terminal")
        y += lh
    if y - lh > ty + th - 14:
        sys.exit("banner: the output is taller than the terminal")
    if t > MOTION_END:
        sys.exit(f"banner: motion ends at {t:.1f} s, after {MOTION_END} s")

    style = """<style>
@media (prefers-reduced-motion:no-preference){
.t{animation:wait .01s linear backwards}
.h{animation:rise .4s ease-out backwards}
}
@keyframes wait{from,to{opacity:0}}
@keyframes rise{from{opacity:0;transform:translateY(8px)}}
</style>
"""
    out = [f"<!-- banner.ansi sha256:{hashlib.sha256(raw).hexdigest()} -->"]
    out += card(w, h, LABEL, style)
    if brand(out, 56, 188) > tx - 16:
        sys.exit("banner: the row of characters runs into the terminal")
    out.append(f'<rect x="{tx}" y="{ty}" width="{tw}" height="{th}" rx="12" fill="{PANEL}" stroke="{LINE}"/>')
    out.append(f'<path d="M{tx} {ty + 34}h{tw}" stroke="{LINE}"/>')
    for i, c in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
        out.append(f'<circle cx="{tx + 20 + i * 18}" cy="{ty + 17}" r="5.5" fill="{c}"/>')
    close(out + term, w, h, "banner.svg")
    print(f"motion ends at {t:.1f} s")


def narrow():
    w, h = 640, 272
    out = card(w, h, "termtext: safe text for a terminal, in Go")
    brand(out, 52, 122)
    close(out, w, h, "banner-narrow.svg")


wide()
narrow()
