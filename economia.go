// economia.go — núcleo do ARA 144 Economia Essencial.
// Modelo linear clássico de oferta e demanda:
//
//	quantidade demandada Qd = a - b·P   (b > 0)
//	quantidade ofertada  Qs = c + d·P   (d > 0)
//
// Ferramenta educacional: mercados reais têm muito mais atrito,
// informação imperfeita e comportamento — o modelo isola a intuição.
package main

import (
	"errors"
	"math"
)

const versao = "1.0.0"
const portaPadrao = 1440

type Curva struct {
	Intercepto float64 `json:"intercepto"`
	Inclinacao float64 `json:"inclinacao"`
}

type Mercado struct {
	Demanda Curva   `json:"demanda"`
	Oferta  Curva   `json:"oferta"`
	Imposto float64 `json:"imposto,omitempty"` // por unidade, opcional
}

type Resultado struct {
	PrecoEquilibrio      float64 `json:"preco_equilibrio"`
	QuantidadeEquilibrio float64 `json:"quantidade_equilibrio"`
	ElasticidadeDemanda  float64 `json:"elasticidade_demanda"`
	ElasticidadeOferta   float64 `json:"elasticidade_oferta"`
	ExcedenteConsumidor  float64 `json:"excedente_consumidor"`
	ExcedenteProdutor    float64 `json:"excedente_produtor"`
	// Com imposto por unidade (zero se não houver):
	PrecoConsumidor      float64 `json:"preco_consumidor,omitempty"`
	PrecoProdutor        float64 `json:"preco_produtor,omitempty"`
	QuantidadeComImposto float64 `json:"quantidade_com_imposto,omitempty"`
	ReceitaImposto       float64 `json:"receita_imposto,omitempty"`
	PesoMorto            float64 `json:"peso_morto,omitempty"`
	Leitura              string  `json:"leitura"`
}

func (m Mercado) validar() error {
	if m.Demanda.Inclinacao <= 0 {
		return errors.New("a inclinação da demanda (b) precisa ser positiva: preço maior, quantidade menor")
	}
	if m.Oferta.Inclinacao <= 0 {
		return errors.New("a inclinação da oferta (d) precisa ser positiva: preço maior, quantidade maior")
	}
	if m.Imposto < 0 {
		return errors.New("imposto por unidade não pode ser negativo neste modelo")
	}
	return nil
}

func arredondar(v float64) float64 {
	return math.Round(v*100) / 100
}

// Simular resolve o equilíbrio e os indicadores do mercado.
func Simular(m Mercado) (Resultado, error) {
	if err := m.validar(); err != nil {
		return Resultado{}, err
	}
	a, b := m.Demanda.Intercepto, m.Demanda.Inclinacao
	c, d := m.Oferta.Intercepto, m.Oferta.Inclinacao

	preco := (a - c) / (b + d)
	quantidade := a - b*preco
	if preco <= 0 || quantidade <= 0 {
		return Resultado{}, errors.New("sem equilíbrio positivo: as curvas não se cruzam com preço e quantidade maiores que zero")
	}

	// Excedentes: triângulos entre as curvas e o preço de equilíbrio.
	precoMaximo := a / b  // preço em que a demanda zera
	precoMinimo := -c / d // preço em que a oferta zera (pode ser negativo)
	if precoMinimo < 0 {
		precoMinimo = 0
	}
	r := Resultado{
		PrecoEquilibrio:      arredondar(preco),
		QuantidadeEquilibrio: arredondar(quantidade),
		ElasticidadeDemanda:  arredondar(-b * preco / quantidade),
		ElasticidadeOferta:   arredondar(d * preco / quantidade),
		ExcedenteConsumidor:  arredondar(0.5 * (precoMaximo - preco) * quantidade),
		ExcedenteProdutor:    arredondar(0.5 * (preco - precoMinimo) * quantidade),
	}

	if m.Imposto > 0 {
		// Imposto t por unidade: Pd = Ps + t.
		// a - b·Pd = c + d·(Pd - t)  =>  Pd = (a - c + d·t) / (b + d)
		precoConsumidor := (a - c + d*m.Imposto) / (b + d)
		precoProdutor := precoConsumidor - m.Imposto
		quantidadeImposto := a - b*precoConsumidor
		if quantidadeImposto < 0 {
			quantidadeImposto = 0
		}
		r.PrecoConsumidor = arredondar(precoConsumidor)
		r.PrecoProdutor = arredondar(precoProdutor)
		r.QuantidadeComImposto = arredondar(quantidadeImposto)
		r.ReceitaImposto = arredondar(m.Imposto * quantidadeImposto)
		r.PesoMorto = arredondar(0.5 * m.Imposto * (quantidade - quantidadeImposto))
	}

	r.Leitura = leitura(r)
	return r, nil
}

func leitura(r Resultado) string {
	elasticidade := math.Abs(r.ElasticidadeDemanda)
	tipo := "inelástica (quantidade reage pouco ao preço)"
	if elasticidade > 1 {
		tipo = "elástica (quantidade reage muito ao preço)"
	} else if elasticidade > 0.95 {
		tipo = "de elasticidade unitária (reação proporcional)"
	}
	texto := "No equilíbrio, a demanda é " + tipo + "."
	if r.PesoMorto > 0 {
		texto += " O imposto reduz a quantidade negociada e cria peso morto: trocas que valeriam a pena deixam de acontecer."
	}
	return texto
}

// Deslocar aplica choques de demanda/oferta (mudanças nos interceptos).
func (m Mercado) Deslocar(choqueDemanda, choqueOferta float64) Mercado {
	m.Demanda.Intercepto += choqueDemanda
	m.Oferta.Intercepto += choqueOferta
	return m
}

// ValorReal desconta a inflação: quanto `nominal` valerá em poder de
// compra de hoje após `anos` com inflação anual constante (fração).
func ValorReal(nominal, inflacaoAnual float64, anos int) (float64, error) {
	if anos < 0 {
		return 0, errors.New("anos não pode ser negativo")
	}
	if inflacaoAnual <= -1 {
		return 0, errors.New("inflação anual precisa ser maior que -100%")
	}
	return arredondar(nominal / math.Pow(1+inflacaoAnual, float64(anos))), nil
}

// PrecoFuturo é o inverso: quanto custará amanhã o que hoje custa X.
func PrecoFuturo(precoHoje, inflacaoAnual float64, anos int) (float64, error) {
	if anos < 0 {
		return 0, errors.New("anos não pode ser negativo")
	}
	if inflacaoAnual <= -1 {
		return 0, errors.New("inflação anual precisa ser maior que -100%")
	}
	return arredondar(precoHoje * math.Pow(1+inflacaoAnual, float64(anos))), nil
}

// MercadoDemo é o mercado fictício da demonstração (pães numa feira).
func MercadoDemo() Mercado {
	return Mercado{
		Demanda: Curva{Intercepto: 120, Inclinacao: 2},
		Oferta:  Curva{Intercepto: -20, Inclinacao: 3},
	}
}
