package main

import (
	"os"
	"strings"
	"testing"
)

func incidenteBase() Incidente {
	return Incidente{
		Titulo: "Checkout fora do ar", Severidade: "SEV-1",
		Inicio: "2026-12-10T14:02:00-03:00", Deteccao: "2026-12-10T14:19:00-03:00",
		Mitigacao: "2026-12-10T15:05:00-03:00", Resolucao: "2026-12-10T16:40:00-03:00",
		Referencia: "2026-12-15",
		Resumo:     "Resumo longo o bastante para registrar impacto, duração e aprendizado do incidente.",
		Eventos: []Evento{
			{Hora: "2026-12-10T15:05:00-03:00", Tipo: "mitigacao", Descricao: "rollback"},
			{Hora: "2026-12-10T14:02:00-03:00", Tipo: "deploy", Descricao: "migração"},
			{Hora: "2026-12-10T14:19:00-03:00", Tipo: "deteccao", Descricao: "alerta"},
			{Hora: "2026-12-10T16:40:00-03:00", Tipo: "resolucao", Descricao: "índice criado"},
		},
		Porques: []string{"a", "b", "c", "d", "faltou alerta e o processo não tinha barreira automática"},
		Acoes: []Acao{
			{Titulo: "feita", Dono: "Ana", Prazo: "2026-12-11", Status: "concluida"},
			{Titulo: "vencida", Dono: "Beto", Prazo: "2026-12-12", Status: "aberta"},
			{Titulo: "órfã", Dono: "", Prazo: "2026-12-20", Status: "aberta"},
			{Titulo: "sem prazo", Dono: "Cida", Prazo: "", Status: "em andamento"},
		},
	}
}

func TestDuracoesETimelineOrdenadaELacuna(t *testing.T) {
	rel := Analisar(incidenteBase())
	if rel.MTTDMinutos != 17 || rel.MTTMMinutos != 46 || rel.MTTRMinutos != 158 {
		t.Fatalf("durações: MTTD=%d MTTM=%d MTTR=%d", rel.MTTDMinutos, rel.MTTMMinutos, rel.MTTRMinutos)
	}
	if rel.Timeline[0].Tipo != "deploy" || rel.Timeline[0].MinutosDesdeInicio != 0 ||
		rel.Timeline[3].Tipo != "resolucao" || rel.Timeline[3].MinutosDesdeInicio != 158 {
		t.Fatalf("timeline não ordenada: %+v", rel.Timeline)
	}
	// maior lacuna: 15:05 → 16:40 = 95 min
	if rel.MaiorLacuna.Minutos != 95 {
		t.Fatalf("lacuna: %+v", rel.MaiorLacuna)
	}
}

func TestPorquesCompletudeECausaSistemica(t *testing.T) {
	rel := Analisar(incidenteBase())
	if !rel.Porques.Completo || !rel.Porques.CausaSistemica || rel.Porques.Quantidade != 5 {
		t.Fatalf("porquês: %+v", rel.Porques)
	}
	inc := incidenteBase()
	inc.Porques = []string{"o serviço caiu", "porque o deploy quebrou", "porque o João errou"}
	rel = Analisar(inc)
	if rel.Porques.Completo || rel.Porques.CausaSistemica {
		t.Fatalf("porquês rasos deveriam falhar: %+v", rel.Porques)
	}
	achou := false
	for _, d := range rel.Deducoes {
		if strings.Contains(d.Motivo, "5 porquês incompletos") && d.Pontos == 8 {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("dedução de porquês faltando: %+v", rel.Deducoes)
	}
}

func TestAcoesVencidasSemDonoSemPrazo(t *testing.T) {
	rel := Analisar(incidenteBase())
	if rel.Acoes.Total != 4 || rel.Acoes.Abertas != 3 || rel.Acoes.Concluidas != 1 {
		t.Fatalf("ações: %+v", rel.Acoes)
	}
	if len(rel.Acoes.Vencidas) != 1 || !strings.Contains(rel.Acoes.Vencidas[0], "vencida") {
		t.Fatalf("vencidas: %v", rel.Acoes.Vencidas)
	}
	if len(rel.Acoes.SemDono) != 1 || rel.Acoes.SemDono[0] != "órfã" {
		t.Fatalf("sem dono: %v", rel.Acoes.SemDono)
	}
	if len(rel.Acoes.SemPrazo) != 1 || rel.Acoes.SemPrazo[0] != "sem prazo" {
		t.Fatalf("sem prazo: %v", rel.Acoes.SemPrazo)
	}
	// concluída com prazo passado NÃO conta como vencida (já conferido acima)
	inc := incidenteBase()
	inc.Acoes = nil
	rel = Analisar(inc)
	achou := false
	for _, d := range rel.Deducoes {
		if strings.Contains(d.Motivo, "nenhuma ação") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("sem ações deveria deduzir: %+v", rel.Deducoes)
	}
}

func TestBlamelessDetectaCulpaESugere(t *testing.T) {
	inc := incidenteBase()
	inc.Resumo = "Foi erro humano: o plantão foi negligente e a culpa de quem fez o deploy."
	rel := Analisar(inc)
	if rel.BlamelessOK || len(rel.Culpa) < 3 {
		t.Fatalf("culpa não detectada: %+v", rel.Culpa)
	}
	for _, c := range rel.Culpa {
		if c.Sugestao == "" || c.Trecho == "" {
			t.Fatalf("achado sem sugestão/trecho: %+v", c)
		}
	}
	limpo := Analisar(incidenteBase())
	if !limpo.BlamelessOK {
		t.Fatalf("base deveria ser blameless: %+v", limpo.Culpa)
	}
}

func TestNotaEDeducoesExplicadas(t *testing.T) {
	rel := Analisar(incidenteBase())
	// lacuna 95 (−6), vencida (−6), sem dono (−5), sem prazo (−3) = 80
	if rel.Nota != 80 {
		t.Fatalf("nota=%d deduções=%+v", rel.Nota, rel.Deducoes)
	}
	soma := 0
	for _, d := range rel.Deducoes {
		soma += d.Pontos
		if d.Motivo == "" {
			t.Fatal("dedução sem motivo")
		}
	}
	if 100-soma != rel.Nota {
		t.Fatalf("nota não fecha com deduções: %d vs %d", rel.Nota, soma)
	}
	if !strings.Contains(rel.Veredito, "bom") {
		t.Fatalf("veredito: %s", rel.Veredito)
	}
	vazio := Analisar(Incidente{})
	if vazio.Nota >= 50 || vazio.MTTDMinutos != -1 {
		t.Fatalf("incidente vazio: nota=%d mttd=%d", vazio.Nota, vazio.MTTDMinutos)
	}
}

func TestMarcosForaDeOrdemEJSONInvalido(t *testing.T) {
	inc := incidenteBase()
	inc.Deteccao = "2026-12-10T13:00:00-03:00" // antes do início
	rel := Analisar(inc)
	if len(rel.Avisos) == 0 {
		t.Fatal("ordem quebrada deveria avisar")
	}
	if _, err := AnalisarJSON([]byte("{quebrado")); err == nil {
		t.Fatal("JSON inválido deveria dar erro")
	}
}

func TestDemoIgualAoExemplo(t *testing.T) {
	dados, err := os.ReadFile("exemplo/incidente.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != IncidenteDemoJSON {
		t.Fatal("exemplo/incidente.json difere do JSON embutido da demo")
	}
	rel := RelatorioDemo()
	// vencida (−6), sem dono (−5), "erro humano" no resumo (−5) = 84
	if rel.Nota != 84 || rel.MTTDMinutos != 17 || rel.MTTMMinutos != 46 || rel.MTTRMinutos != 158 {
		t.Fatalf("demo: nota=%d tempos=%d/%d/%d deduções=%+v",
			rel.Nota, rel.MTTDMinutos, rel.MTTMMinutos, rel.MTTRMinutos, rel.Deducoes)
	}
	if rel.MaiorLacuna.Minutos != 48 || len(rel.Timeline) != 7 || !rel.Porques.CausaSistemica {
		t.Fatalf("demo timeline/porquês: lacuna=%d eventos=%d sistemica=%v",
			rel.MaiorLacuna.Minutos, len(rel.Timeline), rel.Porques.CausaSistemica)
	}
}

func TestGraficoDeterministicoIgualAoAsset(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	asset, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(asset) != GraficoSVG() {
		t.Fatal("assets/grafico.svg difere do comando grafico (rode make grafico)")
	}
	if !strings.Contains(GraficoSVG(), "CAIXA-PRETA") {
		t.Fatal("gráfico sem identidade da caixa-preta")
	}
}
