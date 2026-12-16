// pagina.go — página do ARA 144: azul financeiro escuro, vidro, neon
// azul, curvas de oferta/demanda como herói e sliders que as deslocam.
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 144 · Economia Essencial</title>
<style>
  * { box-sizing: border-box; margin: 0; }
  body { font-family: system-ui, sans-serif; color: #eaf4ff; min-height: 100vh;
    padding: 28px clamp(16px, 4vw, 48px) 48px;
    background: radial-gradient(900px 500px at 85% -10%, #0b3a66 0%, transparent 60%),
                radial-gradient(700px 500px at -10% 110%, #082845 0%, transparent 55%),
                #04101e; }
  header { display: flex; flex-wrap: wrap; gap: 14px; align-items: center;
    justify-content: space-between; margin-bottom: 20px; }
  .marca { display: flex; gap: 14px; align-items: center; }
  .num { font-size: 42px; font-weight: 800; color: #38bdf8;
    text-shadow: 0 0 26px rgba(56,189,248,.6); }
  h1 { font-size: 26px; }
  .sub { color: #8db8dd; font-size: 14px; }
  .pilulas { display: flex; gap: 8px; flex-wrap: wrap; }
  .pilula { border: 1px solid rgba(56,189,248,.4); background: rgba(8,40,69,.6);
    color: #d6ecff; padding: 8px 16px; border-radius: 999px; cursor: pointer; font-size: 13px; }
  .pilula:hover { box-shadow: 0 0 16px rgba(56,189,248,.5); }
  .grade { display: grid; grid-template-columns: 1.35fr 1fr; gap: 20px; }
  @media (max-width: 940px) { .grade { grid-template-columns: 1fr; } }
  .vidro { background: linear-gradient(160deg, rgba(13,58,102,.55), rgba(4,24,44,.7));
    border: 1px solid rgba(56,189,248,.25); border-radius: 24px; padding: 24px;
    backdrop-filter: blur(14px); box-shadow: 0 18px 40px rgba(0,0,0,.4); }
  .vidro h2 { font-size: 15px; letter-spacing: 2px; text-transform: uppercase;
    color: #7dd3fc; margin-bottom: 14px; }
  svg.grafico { width: 100%; height: auto; display: block; }
  .numeros { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 8px; }
  .numero { background: rgba(4,16,30,.55); border: 1px solid rgba(56,189,248,.18);
    border-radius: 16px; padding: 16px; }
  .numero b { font-size: 38px; display: block; color: #fff; }
  .numero span { font-size: 12.5px; color: #8db8dd; }
  .numero.destaque b { color: #facc15; text-shadow: 0 0 18px rgba(250,204,21,.45); }
  label { display: block; font-size: 13.5px; color: #a9cdec; margin: 16px 0 6px; }
  label b { color: #fff; float: right; }
  input[type=range] { width: 100%; accent-color: #38bdf8; }
  input[type=range].verde { accent-color: #34d399; }
  input[type=range].amarelo { accent-color: #facc15; }
  .leitura { margin-top: 18px; line-height: 1.65; color: #d6ecff; font-size: 15px;
    border-top: 1px dashed rgba(56,189,248,.3); padding-top: 16px; }
  .cartoes { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 14px; margin-top: 20px; }
  .cartao b { font-size: 27px; display: block; margin: 6px 0 4px; }
  .cartao small { color: #8db8dd; line-height: 1.55; display: block; }
  .cartao .rotulo { color: #7dd3fc; font-size: 12.5px; letter-spacing: 1.5px;
    text-transform: uppercase; }
  footer { margin-top: 28px; color: #5b82a6; font-size: 13px; line-height: 1.6; }
</style>
</head>
<body>
<header>
  <div class="marca"><div class="num">144</div>
    <div><h1>Economia Essencial</h1>
    <div class="sub">Oferta, demanda, inflação e escolhas — arraste e veja o equilíbrio se mover</div></div>
  </div>
  <nav class="pilulas">
    <button class="pilula" data-cenario="normal">mercado calmo</button>
    <button class="pilula" data-cenario="moda">virou moda (+demanda)</button>
    <button class="pilula" data-cenario="safra">safra recorde (+oferta)</button>
    <button class="pilula" data-cenario="imposto">imposto de R$ 5</button>
  </nav>
</header>

<div class="grade">
  <section class="vidro">
    <h2>Curvas de oferta e demanda</h2>
    <svg class="grafico" viewBox="0 0 760 520" role="img" aria-label="Gráfico de oferta e demanda">
      <line x1="80" y1="460" x2="720" y2="460" stroke="#1e3a56" stroke-width="2"/>
      <line x1="80" y1="460" x2="80" y2="40" stroke="#1e3a56" stroke-width="2"/>
      <line id="guia-q" stroke="#facc15" stroke-width="1.5" stroke-dasharray="5 5"/>
      <line id="guia-p" stroke="#facc15" stroke-width="1.5" stroke-dasharray="5 5"/>
      <path id="curva-demanda" fill="none" stroke="#38bdf8" stroke-width="4" stroke-linecap="round"/>
      <path id="curva-oferta" fill="none" stroke="#34d399" stroke-width="4" stroke-linecap="round"/>
      <circle id="ponto" r="9" fill="#facc15" stroke="#04101e" stroke-width="3"/>
      <text x="560" y="80" fill="#38bdf8" font-size="17" font-weight="bold">demanda</text>
      <text x="600" y="150" fill="#34d399" font-size="17" font-weight="bold">oferta</text>
      <text x="620" y="492" fill="#7aa7cc" font-size="14">quantidade →</text>
      <text x="24" y="250" fill="#7aa7cc" font-size="14" transform="rotate(-90 24 250)">preço (R$) →</text>
    </svg>
  </section>

  <section class="vidro">
    <h2>Equilíbrio</h2>
    <div class="numeros">
      <div class="numero destaque"><b id="n-preco">—</b><span>preço de equilíbrio</span></div>
      <div class="numero destaque"><b id="n-qtd">—</b><span>quantidade negociada</span></div>
    </div>
    <label>Demanda (intercepto a) <b id="rot-a"></b></label>
    <input type="range" id="in-a" min="60" max="200" step="5" value="120">
    <label>Oferta (intercepto c) <b id="rot-c"></b></label>
    <input type="range" class="verde" id="in-c" min="-60" max="40" step="5" value="-20">
    <label>Imposto por unidade <b id="rot-t"></b></label>
    <input type="range" class="amarelo" id="in-t" min="0" max="15" step="1" value="0">
    <p class="leitura" id="leitura"></p>
  </section>
</div>

<section class="cartoes">
  <article class="vidro cartao"><span class="rotulo">Elasticidade da demanda</span>
    <b id="c-elasticidade">—</b>
    <small>Se o preço subir 1%, a quantidade cai esse tanto em %. Perto de zero: bem essencial. Longe: dá para trocar.</small></article>
  <article class="vidro cartao"><span class="rotulo">Excedente do consumidor</span>
    <b id="c-ec">—</b>
    <small>Quanto os compradores ganham pagando menos do que pagariam no limite.</small></article>
  <article class="vidro cartao"><span class="rotulo">Excedente do produtor</span>
    <b id="c-ep">—</b>
    <small>Quanto os vendedores ganham recebendo mais do que o mínimo que aceitariam.</small></article>
  <article class="vidro cartao"><span class="rotulo">Inflação: R$ 1.000 em 10 anos</span>
    <b id="c-inflacao">—</b>
    <label>Inflação anual <b id="rot-inflacao">5%</b></label>
    <input type="range" class="amarelo" id="in-inflacao" min="0" max="15" step="0.5" value="5">
    <small>Poder de compra restante de R$ 1.000 parados, em reais de hoje.</small></article>
</section>

<footer>ARA 144 · roda só em 127.0.0.1:1440 · <b>conteúdo educacional</b>: o modelo linear isola a intuição de oferta e demanda; mercados reais têm atritos, informação imperfeita e gente de verdade. Não é recomendação de investimento.</footer>

<script>
const $ = (id) => document.getElementById(id);
const px = (q) => 80 + (q / 180) * 640;
const py = (p) => 460 - (p / 80) * 420;
const moeda = (v) => "R$ " + v.toFixed(2).replace(".", ",");

async function simular() {
  const a = Number($("in-a").value), c = Number($("in-c").value), t = Number($("in-t").value);
  $("rot-a").textContent = a; $("rot-c").textContent = c;
  $("rot-t").textContent = moeda(t);
  // curvas: demanda Q=a-2P (P de 0..a/2), oferta Q=c+3P
  $("curva-demanda").setAttribute("d",
    "M " + px(0) + " " + py(a / 2) + " L " + px(a) + " " + py(0));
  const pOferta0 = Math.max(0, -c / 3);
  $("curva-oferta").setAttribute("d",
    "M " + px(Math.max(0, c)) + " " + py(pOferta0) + " L " + px(c + 3 * 70) + " " + py(70));
  const r = await fetch("/api/simular", { method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ demanda: { intercepto: a, inclinacao: 2 },
      oferta: { intercepto: c, inclinacao: 3 }, imposto: t }) });
  const d = await r.json();
  if (d.erro) { $("leitura").textContent = d.erro; return; }
  const preco = t > 0 ? d.preco_consumidor : d.preco_equilibrio;
  const qtd = t > 0 ? d.quantidade_com_imposto : d.quantidade_equilibrio;
  $("n-preco").textContent = moeda(preco);
  $("n-qtd").textContent = qtd.toFixed(0) + " un.";
  const ex = px(qtd), ey = py(preco);
  $("ponto").setAttribute("cx", ex); $("ponto").setAttribute("cy", ey);
  $("guia-q").setAttribute("x1", ex); $("guia-q").setAttribute("y1", ey);
  $("guia-q").setAttribute("x2", ex); $("guia-q").setAttribute("y2", 460);
  $("guia-p").setAttribute("x1", 80); $("guia-p").setAttribute("y1", ey);
  $("guia-p").setAttribute("x2", ex); $("guia-p").setAttribute("y2", ey);
  $("c-elasticidade").textContent = d.elasticidade_demanda.toFixed(2).replace(".", ",");
  $("c-ec").textContent = moeda(d.excedente_consumidor);
  $("c-ep").textContent = moeda(d.excedente_produtor);
  $("leitura").textContent = d.leitura + (t > 0
    ? " Com o imposto, o produtor recebe " + moeda(d.preco_produtor) +
      ", a receita é " + moeda(d.receita_imposto) +
      " e o peso morto, " + moeda(d.peso_morto) + "."
    : "");
}

function inflacao() {
  const taxa = Number($("in-inflacao").value);
  $("rot-inflacao").textContent = taxa.toFixed(1).replace(".", ",") + "%";
  const real = 1000 / Math.pow(1 + taxa / 100, 10);
  $("c-inflacao").textContent = moeda(real);
}

const cenarios = {
  normal: [120, -20, 0], moda: [170, -20, 0],
  safra: [120, 25, 0], imposto: [120, -20, 5],
};
document.querySelectorAll("[data-cenario]").forEach(b => b.onclick = () => {
  const [a, c, t] = cenarios[b.dataset.cenario];
  $("in-a").value = a; $("in-c").value = c; $("in-t").value = t;
  simular();
});
["in-a", "in-c", "in-t"].forEach(id => $(id).oninput = simular);
$("in-inflacao").oninput = inflacao;
simular(); inflacao();
</script>
</body>
</html>
`
