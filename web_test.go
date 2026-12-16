package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara764" || h["porta"] != float64(7640) {
		t.Fatalf("health inesperado: %v", h)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var r Relatorio
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Nota != 84 || r.MTTRMinutos != 158 || len(r.Timeline) != 7 {
		t.Fatalf("demo via API: nota=%d mttr=%d eventos=%d", r.Nota, r.MTTRMinutos, len(r.Timeline))
	}
	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Fatalf("página: %d", resp.StatusCode)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	pagina := string(corpo[:n])
	for _, trecho := range []string{"Caixa-preta de incidentes", "Fita de gravação", "etiqueta", "/api/analisar"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestAnalisarViaAPIEmbrulhoEDireto(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	for _, corpo := range []string{
		`{"incidente":` + IncidenteDemoJSON + `}`,
		IncidenteDemoJSON,
	} {
		resp, err := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("analisar: %v %v", resp, err)
		}
		var r Relatorio
		_ = json.NewDecoder(resp.Body).Decode(&r)
		if r.Nota != 84 || len(r.Acoes.Vencidas) != 1 {
			t.Fatalf("relatório via API: nota=%d vencidas=%v", r.Nota, r.Acoes.Vencidas)
		}
	}
	resp, _ := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader("{quebrado"))
	if resp.StatusCode != 400 {
		t.Fatalf("JSON quebrado deveria dar 400, deu %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/api/analisar")
	if resp.StatusCode != 405 {
		t.Fatalf("GET em /api/analisar deveria dar 405, deu %d", resp.StatusCode)
	}
}
