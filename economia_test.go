package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, obtido, esperado float64) {
	t.Helper()
	if math.Abs(obtido-esperado) > 0.011 {
		t.Errorf("%s = %.4f, esperado %.4f", nome, obtido, esperado)
	}
}

func TestEquilibrioDemo(t *testing.T) {
	r, err := Simular(MercadoDemo())
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "preço", r.PrecoEquilibrio, 28)
	perto(t, "quantidade", r.QuantidadeEquilibrio, 64)
	perto(t, "elasticidade demanda", r.ElasticidadeDemanda, -0.88)
	perto(t, "excedente consumidor", r.ExcedenteConsumidor, 1024)
	perto(t, "excedente produtor", r.ExcedenteProdutor, 682.67)
}

func TestChoqueDemandaSobePrecoEQuantidade(t *testing.T) {
	base, _ := Simular(MercadoDemo())
	choque, err := Simular(MercadoDemo().Deslocar(30, 0))
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "preço choque", choque.PrecoEquilibrio, 34)
	perto(t, "quantidade choque", choque.QuantidadeEquilibrio, 82)
	if choque.PrecoEquilibrio <= base.PrecoEquilibrio {
		t.Error("choque de demanda deveria subir o preço")
	}
}

func TestChoqueOfertaBaixaPreco(t *testing.T) {
	choque, err := Simular(MercadoDemo().Deslocar(0, 30))
	if err != nil {
		t.Fatal(err)
	}
	if choque.PrecoEquilibrio >= 28 {
		t.Errorf("mais oferta deveria baixar o preço, veio %.2f", choque.PrecoEquilibrio)
	}
	if choque.QuantidadeEquilibrio <= 64 {
		t.Errorf("mais oferta deveria subir a quantidade, veio %.2f", choque.QuantidadeEquilibrio)
	}
}

func TestImpostoDivideIncidenciaECriaPesoMorto(t *testing.T) {
	m := MercadoDemo()
	m.Imposto = 5
	r, err := Simular(m)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "preço consumidor", r.PrecoConsumidor, 31)
	perto(t, "preço produtor", r.PrecoProdutor, 26)
	perto(t, "quantidade com imposto", r.QuantidadeComImposto, 58)
	perto(t, "receita", r.ReceitaImposto, 290)
	perto(t, "peso morto", r.PesoMorto, 15)
}

func TestMercadosInvalidos(t *testing.T) {
	casos := []Mercado{
		{Demanda: Curva{120, 0}, Oferta: Curva{-20, 3}},
		{Demanda: Curva{120, 2}, Oferta: Curva{-20, -3}},
		{Demanda: Curva{10, 2}, Oferta: Curva{100, 3}}, // sem cruzamento positivo
		{Demanda: Curva{120, 2}, Oferta: Curva{-20, 3}, Imposto: -1},
	}
	for i, m := range casos {
		if _, err := Simular(m); err == nil {
			t.Errorf("caso %d deveria falhar", i)
		}
	}
}

func TestInflacao(t *testing.T) {
	real, err := ValorReal(1000, 0.05, 10)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "valor real", real, 613.91)
	futuro, err := PrecoFuturo(100, 0.05, 10)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "preço futuro", futuro, 162.89)
	if _, err := ValorReal(100, 0.05, -1); err == nil {
		t.Error("anos negativo deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if relatorioDemo() != relatorioDemo() {
		t.Error("demo não determinística")
	}
	if !strings.Contains(relatorioDemo(), "R$ 28.00") {
		t.Error("demo deveria citar o equilíbrio de R$ 28")
	}
	g := gerarGrafico()
	if g != gerarGrafico() || !strings.Contains(g, "<svg") {
		t.Error("gráfico não determinístico ou sem svg")
	}
}
