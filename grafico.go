// grafico.go — SVG determinístico das curvas de oferta e demanda do
// mercado da demonstração, com o ponto de equilíbrio marcado.
package main

import "fmt"

func gerarGrafico() string {
	m := MercadoDemo()
	r, _ := Simular(m)
	// Área de plotagem: quantidade 0..140 (x), preço 0..60 (y invertido).
	const largura, altura = 880, 500
	const x0, y0, x1, y1 = 90.0, 420.0, 820.0, 80.0
	px := func(q float64) float64 { return x0 + (q/140)*(x1-x0) }
	py := func(p float64) float64 { return y0 - (p/60)*(y0-y1) }

	// Demanda: de (Q=0,P=60) a (Q=120,P=0). Oferta: Qs=-20+3P,
	// de (Q=0,P≈6.67) a (Q=130,P=50).
	demanda := fmt.Sprintf("M %.1f %.1f L %.1f %.1f", px(0), py(60), px(120), py(0))
	oferta := fmt.Sprintf("M %.1f %.1f L %.1f %.1f", px(0), py(20.0/3), px(130), py(50))
	ex, ey := px(r.QuantidadeEquilibrio), py(r.PrecoEquilibrio)

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">
  <rect width="%d" height="%d" rx="24" fill="#06121f"/>
  <text x="48" y="48" font-family="sans-serif" font-size="26" font-weight="bold" fill="#eaf4ff">Oferta × demanda: onde as curvas se cruzam</text>
  <text x="48" y="74" font-family="sans-serif" font-size="14" fill="#7aa7cc">mercado fictício da demo · ARA 144 Economia Essencial</text>
  <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#1e3a56" stroke-width="2"/>
  <line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#1e3a56" stroke-width="2"/>
  <path d="%s" fill="none" stroke="#38bdf8" stroke-width="4" stroke-linecap="round"/>
  <path d="%s" fill="none" stroke="#34d399" stroke-width="4" stroke-linecap="round"/>
  <line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.0f" stroke="#facc15" stroke-width="1.5" stroke-dasharray="5 5"/>
  <line x1="%.0f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#facc15" stroke-width="1.5" stroke-dasharray="5 5"/>
  <circle cx="%.1f" cy="%.1f" r="9" fill="#facc15" stroke="#06121f" stroke-width="3"/>
  <text x="%.1f" y="%.1f" font-family="sans-serif" font-size="19" font-weight="bold" fill="#fde68a">equilíbrio: R$ %.2f · %.0f un.</text>
  <text x="%.1f" y="%.1f" font-family="sans-serif" font-size="17" font-weight="bold" fill="#38bdf8">demanda Qd = 120 − 2P</text>
  <text x="%.1f" y="%.1f" font-family="sans-serif" font-size="17" font-weight="bold" fill="#34d399">oferta Qs = −20 + 3P</text>
  <text x="%.0f" y="452" font-family="sans-serif" font-size="14" fill="#7aa7cc">quantidade →</text>
  <text x="30" y="%.0f" font-family="sans-serif" font-size="14" fill="#7aa7cc" transform="rotate(-90 30 %.0f)">preço (R$) →</text>
</svg>
`, largura, altura, largura, altura, largura, altura,
		x0, y0, x1, y0, x0, y0, x0, y1,
		demanda, oferta,
		ex, ey, ex, y0, x0, ey, ex, ey, ex, ey,
		ex+16, ey-14, r.PrecoEquilibrio, r.QuantidadeEquilibrio,
		px(62), py(52), px(88), py(46),
		x1-110, (y0+y1)/2, (y0+y1)/2)
}
