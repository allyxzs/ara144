// demo.go — demonstração determinística e offline do ARA 144.
package main

import "fmt"

type Demo struct {
	Agente          string    `json:"agente"`
	Titulo          string    `json:"titulo"`
	DataReferencia  string    `json:"data_referencia"`
	Mercado         Mercado   `json:"mercado"`
	Equilibrio      Resultado `json:"equilibrio"`
	ChoqueDemanda   Resultado `json:"choque_demanda_mais_30"`
	ComImposto      Resultado `json:"com_imposto_5"`
	InflacaoExemplo struct {
		Nominal     float64 `json:"nominal"`
		Inflacao    float64 `json:"inflacao_anual"`
		Anos        int     `json:"anos"`
		ValorReal   float64 `json:"valor_real"`
		PrecoFuturo float64 `json:"preco_futuro_do_que_custa_100"`
	} `json:"inflacao_exemplo"`
}

func executarDemo() Demo {
	mercado := MercadoDemo()
	equilibrio, _ := Simular(mercado)
	choque, _ := Simular(mercado.Deslocar(30, 0))
	comImposto := mercado
	comImposto.Imposto = 5
	imposto, _ := Simular(comImposto)
	valorReal, _ := ValorReal(1000, 0.05, 10)
	precoFuturo, _ := PrecoFuturo(100, 0.05, 10)

	d := Demo{
		Agente:         "ara144",
		Titulo:         "Economia Essencial — demonstração",
		DataReferencia: "2026-12-16",
		Mercado:        mercado,
		Equilibrio:     equilibrio,
		ChoqueDemanda:  choque,
		ComImposto:     imposto,
	}
	d.InflacaoExemplo.Nominal = 1000
	d.InflacaoExemplo.Inflacao = 0.05
	d.InflacaoExemplo.Anos = 10
	d.InflacaoExemplo.ValorReal = valorReal
	d.InflacaoExemplo.PrecoFuturo = precoFuturo
	return d
}

func relatorioDemo() string {
	d := executarDemo()
	return fmt.Sprintf(`ARA 144 · Economia Essencial — demonstração (mercado fictício, 2026-12-16)
Demanda Qd = 120 - 2·P · Oferta Qs = -20 + 3·P

Equilíbrio: preço R$ %.2f · quantidade %.0f unidades
Elasticidade da demanda no equilíbrio: %.2f
Excedente do consumidor: R$ %.2f · do produtor: R$ %.2f

Choque de demanda (+30, ex.: virou moda): preço R$ %.2f · quantidade %.0f
Imposto de R$ 5/unidade: consumidor paga R$ %.2f, produtor recebe R$ %.2f,
  quantidade cai para %.0f, receita R$ %.2f, peso morto R$ %.2f

Inflação de 5%% ao ano por 10 anos:
  R$ 1.000 guardados valerão R$ %.2f em poder de compra de hoje
  o que custa R$ 100 hoje custará R$ %.2f
`,
		d.Equilibrio.PrecoEquilibrio, d.Equilibrio.QuantidadeEquilibrio,
		d.Equilibrio.ElasticidadeDemanda,
		d.Equilibrio.ExcedenteConsumidor, d.Equilibrio.ExcedenteProdutor,
		d.ChoqueDemanda.PrecoEquilibrio, d.ChoqueDemanda.QuantidadeEquilibrio,
		d.ComImposto.PrecoConsumidor, d.ComImposto.PrecoProdutor,
		d.ComImposto.QuantidadeComImposto, d.ComImposto.ReceitaImposto,
		d.ComImposto.PesoMorto,
		d.InflacaoExemplo.ValorReal, d.InflacaoExemplo.PrecoFuturo)
}
