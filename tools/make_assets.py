#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 612.

Cena: prancheta de recepção à esquerda (folha da Oficina de Cerâmica)
e móvel de gavetas à direita; no GIF as fichas da demo caem uma a uma
na gaveta certa (CRM + planilha / Revisão / Duplicadas).
Dados reais da demo: 8 fichas, 3 CRM+planilha, 4 revisão, 1 duplicada.
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460

FICHAS = [  # (nome, gaveta) — ordem e destino reais da demo
    ("Marina Duarte", "crm"),
    ("Paulo Serra", "crm"),
    ("Marina Duarte", "duplicada"),
    ("Lia Prado", "revisao"),
    ("(sem nome)", "revisao"),
    ("Theo Ramos", "revisao"),
    ("Bia Lemos", "crm"),
    ("Caio Melo", "revisao"),
]
CORES = {"crm": (46, 125, 91), "revisao": (179, 84, 63), "duplicada": (201, 162, 39)}
GAVETAS = [("crm", "CRM + planilha"), ("revisao", "Revisão"), ("duplicada", "Duplicadas")]


def fonte(tamanho, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for nome in nomes:
        try:
            return ImageFont.truetype(nome, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


def cena(quantas, pulso=0):
    img = Image.new("RGB", (L, A), (93, 70, 48))
    d = ImageDraw.Draw(img)
    for x in range(0, L, 90):  # tábuas do balcão
        d.line([(x, 0), (x, A)], fill=(85, 64, 43), width=3)
    d.text((L // 2, 26), "Recepção · Formulários Vivos", font=fonte(27, True),
           fill=(243, 231, 207), anchor="mm")
    d.text((L // 2, 54), "ARA 612 — cada resposta cai na gaveta certa",
           font=fonte(15), fill=(230, 217, 189), anchor="mm")

    # Prancheta
    d.rounded_rectangle([36, 84, 386, 428], 14, fill=(164, 113, 63), outline=(117, 80, 31), width=4)
    d.rounded_rectangle([58, 112, 364, 406], 3, fill=(255, 253, 244))
    for y in range(150, 400, 28):
        d.line([(66, y), (356, y)], fill=(232, 224, 200), width=1)
    d.rounded_rectangle([146, 68, 276, 108], 10, fill=(185, 185, 185), outline=(111, 111, 111), width=3)
    d.ellipse([196, 76, 226, 106], fill=(232, 232, 232), outline=(111, 111, 111), width=3)
    d.text((74, 128), "Inscrição — Oficina de Cerâmica", font=fonte(15, True), fill=(51, 39, 26))
    campos = ["Nome completo *", "E-mail *", "Telefone", "Turma: manhã/tarde/noite *",
              "Vagas (1 a 4) *", "Receber novidades"]
    for i, campo in enumerate(campos):
        d.text((76, 164 + i * 28), campo, font=fonte(14), fill=(80, 62, 40))
    d.rounded_rectangle([76, 348, 346, 390], 8, fill=(46, 125, 91))
    d.text((211, 369), "CARIMBAR E ARQUIVAR", font=fonte(15, True),
           fill=(255, 248, 234), anchor="mm")

    # Móvel de gavetas
    d.rounded_rectangle([420, 84, 784, 428], 12, fill=(94, 68, 41), outline=(76, 56, 32), width=4)
    visiveis = FICHAS[:quantas]
    for gi, (chave, rotulo) in enumerate(GAVETAS):
        y = 102 + gi * 108
        d.rounded_rectangle([438, y, 766, y + 96], 8, fill=(138, 106, 68), outline=(76, 56, 32), width=3)
        d.rounded_rectangle([452, y + 10, 452 + 10 + d.textlength(rotulo, font=fonte(15)) + 16, y + 38],
                            3, fill=(247, 241, 227), outline=(184, 166, 126), width=1)
        d.text((462, y + 24), rotulo, font=fonte(15), fill=(51, 39, 26), anchor="lm")
        total = sum(1 for _, g in visiveis if g == chave)
        d.text((700, y + 24), str(total), font=fonte(22, True), fill=(243, 231, 207), anchor="mm")
        d.arc([716, y + 8, 758, y + 42], 0, 180, fill=(61, 44, 23), width=4)
        nomes = [n for n, g in visiveis if g == chave]
        for fi, nome in enumerate(nomes[:3]):
            fy = y + 46 + fi * 16
            d.rectangle([452, fy, 752, fy + 14], fill=(255, 253, 244))
            d.rectangle([452, fy, 458, fy + 14], fill=CORES[chave])
            d.text((464, fy + 7), nome, font=fonte(11), fill=(51, 39, 26), anchor="lm")
        if len(nomes) > 3:
            d.text((464, y + 46 + 3 * 16 + 6), f"+ {len(nomes) - 3} ficha(s)…",
                   font=fonte(11), fill=(243, 231, 207), anchor="lm")
    if pulso:  # carimbo da recepção girando nos quadros finais
        import math
        cx, cy = 211, 300
        for k in range(8):
            ang = math.radians(pulso * 30 + k * 45)
            d.line([(cx, cy), (cx + 26 * math.cos(ang), cy + 26 * math.sin(ang))],
                   fill=(179, 84, 63), width=4)
        d.ellipse([cx - 9, cy - 9, cx + 9, cy + 9], fill=(179, 84, 63))
    d.text((L // 2, 446), f"{quantas} de 8 fichas arquivadas · 37,5% válidas na demo",
           font=fonte(13), fill=(230, 217, 189), anchor="mm")
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(len(FICHAS)).save(assets / "print.png")
    quadros = [cena(n) for n in range(len(FICHAS) + 1)] + [cena(len(FICHAS), p) for p in (1, 2, 3)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=650, loop=0)
    print(f"print.png e demo.gif ({len(quadros)} quadros) em {assets}")


if __name__ == "__main__":
    main()
