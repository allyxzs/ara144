package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara144" || health["porta"] != float64(1440) {
		t.Errorf("health inesperado: %v", health)
	}

	resp2, err := http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var demo Demo
	if err := json.NewDecoder(resp2.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if demo.Equilibrio.PrecoEquilibrio != 28 {
		t.Errorf("demo preço = %.2f", demo.Equilibrio.PrecoEquilibrio)
	}
}

func TestPostSimular(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	corpo := `{"demanda":{"intercepto":120,"inclinacao":2},"oferta":{"intercepto":-20,"inclinacao":3},"imposto":5}`
	resp, err := http.Post(servidor.URL+"/api/simular", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var r Resultado
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if r.PrecoConsumidor != 31 || r.PesoMorto != 15 {
		t.Errorf("simulação inesperada: %+v", r)
	}

	ruim, err := http.Post(servidor.URL+"/api/simular", "application/json",
		strings.NewReader(`{"demanda":{"intercepto":120,"inclinacao":0},"oferta":{"intercepto":-20,"inclinacao":3}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer ruim.Body.Close()
	if ruim.StatusCode != http.StatusBadRequest {
		t.Errorf("mercado inválido deveria dar 400, deu %d", ruim.StatusCode)
	}
}

func TestPagina(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()
	resp, err := http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 65536)
	n, _ := resp.Body.Read(buf)
	html := string(buf[:n])
	if !strings.Contains(html, "Economia Essencial") ||
		!strings.Contains(html, "curva-demanda") {
		t.Error("página sem título ou sem o gráfico-herói")
	}
}
