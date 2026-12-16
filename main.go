package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7640

func uso() {
	fmt.Print(`ARA 764 — Postmortem Assistant (caixa-preta de incidentes)
Incidentes virando aprendizado: MTTD/MTTM/MTTR, timeline, 5 porquês,
ações vencidas e checagem blameless. Nada sai da máquina.

Uso:
  ara764 demo                    postmortem determinístico de exemplo
  ara764 analisar [arquivo.json] analisa um incidente (sem arquivo: stdin)
  ara764 analisar --json arq     relatório em JSON
  ara764 grafico [arquivo]       gera assets/grafico.svg (ou stdout)
  ara764 serve                   interface web em http://127.0.0.1:7640
  ara764 --version | --help
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara764", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(RelatorioDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "analisar":
		jsonOut := false
		arquivo := ""
		for _, a := range args[1:] {
			if a == "--json" {
				jsonOut = true
			} else {
				arquivo = a
			}
		}
		var dados []byte
		var err error
		if arquivo != "" && arquivo != "-" {
			dados, err = os.ReadFile(arquivo)
		} else {
			dados, err = io.ReadAll(os.Stdin)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler incidente:", err)
			os.Exit(1)
		}
		rel, err := AnalisarJSON(dados)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rel)
		} else {
			fmt.Print(rel.ResumoTexto())
		}
		if rel.Nota < 50 {
			os.Exit(2)
		}
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
