<p align="center"><img src="assets/demo.gif" alt="ARA 144 Economia Essencial em ação: a demanda deslocando e o equilíbrio subindo" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 144" width="110"></p>

<h1 align="center">ARA 144 · Economia Essencial</h1>

<p align="center"><b>Oferta, demanda, inflação e escolhas.</b><br>
Arraste os sliders, desloque as curvas e veja o preço de equilíbrio se
mover — com elasticidade, excedentes, imposto e peso morto calculados
na hora. Tudo offline, na sua máquina.</p>

<p align="center"><img src="assets/print.png" alt="Print do dashboard azul financeiro com as curvas de oferta e demanda" width="820"></p>

## O que ele faz

- **Curvas de oferta e demanda** interativas: sliders deslocam demanda,
  oferta e imposto; o ponto de equilíbrio (preço e quantidade) se move
  ao vivo, com números grandes.
- **Cenários prontos** em pílulas: mercado calmo, “virou moda”
  (+demanda), safra recorde (+oferta) e imposto de R$ 5.
- **Elasticidades e excedentes** do consumidor e do produtor, com
  leitura em português claro do que os números significam.
- **Imposto por unidade**: quem paga de fato (incidência), receita do
  governo e o peso morto — as trocas que deixam de acontecer.
- **Inflação**: quanto R$ 1.000 parados valerão em poder de compra
  daqui a 10 anos, conforme a taxa.
- **CLI + API JSON** locais, sem conta, sem nuvem, sem telemetria.

> **Ressalva educacional:** o modelo linear de oferta e demanda isola
> a intuição central da microeconomia. Mercados reais têm atritos,
> informação imperfeita, poder de mercado e gente de verdade. Este
> agente é para aprender — **não é recomendação de investimento** nem
> previsão de preços.

## Demonstração

Saída real de `./bin/ara144 demo` (determinística, offline):

```text
ARA 144 · Economia Essencial — demonstração (mercado fictício, 2026-12-16)
Demanda Qd = 120 - 2·P · Oferta Qs = -20 + 3·P

Equilíbrio: preço R$ 28.00 · quantidade 64 unidades
Elasticidade da demanda no equilíbrio: -0.88
Excedente do consumidor: R$ 1024.00 · do produtor: R$ 682.67

Choque de demanda (+30, ex.: virou moda): preço R$ 34.00 · quantidade 82
Imposto de R$ 5/unidade: consumidor paga R$ 31.00, produtor recebe R$ 26.00,
  quantidade cai para 58, receita R$ 290.00, peso morto R$ 15.00

Inflação de 5% ao ano por 10 anos:
  R$ 1.000 guardados valerão R$ 613.91 em poder de compra de hoje
  o que custa R$ 100 hoje custará R$ 162.89
```

<p align="center"><img src="assets/grafico.svg" alt="Curvas de oferta e demanda com o equilíbrio marcado, geradas pelo próprio código" width="820"></p>

## Como rodar

Requer Go 1.22+. Zero dependências.

```sh
./bin/ara144 demo                          # demonstração
./bin/ara144 simular exemplo/mercado.json  # equilíbrio do exemplo
./bin/ara144 grafico assets/grafico.svg    # regenera o gráfico
./bin/ara144 serve                         # http://127.0.0.1:1440/
make check                                 # testes + gráfico byte a byte
```

O mercado é `{"demanda": {"intercepto": 120, "inclinacao": 2},
"oferta": {"intercepto": -20, "inclinacao": 3}, "imposto": 5}`, ou
seja, Qd = 120 − 2P e Qs = −20 + 3P.

## API local (127.0.0.1:1440)

| Rota | Descrição |
| --- | --- |
| `GET /` | página das curvas interativas |
| `GET /api/health` | `{"ok":true,"agente":"ara144","porta":1440}` |
| `GET /api/demo` | demonstração em JSON |
| `POST /api/simular` | equilíbrio/elasticidades/excedentes/imposto do mercado enviado |

## Testes

```sh
go test ./... -count=1   # 10 testes: núcleo, imposto, inflação e servidor
```

## Privacidade

Servidor só em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria.
Nenhum dado sai desta máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
