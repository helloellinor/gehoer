#!/usr/bin/env python3
"""Draws the app icon (a treble clef on a staff) as a 1024 px PNG.

Usage: make-icon.py <Leland.otf> <out.png>      (needs Pillow)
"""
import sys
from PIL import Image, ImageDraw, ImageFont

font_path, out = sys.argv[1], sys.argv[2]
S = 1024
img = Image.new("RGBA", (S, S), (0, 0, 0, 0))
d = ImageDraw.Draw(img)

# macOS icon grid: the rounded square fills 824 of 1024 px
pad, radius = 100, 185
d.rounded_rectangle((pad, pad, S - pad, S - pad), radius, fill=(250, 248, 243, 255))

ink = (30, 30, 30, 255)
space = 74                      # one staff space
bottom = 512 + 2 * space        # bottom staff line, staff centred vertically
for line in range(5):
    y = bottom - line * space
    d.rectangle((pad, y - 4, S - pad, y + 4), fill=ink)

# SMuFL: 1 em = 4 staff spaces; the G clef (U+E050) has its origin on the G line
font = ImageFont.truetype(font_path, 4 * space)
clef_width = d.textlength("", font=font)
d.text(((S - clef_width) / 2, bottom - space), "", font=font, fill=(46, 139, 87, 255), anchor="ls")

img.save(out)
