#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
LIME = (182, 243, 76); GREEN = (126, 231, 135)
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()

def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 15, 5)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7 + int(8*y/H), 15 + int(16*y/H), 5 + int(6*y/H)))
    d.ellipse([-200, -240, 420, 320], fill=LIME + (46,))
    d.ellipse([840, 430, 1380, 920], fill=GREEN + (36,))
    # sun travelling its arc
    ang = math.pi * (0.12 + 0.76 * t)
    sx, sy = 600 + 470 * math.cos(ang), 210 - 150 * math.sin(ang)
    d.ellipse([sx-26, sy-26, sx+26, sy+26], fill=(255, 224, 102, 235))
    d.ellipse([sx-40, sy-40, sx+40, sy+40], outline=(255, 224, 102, 110), width=5)
    # header pills
    d.rounded_rectangle([48, 34, 620, 90], 28, fill=(14,26,10,238), outline=LIME + (90,))
    d.text((72, 48), "ARA 1096 · Urban Agriculture Guide", font=font(25, True), fill=(242,255,224))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x+60, 90], 28, fill=LIME if i == 0 else (255,255,255,20))
        d.text((x+15, 50), lab, font=font(20, True), fill=(22,41,10) if i == 0 else (220,242,196))
    # left: profile controls
    d.rounded_rectangle([48, 128, 430, 702], 30, fill=(14,26,10,225), outline=LIME + (70,), width=2)
    d.text((78, 152), "Your growing profile", font=font(26, True), fill=(255,255,255))
    rows = [("Sun", "6 h", 0.50), ("Space", "2.4 m²", 0.22), ("Water", "6 L/day", 0.30)]
    for i, (lab, val, frac) in enumerate(rows):
        y = 212 + i * 96
        d.text((78, y), lab, font=font(21, True), fill=(205,238,176))
        d.text((400-d.textlength(val, font=font(26, True)), y-4), val, font=font(26, True), fill=LIME)
        d.rounded_rectangle([78, y+38, 400, y+52], 7, fill=(255,255,255,34))
        d.rounded_rectangle([78, y+38, 78 + 322*frac*(0.75+0.25*t), y+52], 7, fill=LIME)
        cx = 78 + 322*frac*(0.75+0.25*t)
        d.ellipse([cx-13, y+32, cx+13, y+58], fill=(255,255,255))
    for i, lab in enumerate(["Pots", "Garden bed"]):
        x = 78 + i * 168
        d.rounded_rectangle([x, 508, x+154, 562], 27, fill=LIME if i == 0 else (255,255,255,18))
        d.text((x+22, 522), lab, font=font(20, True), fill=(22,41,10) if i == 0 else (232,247,210))
    # sprout in a pot, growing with t
    px, py = 240, 692
    d.polygon([(px-46, py-44), (px+46, py-44), (px+34, py), (px-34, py)], fill=(190, 110, 60, 255))
    grow = 26 + 34 * t
    d.line([(px, py-44), (px, py-44-grow)], fill=GREEN, width=7)
    for sgn in (-1, 1):
        ex, ey = px + sgn*(26+16*t), py-58-grow
        d.ellipse([min(px,ex), ey-14, max(px,ex), ey+14], fill=GREEN + (235,))
    # right: best ring + ranking bars
    d.rounded_rectangle([462, 128, 1152, 330], 30, fill=(14,26,10,225), outline=LIME + (90,), width=2)
    d.arc([500, 158, 642, 300], -90, -90 + 360*1.0*(0.6+0.4*t), fill=LIME, width=17)
    d.text((571-d.textlength("100", font=font(50, True))/2, 192), "100", font=font(50, True), fill=(255,255,255))
    d.text((571-d.textlength("SCORE / 100", font=font(14, True))/2, 306), "SCORE / 100", font=font(14, True), fill=(168,201,138))
    d.text((682, 168), "Best match: Radish", font=font(34, True), fill=(255,255,255))
    d.text((682, 218), "cycle 30 days · 12 suggested plants", font=font(21), fill=(205,238,176))
    d.text((682, 254), "The fastest win in the whole catalog.", font=font(21), fill=(232,247,210))
    crops = [("Radish", 100), ("Lettuce", 98), ("Mint", 95), ("Kale", 94), ("Basil", 91), ("Carrot", 85)]
    for i, (lab, v) in enumerate(crops):
        x = 462 + (i % 2) * 352; y = 356 + (i // 2) * 118
        d.rounded_rectangle([x, y, x+338, y+102], 24, fill=(255,255,255,14),
                            outline=LIME + (200,) if i == 0 else (255,255,255,40), width=2)
        d.text((x+22, y+14), lab, font=font(23, True), fill=(255,255,255))
        d.text((x+262, y+8), str(v), font=font(32, True), fill=LIME)
        d.rounded_rectangle([x+22, y+64, x+316, y+80], 8, fill=(255,255,255,30))
        d.rounded_rectangle([x+22, y+64, x+22 + 294*v/100*(0.55+0.45*t), y+80], 8, fill=LIME)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.7).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
