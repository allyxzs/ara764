#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): caixa-preta laranja
aberta sobre mesa escura de investigação, fita de gravação desenrolando
com a timeline do incidente e etiquetas de evidência. O GIF faz a fita
avançar e os eventos acenderem um a um."""
from PIL import Image, ImageDraw, ImageFont
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460

LARANJA = (242, 92, 5)
LARANJA_CLARO = (255, 122, 26)
LARANJA_ESCURO = (138, 47, 0)
CREME = (255, 244, 224)
MESA = (29, 26, 22)
FITA = (16, 14, 12)

EVENTOS = [("14:02", "deploy", (203, 191, 168)),
           ("14:09", "sintoma", (232, 200, 50)),
           ("14:19", "deteccao", LARANJA_CLARO),
           ("14:31", "diagnostico", (232, 200, 50)),
           ("15:05", "mitigacao", (127, 176, 105)),
           ("15:52", "recuperacao", (127, 176, 105)),
           ("16:40", "resolucao", (127, 176, 105))]


def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if negrito
             else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
             "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


def rebite(d, x, y, r=7):
    d.ellipse([x - r, y - r, x + r, y + r], fill=(255, 179, 122), outline=LARANJA_ESCURO, width=2)
    d.ellipse([x - r // 2, y - r // 2, x, y], fill=CREME)


def etiqueta(d, x, y, texto, cor, angulo=0):
    tag = Image.new("RGBA", (210, 64), (0, 0, 0, 0))
    td = ImageDraw.Draw(tag)
    td.polygon([(0, 0), (182, 0), (210, 18), (210, 64), (0, 64)], fill=cor + (255,))
    td.ellipse([10, 10, 26, 26], fill=MESA + (255,), outline=(160, 125, 20, 255), width=3)
    td.text((40, 14), "EVIDENCIA", font=fonte(12, True), fill=(58, 44, 0, 255))
    td.text((40, 34), texto, font=fonte(14, True), fill=(58, 44, 0, 255))
    if angulo:
        tag = tag.rotate(angulo, expand=True, resample=Image.BICUBIC)
    return tag, (x, y)


def cena(quadro=99):
    img = Image.new("RGB", (W, H), MESA)
    d = ImageDraw.Draw(img)
    # tábuas da mesa de investigação
    for y in range(0, H, 58):
        d.line([0, y, W, y], fill=(38, 33, 27), width=3)
    for x in range(0, W, 210):
        d.line([x, 0, x, H], fill=(24, 21, 18), width=2)

    # tampa aberta atrás da caixa
    d.polygon([(150, 150), (205, 52), (615, 52), (670, 150)],
              fill=(214, 78, 0), outline=LARANJA_ESCURO, width=3)
    d.polygon([(185, 138), (228, 70), (592, 70), (635, 138)],
              fill=(120, 42, 0))
    d.text((410, 104), "ARA 764", font=fonte(30, True), fill=CREME, anchor="mm")

    # corpo da caixa laranja internacional
    d.rounded_rectangle([120, 140, 700, 330], radius=16, fill=LARANJA,
                        outline=LARANJA_ESCURO, width=4)
    d.rectangle([120, 196, 700, 238], fill=(42, 20, 0))
    d.text((410, 217), "NAO APAGUE - NAO CULPE - APRENDA",
           font=fonte(19, True), fill=LARANJA_CLARO, anchor="mm")
    d.text((410, 168), "CAIXA-PRETA DE INCIDENTES", font=fonte(26, True),
           fill=(42, 20, 0), anchor="mm")
    d.text((410, 272), "POSTMORTEM ASSISTANT", font=fonte(20, True),
           fill=(42, 20, 0), anchor="mm")
    d.text((380, 300), "nota 84/100 - MTTD 17 - MTTM 46 - MTTR 158",
           font=fonte(16), fill=(90, 38, 0), anchor="mm")
    for x, y in [(142, 162), (678, 162), (142, 308), (678, 308)]:
        rebite(d, x, y)
    # fechos
    for x in (240, 556):
        d.rounded_rectangle([x, 128, x + 24, 158], radius=4,
                            fill=(90, 38, 0), outline=LARANJA_ESCURO, width=2)

    # fita de gravação desenrolando da caixa, eventos acendendo
    d.rounded_rectangle([52, 348, 768, 424], radius=8, fill=FITA, outline=(74, 66, 56), width=2)
    for x in range(66, 760, 26):  # perfurações
        d.rectangle([x, 356, x + 9, 362], fill=(58, 52, 44))
        d.rectangle([x, 410, x + 9, 416], fill=(58, 52, 44))
    d.line([70, 386, 750, 386], fill=LARANJA, width=4)
    n = len(EVENTOS)
    for i, (hora, tipo, cor) in enumerate(EVENTOS):
        x = 92 + i * (636 // (n - 1))
        aceso = quadro > i
        r = 11 if aceso else 7
        d.ellipse([x - r, 386 - r, x + r, 386 + r],
                  fill=cor if aceso else (70, 62, 52), outline=FITA, width=2)
        if aceso:
            d.text((x, 368), hora, font=fonte(13, True), fill=CREME, anchor="mm")
            d.text((x, 404), tipo, font=fonte(11), fill=(201, 168, 106), anchor="mm")
    # cabeçote de leitura avança pela fita no GIF
    if quadro < 99:
        hx = 70 + min(quadro, 11) * 62
        d.polygon([(hx, 344), (hx + 18, 344), (hx + 9, 364)], fill=CREME)
        d.line([hx + 9, 364, hx + 9, 424], fill=CREME, width=2)

    # etiquetas de evidência sobre a mesa
    for tag, pos in [etiqueta(d, 26, 66, "acao vencida", (243, 163, 74), 5),
                     etiqueta(d, 596, 250, "sem dono", (243, 211, 74), -6)]:
        img.paste(tag, pos, tag)
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=99).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
