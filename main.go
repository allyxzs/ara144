// main.go — CLI do ARA 144 Economia Essencial.
//
//	bin/ara144 demo [--json]
//	bin/ara144 simular <mercado.json> [--json]
//	bin/ara144 grafico [arquivo.svg]
//	bin/ara144 serve [--porta 1440]
//	bin/ara144 --version
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const ajuda = `ARA 144 · Economia Essencial ` + versao + `
Oferta, demanda, inflação e escolhas — sem sair desta máquina.
Conteúdo educacional; não é recomendação de investimento.

Comandos:
  demo [--json]              demonstração determinística offline
  simular <mercado.json>     equilíbrio de {"demanda": {"intercepto": 120,
                             "inclinacao": 2}, "oferta": {"intercepto": -20,
                             "inclinacao": 3}, "imposto": 5}
  grafico [arquivo.svg]      curvas de oferta e demanda em SVG
  serve [--porta 1440]       página + API em 127.0.0.1
  --version                  versão
`

func executar(args []string) error {
	comando := ""
	var resto []string
	if len(args) > 0 {
		comando, resto = args[0], args[1:]
	}
	tem := func(flag string) bool {
		for _, a := range resto {
			if a == flag {
				return true
			}
		}
		return false
	}
	primeiroArquivo := func() string {
		for _, a := range resto {
			if len(a) == 0 || a[0] != '-' {
				return a
			}
		}
		return ""
	}

	switch comando {
	case "--version", "-v":
		fmt.Printf("ara144 %s\n", versao)
		return nil
	case "demo":
		if tem("--json") {
			dados, _ := json.MarshalIndent(executarDemo(), "", "  ")
			fmt.Println(string(dados))
		} else {
			fmt.Print(relatorioDemo())
		}
		return nil
	case "simular":
		arquivo := primeiroArquivo()
		if arquivo == "" {
			return fmt.Errorf("uso: simular <mercado.json>")
		}
		conteudo, err := os.ReadFile(arquivo)
		if err != nil {
			return err
		}
		var mercado Mercado
		if err := json.Unmarshal(conteudo, &mercado); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		resultado, err := Simular(mercado)
		if err != nil {
			return err
		}
		if tem("--json") {
			dados, _ := json.MarshalIndent(resultado, "", "  ")
			fmt.Println(string(dados))
			return nil
		}
		fmt.Printf("Equilíbrio: preço R$ %.2f · quantidade %.0f unidades\n",
			resultado.PrecoEquilibrio, resultado.QuantidadeEquilibrio)
		fmt.Printf("Elasticidade da demanda: %.2f · da oferta: %.2f\n",
			resultado.ElasticidadeDemanda, resultado.ElasticidadeOferta)
		fmt.Printf("Excedente do consumidor: R$ %.2f · do produtor: R$ %.2f\n",
			resultado.ExcedenteConsumidor, resultado.ExcedenteProdutor)
		if mercado.Imposto > 0 {
			fmt.Printf("Com imposto de R$ %.2f/un.: consumidor paga R$ %.2f, produtor recebe R$ %.2f, quantidade %.0f, receita R$ %.2f, peso morto R$ %.2f\n",
				mercado.Imposto, resultado.PrecoConsumidor, resultado.PrecoProdutor,
				resultado.QuantidadeComImposto, resultado.ReceitaImposto, resultado.PesoMorto)
		}
		fmt.Println(resultado.Leitura)
		return nil
	case "grafico":
		svg := gerarGrafico()
		if destino := primeiroArquivo(); destino != "" {
			return os.WriteFile(destino, []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i, a := range resto {
			if a == "--porta" && i+1 < len(resto) {
				p, err := strconv.Atoi(resto[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", resto[i+1])
				}
				porta = p
			}
		}
		return servir(porta)
	case "":
		fmt.Print(ajuda)
		return nil
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "erro: %v\n", err)
		os.Exit(1)
	}
}
