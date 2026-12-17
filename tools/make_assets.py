#!/usr/bin/env python3
"""Generate logo.svg, print.png and demo.gif (PIL). Deterministic, offline."""
import pathlib
from PIL import Image, ImageDraw, ImageFont
ROOT = pathlib.Path(__file__).resolve().parent.parent
ACCENT = (46, 230, 168); ACCENT2 = (184, 255, 94); BG = (6, 35, 26)
TITLE = "ARA 1236"; NAME = 'Maintenance Consultant'; VARIANT = 'diagnosis'
ITEMS = [('M1 CNC mill', 85), ('M2 Air compressor', 28), ('M3 Packaging line', 74), ('M4 Forklift fleet', 11), ('M5 Boiler', 36)]
def font(size, bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        try: return ImageFont.truetype(p, size)
        except OSError: pass
    return ImageFont.load_default()
def frame(progress=1.0):
    img = Image.new("RGB", (1200, 750), BG); d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([880,-220,1420,320], fill=ACCENT+(70,)); d.ellipse([-260,470,320,1010], fill=ACCENT2+(45,))
    d.rounded_rectangle([48,42,1152,708], 28, fill=(255,255,255,18), outline=(255,255,255,55), width=2)
    d.rounded_rectangle([80,72,330,112], 20, outline=ACCENT+(255,), width=2)
    d.text((100,82), "ARA 1236 - 12xx - LOCAL", font=font(19,True), fill=ACCENT2)
    d.text((80,132), TITLE+" - "+NAME, font=font(42,True), fill=(255,255,255))
    d.text((80,192), 'Failure diagnosis rings', font=font(26), fill=(215,208,232))
    # language pills EN/PT/ES
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72; fill=ACCENT+(255,) if i==0 else (255,255,255,25)
        d.rounded_rectangle([x,72,x+60,112],20,fill=fill)
        d.text((x+16,82),lab,font=font(19,True),fill=(20,16,28) if i==0 else (255,255,255))
    y=260
    for i,(label,score) in enumerate(ITEMS):
        yy=y+i*82
        d.rounded_rectangle([80,yy,1120,yy+64],18,fill=(255,255,255,14),outline=(255,255,255,35))
        d.text((104,yy+18),label,font=font(23,True),fill=(255,255,255))
        d.rounded_rectangle([560,yy+24,980,yy+42],9,fill=(255,255,255,35))
        d.rounded_rectangle([560,yy+24,560+int(420*score/100*progress),yy+42],9,fill=ACCENT+(255,))
        d.text((1000,yy+16),str(score),font=font(26,True),fill=ACCENT2)
    d.text((80,668),"127.0.0.1:12360 - EN / PT / ES - local & private",font=font(20),fill=(185,175,205))
    return img
def main():
    assets = ROOT/"assets"; assets.mkdir(exist_ok=True)
    logo = f'''<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#2ee6a8"/><stop offset="1" stop-color="#b8ff5e"/></linearGradient></defs><rect width="256" height="256" rx="52" fill="#06231a"/><circle cx="128" cy="112" r="62" fill="none" stroke="url(#g)" stroke-width="16"/><path d="M70 196h116" stroke="url(#g)" stroke-width="16" stroke-linecap="round"/><text x="128" y="126" text-anchor="middle" font-family="sans-serif" font-size="34" font-weight="bold" fill="#fff">1236</text></svg>\n'''
    (assets/"logo.svg").write_text(logo, encoding="utf-8")
    frame(1.0).save(assets/"print.png")
    frames=[frame(p) for p in (0.15,0.4,0.65,0.85,1.0,1.0)]
    frames[0].save(assets/"demo.gif", save_all=True, append_images=frames[1:], duration=450, loop=0)
    print("assets ok")
if __name__=="__main__": main()
