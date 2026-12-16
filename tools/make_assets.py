#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 144 (PIL, determinístico).

Cena: dashboard azul financeiro com as curvas oferta/demanda como
herói; no GIF, a demanda desloca para a direita e o equilíbrio sobe.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
W, H = 1280, 800
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
SANS_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"

FUNDO = (4, 16, 30)
VIDRO = (8, 36, 64)
BORDA = (30, 90, 140)
TEXTO = (234, 244, 255)
SUAVE = (141, 184, 221)
AZUL = (56, 189, 248)
VERDE = (52, 211, 153)
AMARELO = (250, 204, 21)


def fonte(tamanho, negrito=False):
    return ImageFont.truetype(SANS_B if negrito else SANS, tamanho)


def cena(deslocamento=0):
    img = Image.new("RGB", (W, H), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([780, -280, 1500, 260], fill=(11, 58, 102, 110))
    d.text((48, 36), "144", font=fonte(54, True), fill=AZUL)
    d.text((178, 46), "Economia Essencial", font=fonte(33, True), fill=TEXTO)
    d.text((180, 92), "Oferta, demanda, inflação e escolhas",
           font=fonte(18), fill=SUAVE)
    for i, rotulo in enumerate(["mercado calmo", "virou moda", "safra recorde"]):
        x = 800 + i * 148
        ativo = i == (1 if deslocamento > 25 else 0)
        d.rounded_rectangle([x, 52, x + 138, 92], radius=20,
                            fill=AZUL if ativo else (8, 40, 69), outline=BORDA)
        d.text((x + 69, 72), rotulo, font=fonte(14, ativo),
               fill=(4, 24, 44) if ativo else (214, 236, 255), anchor="mm")
    d.rounded_rectangle([40, 150, 840, 750], radius=24, fill=VIDRO,
                        outline=BORDA, width=2)
    d.text((70, 176), "CURVAS DE OFERTA E DEMANDA", font=fonte(15, True),
           fill=(125, 211, 252))
    # eixos: quantidade 0..180 -> x 110..800; preço 0..80 -> y 690..230
    def px(q):
        return 110 + q / 180 * 690

    def py(p):
        return 690 - p / 80 * 460

    d.line([110, 690, 800, 690], fill=(30, 58, 86), width=2)
    d.line([110, 690, 110, 230], fill=(30, 58, 86), width=2)
    a = 120 + deslocamento
    d.line([px(0), py(a / 2), px(a), py(0)], fill=AZUL, width=5)
    d.line([px(0), py(20 / 3), px(190), py(70)], fill=VERDE, width=5)
    preco = (a + 20) / 5
    qtd = a - 2 * preco
    ex, ey = px(qtd), py(preco)
    for x in range(int(ex), 110, -12):
        d.line([x, ey, x - 6, ey], fill=AMARELO, width=2)
    for y in range(int(ey), 690, 12):
        d.line([ex, y, ex, y + 6], fill=AMARELO, width=2)
    d.ellipse([ex - 11, ey - 11, ex + 11, ey + 11], fill=AMARELO,
              outline=FUNDO, width=3)
    d.text((px(96), py(66)), "demanda", font=fonte(19, True), fill=AZUL)
    d.text((px(138), py(56)), "oferta", font=fonte(19, True), fill=VERDE)
    d.rounded_rectangle([870, 150, 1240, 750], radius=24, fill=VIDRO,
                        outline=BORDA, width=2)
    d.text((905, 182), "EQUILÍBRIO", font=fonte(15, True), fill=(125, 211, 252))
    d.text((905, 222), f"R$ {preco:.2f}".replace(".", ","),
           font=fonte(58, True), fill=AMARELO)
    d.text((905, 300), "preço de equilíbrio", font=fonte(16), fill=SUAVE)
    d.text((905, 352), f"{qtd:.0f} un.", font=fonte(58, True), fill=TEXTO)
    d.text((905, 430), "quantidade negociada", font=fonte(16), fill=SUAVE)
    linhas = ["Arraste os sliders e veja", "o ponto amarelo se mover:",
              "mais demanda sobe preço e", "quantidade; mais oferta", "faz o contrário."]
    for i, linha in enumerate(linhas):
        d.text((905, 510 + i * 32), linha, font=fonte(19),
               fill=(214, 236, 255))
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena(0).save(os.path.join(ASSETS, "print.png"))
    quadros = [cena(int(50 * i / 15)).resize((820, 513)) for i in range(16)]
    quadros += [cena(50).resize((820, 513))] * 2
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=130, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()
