#!/usr/bin/env python3
"""Assets do ARA 433 Inventário (820x460, PIL): print.png + demo.gif.

Desenha o arquivo de museu: armário de madeira, placa de latão, gavetas
com puxadores e fichas pautadas com carimbo de procedência. O GIF abre a
gaveta do npm, as fichas sobem uma a uma e o carimbo cai.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
ROOT = os.path.join(os.path.dirname(__file__), "..")
ASSETS = os.path.join(ROOT, "assets")

SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_I = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def font(path, size):
    return ImageFont.truetype(path, size)


def wood(d, box, base=(90, 61, 36), dark=(58, 39, 22), light=(125, 86, 54)):
    x0, y0, x1, y1 = box
    d.rectangle(box, fill=base, outline=dark, width=3)
    for i in range(7):  # veios
        y = y0 + 8 + i * max(6, (y1 - y0 - 14) // 7)
        pts = [(x, y + int(2.2 * math.sin((x + i * 37) / 55.0))) for x in range(x0 + 6, x1 - 5, 14)]
        d.line(pts, fill=light, width=1)


def brass_pull(d, cx, cy, w=54):
    d.rounded_rectangle([cx - w // 2, cy - 6, cx + w // 2, cy + 6], 6,
                        fill=(201, 162, 75), outline=(138, 109, 42), width=2)
    d.line([(cx - w // 2 + 5, cy - 3), (cx + w // 2 - 5, cy - 3)], fill=(240, 216, 150), width=2)


def label_holder(d, cx, cy, text, sub):
    d.rectangle([cx - 62, cy - 20, cx + 62, cy + 20], fill=(243, 234, 210),
                outline=(138, 109, 42), width=2)
    d.text((cx, cy - 9), sub, font=font(SERIF, 9), fill=(122, 103, 66), anchor="mm")
    d.text((cx, cy + 8), text, font=font(SERIF_B, 15), fill=(58, 44, 24), anchor="mm")


def ficha(d, x, y, w, h, eco, name, ver, lic, tombo, stamp, stamp_color, rise=0):
    y -= rise
    d.rectangle([x + 4, y + 5, x + w + 4, y + h + 5], fill=(30, 20, 10))
    d.rectangle([x, y, x + w, y + h], fill=(247, 240, 218), outline=(203, 189, 147), width=1)
    for ly in range(y + 52, y + h - 8, 21):  # pauta
        d.line([(x + 8, ly), (x + w - 8, ly)], fill=(221, 208, 171), width=1)
    d.line([(x + 30, y + 6), (x + 30, y + h - 6)], fill=(196, 110, 96), width=1)  # margem
    d.text((x + w - 10, y + 10), "tombo " + tombo, font=font(MONO, 10),
           fill=(122, 103, 66), anchor="ra")
    d.text((x + 40, y + 10), eco, font=font(SERIF, 10), fill=(138, 109, 42))
    d.text((x + 40, y + 24), name, font=font(SERIF_B, 17), fill=(46, 33, 20))
    d.text((x + 40, y + 56), "versão  " + ver, font=font(MONO, 12), fill=(70, 54, 32))
    d.text((x + 40, y + 77), "licença " + lic, font=font(MONO, 12), fill=(70, 54, 32))
    # carimbo rotacionado
    sw, sh = 128, 26
    stamp_img = Image.new("RGBA", (sw + 8, sh + 8), (0, 0, 0, 0))
    sd = ImageDraw.Draw(stamp_img)
    sd.rounded_rectangle([3, 3, sw + 3, sh + 3], 3, outline=stamp_color + (225,), width=3)
    sd.text(((sw + 8) / 2, (sh + 8) / 2), stamp, font=font(MONO_B, 11),
            fill=stamp_color + (225,), anchor="mm")
    stamp_img = stamp_img.rotate(7, expand=True, resample=Image.BICUBIC)
    return stamp_img, (x + w - stamp_img.width - 8, y + h - stamp_img.height - 6)


FICHAS = [
    ("N P M", "react", "18.3.1 · fixa", "MIT", "433.014", "PROCEDÊNCIA OK", (63, 92, 57)),
    ("N P M", "pacote-orfa", "0.9.0 · fixa", "não declarada", "433.013", "SEM LICENÇA", (168, 58, 46)),
    ("P Y P I", "flask", ">=3.0 · não fixa", "não declarada", "433.016", "SEM LICENÇA", (168, 58, 46)),
]


def frame(t):
    """t em [0,1]: gaveta abre, fichas sobem, carimbos caem."""
    img = Image.new("RGB", (W, H), (46, 33, 24))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(0, H, 6):  # parede
        d.line([(0, y), (W, y)], fill=(51, 38, 26), width=2)
    # armário
    wood(d, (36, 22, 784, 438))
    d.rectangle([36, 22, 784, 42], fill=(109, 74, 44), outline=(58, 39, 22), width=2)
    # placa de latão
    d.rounded_rectangle([255, 54, 565, 102], 4, fill=(201, 162, 75),
                        outline=(138, 109, 42), width=2)
    for sx in (270, 550):
        d.ellipse([sx - 5, 73, sx + 5, 83], fill=(160, 128, 52), outline=(120, 94, 36))
    d.text((410, 72), "ARA 433 · INVENTÁRIO", font=font(SERIF_B, 19),
           fill=(58, 44, 16), anchor="mm")
    d.text((410, 92), "cada componente, com sua ficha", font=font(SERIF_I, 13),
           fill=(84, 64, 26), anchor="mm")
    # etiqueta de prateleira
    d.rectangle([170, 114, 650, 146], fill=(243, 234, 210), outline=(203, 189, 147))
    for sx in (184, 636):
        d.ellipse([sx - 5, 120, sx + 5, 130], fill=(201, 162, 75), outline=(138, 109, 42))
    d.text((410, 130), "colecao-exemplo · 19 fichas · licença 7/19 · versão fixa 17/19",
           font=font(SERIF, 14), fill=(58, 44, 24), anchor="mm")
    # gavetas
    drawers = [("npm · 8", "gaveta"), ("Go · 3", "gaveta"),
               ("PyPI · 4", "gaveta"), ("Cargo · 4", "gaveta")]
    open_i = 0
    for i, (name, sub) in enumerate(drawers):
        x = 64 + i * 176
        drop = int(10 * min(1.0, t * 3)) if i == open_i else 0
        wood(d, (x, 160 + drop, x + 160, 232 + drop),
             base=(107, 71, 42) if i != open_i else (117, 80, 46))
        label_holder(d, x + 80, 186 + drop, name, sub)
        brass_pull(d, x + 80, 218 + drop)
    # bandeja da gaveta aberta com fichas
    d.rectangle([56, 252, 764, 424], fill=(61, 42, 23), outline=(46, 30, 15), width=3)
    d.rectangle([56, 252, 764, 264], fill=(40, 27, 14))
    for i, f in enumerate(FICHAS):
        local = max(0.0, min(1.0, t * 2.2 - 0.25 - i * 0.22))
        rise = int(46 * (1 - local))
        if local <= 0:
            continue
        stamp_img, pos = ficha(d, 76 + i * 232, 282, 212, 128, *f, rise=rise)
        if local > 0.75:  # carimbo cai no fim
            img.paste(stamp_img, pos, stamp_img)
            d = ImageDraw.Draw(img, "RGBA")
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    frame(1.0).save(os.path.join(ASSETS, "print.png"))
    frames = [frame(t / 23) for t in range(24)]
    frames += [frames[-1]] * 8  # pausa no fim
    frames[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("print.png e demo.gif escritos em", ASSETS)


if __name__ == "__main__":
    main()
