#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (900x500): o palco de foley
com portinhas, caixas de areia/cascalho/tábuas e a folha de cues da demo
(lida de `ara866 demo --json`); o GIF acende os cues na linha do tempo."""
import json
import os
import random
import subprocess

from PIL import Image, ImageDraw, ImageFont

W, H = 900, 500
PAREDE, TABUA1, TABUA2 = (58, 42, 26), (74, 52, 33), (66, 46, 28)
CREME, TINTA, DOURADO = (246, 236, 212), (58, 42, 24), (217, 164, 65)


def fonte(tamanho, negrito=False):
    nome = "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"
    caminho = f"/usr/share/fonts/truetype/dejavu/{nome}"
    if os.path.exists(caminho):
        return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def portinha(dr, x, y, larg=104, alt=210):
    dr.rounded_rectangle([x, y, x + larg, y + alt], 8, fill=(122, 86, 54),
                         outline=(38, 26, 16), width=5)
    for py in (y + 18, y + alt // 2 + 12):
        dr.rounded_rectangle([x + 16, py, x + larg - 16, py + 74], 5,
                             outline=(74, 52, 33), width=4)
    dr.ellipse([x + larg - 26, y + alt // 2 - 8, x + larg - 10, y + alt // 2 + 8],
               fill=DOURADO, outline=(122, 90, 36), width=2)


def caixa(dr, x, y, larg, tipo, rotulo):
    alt = 86
    if tipo == "areia":
        dr.rectangle([x, y, x + larg, y + alt], fill=(205, 176, 124))
        rng = random.Random(866)
        for _ in range(240):
            px, py = rng.uniform(x + 4, x + larg - 4), rng.uniform(y + 4, y + alt - 4)
            dr.ellipse([px, py, px + 3, py + 3], fill=(230, 207, 158))
    elif tipo == "cascalho":
        dr.rectangle([x, y, x + larg, y + alt], fill=(141, 135, 125))
        rng = random.Random(867)
        for _ in range(90):
            px, py = rng.uniform(x + 4, x + larg - 12), rng.uniform(y + 4, y + alt - 10)
            tom = rng.choice([(154, 149, 140), (125, 120, 111), (176, 170, 159)])
            dr.ellipse([px, py, px + 11, py + 8], fill=tom)
    else:
        for i in range(4):
            cor = (138, 98, 56) if i % 2 == 0 else (117, 82, 46)
            dr.rectangle([x, y + i * alt // 4, x + larg, y + (i + 1) * alt // 4], fill=cor)
    dr.rectangle([x, y, x + larg, y + alt], outline=(93, 65, 40), width=6)
    dr.text((x + larg // 2, y + alt + 16), rotulo, font=fonte(14),
            fill=(232, 213, 174), anchor="mm")


def cena(demo, progresso=1.0):
    im = Image.new("RGB", (W, H), PAREDE)
    dr = ImageDraw.Draw(im)
    for x in range(0, W, 96):  # assoalho/parede de tábuas
        dr.rectangle([x, 0, x + 92, H], fill=TABUA1 if (x // 96) % 2 else TABUA2)
    dr.text((40, 34), "ARA 866 · Foley Studio", font=fonte(27, True), fill=(240, 223, 194))
    dr.text((W - 40, 42), "127.0.0.1:8660", font=fonte(14),
            fill=(201, 171, 124), anchor="ra")
    portinha(dr, 44, 84)
    portinha(dr, W - 148, 84)
    caixa(dr, 196, 196, 150, "areia", "areia")
    caixa(dr, 376, 196, 150, "cascalho", "cascalho")
    caixa(dr, 556, 196, 150, "tabuas", "tábuas")
    # folha de cues pregada
    fx0, fy0, fx1, fy1 = 120, 330, W - 120, 452
    dr.rounded_rectangle([fx0, fy0, fx1, fy1], 4, fill=CREME)
    dr.ellipse([fx0 + 14, fy0 + 10, fx0 + 26, fy0 + 22], fill=(160, 44, 28))
    dr.ellipse([fx1 - 26, fy0 + 10, fx1 - 14, fy0 + 22], fill=(160, 44, 28))
    dr.text(((fx0 + fx1) // 2, fy0 + 30),
            f"Cue sheet — {demo['titulo']} · {demo['total_cues']} cues",
            font=fonte(18, True), fill=TINTA, anchor="mm")
    total = demo["duracao_total_s"]
    linha_y = fy0 + 76
    dr.line([fx0 + 40, linha_y, fx1 - 40, linha_y], fill=(201, 171, 124), width=3)
    cues = [c for cena_ in demo["cenas"] for c in cena_["cues"]]
    for i, cue in enumerate(cues):
        x = fx0 + 40 + (fx1 - fx0 - 80) * cue["tempo_abs_s"] / total
        aceso = i / max(1, len(cues) - 1) <= progresso
        cor = DOURADO if aceso else (190, 170, 140)
        dr.polygon([(x, linha_y - 12), (x + 9, linha_y), (x, linha_y + 12), (x - 9, linha_y)],
                   fill=cor, outline=(122, 90, 36))
        dr.text((x, linha_y + 24), cue["numero"], font=fonte(11),
                fill=TINTA if aceso else (170, 150, 120), anchor="mm")
    dr.text((W // 2, H - 24), "passos, portas e mundos com tralha de casa",
            font=fonte(14), fill=(201, 171, 124), anchor="mm")
    return im


def main():
    raiz = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    saida = subprocess.run([os.path.join(raiz, "bin", "ara866"), "demo", "--json"],
                           capture_output=True, text=True, check=True)
    demo = json.loads(saida.stdout)
    cena(demo).save(os.path.join(raiz, "assets", "print.png"))
    quadros = [cena(demo, i / 17) for i in range(18)] + [cena(demo, 1.0)] * 6
    quadros[0].save(os.path.join(raiz, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)
    print("assets/print.png e assets/demo.gif gerados")


if __name__ == "__main__":
    main()
