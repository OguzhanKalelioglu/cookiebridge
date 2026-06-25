#!/usr/bin/python3
"""Premium LinkedIn visual for cookiebridge - Any domain works."""
from PIL import Image, ImageDraw, ImageFont, ImageFilter
import os, math

W, H = 1200, 800
BG = "#0f0f1a"
CARD_BG = "#1a1a2e"
ACCENT = "#6c63ff"
ACCENT2 = "#00d4aa"
TEXT_MAIN = "#ffffff"
TEXT_DIM = "#6b7280"
TEXT_YELLOW = "#fbbf24"

def get_font(size):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
              "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def get_font_bold(size):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return get_font(size)

def get_mono(size):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
              "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf"]:
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return get_font(size)

img = Image.new("RGB", (W, H), BG)
draw = ImageDraw.Draw(img)

# Background gradient
for y in range(0, H, 2):
    t = y / H
    r = int(15 + 12 * math.sin(t * math.pi))
    g = int(15 + 10 * math.sin(t * math.pi))
    b = int(26 + 22 * math.sin(t * math.pi))
    draw.line([(0, y), (W, y)], fill=(r, g, b))

# Card - terminal window
cx, cy = 60, 170
cw, ch = W - 120, 500
draw.rounded_rectangle([cx, cy, cx + cw, cy + ch], radius=16, fill=CARD_BG)
draw.rounded_rectangle([cx, cy, cx + cw, cy + ch], radius=16, outline="#2a2a4a", width=1)

# Traffic lights
for i, color in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
    lx = cx + 24 + i * 28
    ly = cy + 20
    draw.ellipse([lx-6, ly-6, lx+6, ly+6], fill=color)

# Title
draw.text((cx + 100, cy + 14), "cookiebridge", fill=ACCENT2, font=get_font(15))

# === FLOW DIAGRAM ===
fy = cy + 60
bh = 80

# Browser box
bx1, by1 = cx + 60, fy
bx2, by2 = bx1 + 160, by1 + bh
draw.rounded_rectangle([bx1, by1, bx2, by2], radius=12, fill="#151525", outline=ACCENT, width=2)
draw.text((bx1 + 20, by1 + 18), "🌐", fill=TEXT_MAIN, font=get_font(28))
draw.text((bx1 + 55, by1 + 20), "Browser", fill=TEXT_MAIN, font=get_font_bold(18))
draw.text((bx1 + 15, by1 + 50), "Chrome / Firefox", fill=TEXT_DIM, font=get_font(11))

# Arrow
draw.text((bx2 + 15, by1 + 25), "→", fill=ACCENT2, font=get_font(30))

# cookiebridge box
cbx1 = bx2 + 50
cbx2 = cbx1 + 200
draw.rounded_rectangle([cbx1, by1, cbx2, by2], radius=12, fill="#101020", outline=ACCENT2, width=2)
draw.text((cbx1 + 15, by1 + 18), "🔗", fill=TEXT_MAIN, font=get_font(28))
draw.text((cbx1 + 50, by1 + 20), "cookiebridge", fill=ACCENT2, font=get_font_bold(18))
draw.text((cbx1 + 15, by1 + 50), "6.9MB  ·  Go  ·  MIT", fill=TEXT_DIM, font=get_font(11))

# Arrow 2
draw.text((cbx2 + 15, by1 + 25), "→", fill=ACCENT, font=get_font(30))

# CLI box
clx1 = cbx2 + 50
clx2 = clx1 + 220
draw.rounded_rectangle([clx1, by1, clx2, by2], radius=12, fill="#151525", outline=ACCENT, width=2)
draw.text((clx1 + 15, by1 + 18), "⚡", fill=TEXT_MAIN, font=get_font(28))
draw.text((clx1 + 52, by1 + 20), "Any CLI Tool", fill=TEXT_MAIN, font=get_font_bold(18))
draw.text((clx1 + 15, by1 + 50), "bird · gh · wrangler · curl ...", fill=TEXT_DIM, font=get_font(11))

# "Any domain" highlight banner
ady = cy + 175
draw.rounded_rectangle([cx + 40, ady, cx + cw - 40, ady + 36], radius=8, fill="#1e1e3a")
draw.text((cx + 60, ady + 8), "🔓  Any domain. No configuration.  ", fill=ACCENT2, font=get_font_bold(16))
draw.text((cx + 420, ady + 8), "Type a website → get its cookies → use in CLI", fill=TEXT_DIM, font=get_font(12))

# === COMMAND EXAMPLES ===
tey = ady + 55
term_bg = "#0d0d1a"
term_h = 160
draw.rounded_rectangle([cx + 30, tey, cx + cw - 30, tey + term_h], radius=10, fill=term_bg)

ty = tey + 18
mono = get_mono(13)

# Command 1
draw.text((cx + 55, ty), "$ ", fill="#4ade80", font=mono)
draw.text((cx + 75, ty), "cookiebridge x.com -- bird whoami", fill=TEXT_MAIN, font=mono)
ty += 22
draw.text((cx + 75, ty), "→ Chrome cookies found for x.com: auth_token, ct0", fill=TEXT_DIM, font=mono)
ty += 20
draw.text((cx + 75, ty), "✓ Authenticated as @OguzKalelioglu", fill="#4ade80", font=get_font_bold(14))
ty += 28

# Divider
draw.line([(cx + 55, ty), (cx + cw - 55, ty)], fill="#2a2a4a", width=1)
ty += 14

# Command 2
draw.text((cx + 55, ty), "$ ", fill="#4ade80", font=mono)
draw.text((cx + 75, ty), "cookiebridge github.com -- gh pr list", fill=TEXT_MAIN, font=mono)
ty += 22
draw.text((cx + 75, ty), "→ Firefox cookies found for github.com: user_session", fill=TEXT_DIM, font=mono)
ty += 20
draw.text((cx + 75, ty), "#32  feat/api  Add rate limiting  (opened 2h ago)", fill=TEXT_DIM, font=mono)
ty += 18
draw.text((cx + 75, ty), "#31  chore/deps  Update deps  (opened 5h ago)", fill=TEXT_DIM, font=mono)

# === FOOTER: Quick example cards ===
fcy = cy + ch + 25
draw.text((cx, fcy), "Type any domain:", fill=TEXT_DIM, font=get_font(14))

examples = [
    ("x.com", "bird whoami"),
    ("github.com", "gh pr list"),
    ("cloudflare.com", "wrangler deploy"),
    ("gitlab.com", "gitlab-cli"),
    ("chatgpt.com", "openai tools"),
]

for i, (domain, cmd) in enumerate(examples):
    ex = cx + i * 215
    ey = fcy + 28
    draw.rounded_rectangle([ex, ey, ex + 200, ey + 65], radius=10, fill="#151525", outline="#2a2a4a", width=1)
    draw.text((ex + 12, ey + 10), domain, fill=ACCENT2, font=get_font_bold(13))
    draw.text((ex + 12, ey + 34), f"cookiebridge {domain} -- {cmd}", fill=TEXT_DIM, font=get_font(10))

# HEADER
draw.text((60, 35), "cookiebridge", fill=ACCENT2, font=get_font_bold(38))
draw.text((60, 85), "Browser cookies → Any CLI tool. One command.", fill=TEXT_DIM, font=get_font(18))
draw.text((60, 112), "Chrome/Firefox → env vars → authenticated terminal", fill="#818cf8", font=get_font(14))

# Footer
draw.text((60, H - 35), "github.com/OguzhanKalelioglu/cookiebridge", fill=TEXT_DIM, font=get_font(13))

outpath = os.path.expanduser("~/cookiebridge/screenshot.png")
img.save(outpath)
print(f"Saved: {outpath} ({os.path.getsize(outpath)} bytes)")
