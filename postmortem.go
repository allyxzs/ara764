package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Incidente é o documento de postmortem analisado. Datas em RFC3339;
// referencia e prazos aceitam também "2006-01-02".
type Incidente struct {
	Titulo     string   `json:"titulo"`
	Severidade string   `json:"severidade"`
	Inicio     string   `json:"inicio"`
	Deteccao   string   `json:"deteccao"`
	Mitigacao  string   `json:"mitigacao"`
	Resolucao  string   `json:"resolucao"`
	Referencia string   `json:"referencia"`
	Resumo     string   `json:"resumo"`
	Eventos    []Evento `json:"eventos"`
	Porques    []string `json:"porques"`
	Acoes      []Acao   `json:"acoes"`
}

type Evento struct {
	Hora      string `json:"hora"`
	Tipo      string `json:"tipo"`
	Descricao string `json:"descricao"`
}

type Acao struct {
	Titulo string `json:"titulo"`
	Dono   string `json:"dono"`
	Prazo  string `json:"prazo"`
	Status string `json:"status"`
}

type EventoTimeline struct {
	Hora               string `json:"hora"`
	Tipo               string `json:"tipo"`
	Descricao          string `json:"descricao"`
	MinutosDesdeInicio int    `json:"minutos_desde_inicio"` // -1 se hora inválida
}

type Lacuna struct {
	Minutos int    `json:"minutos"`
	De      string `json:"de"`
	Ate     string `json:"ate"`
	Entre   string `json:"entre"`
}

type AnalisePorques struct {
	Quantidade     int    `json:"quantidade"`
	Completo       bool   `json:"completo"` // 5 ou mais
	CausaSistemica bool   `json:"causa_sistemica"`
	UltimoPorque   string `json:"ultimo_porque"`
}

type AnaliseAcoes struct {
	Total      int      `json:"total"`
	Abertas    int      `json:"abertas"`
	Concluidas int      `json:"concluidas"`
	Vencidas   []string `json:"vencidas"`
	SemDono    []string `json:"sem_dono"`
	SemPrazo   []string `json:"sem_prazo"`
}

type AchadoCulpa struct {
	Termo    string `json:"termo"`
	Onde     string `json:"onde"`
	Trecho   string `json:"trecho"`
	Sugestao string `json:"sugestao"`
}

type Deducao struct {
	Motivo string `json:"motivo"`
	Pontos int    `json:"pontos"`
}

type Relatorio struct {
	Titulo     string `json:"titulo"`
	Severidade string `json:"severidade"`
	Referencia string `json:"referencia"`
	// Minutos; -1 = não calculável (marco ausente/inválido).
	MTTDMinutos int              `json:"mttd_minutos"` // início → detecção
	MTTMMinutos int              `json:"mttm_minutos"` // detecção → mitigação
	MTTRMinutos int              `json:"mttr_minutos"` // início → resolução
	Timeline    []EventoTimeline `json:"timeline"`
	MaiorLacuna Lacuna           `json:"maior_lacuna"`
	Porques     AnalisePorques   `json:"porques"`
	Acoes       AnaliseAcoes     `json:"acoes"`
	BlamelessOK bool             `json:"blameless_ok"`
	Culpa       []AchadoCulpa    `json:"linguagem_de_culpa"`
	Deducoes    []Deducao        `json:"deducoes"`
	Nota        int              `json:"nota"`
	Veredito    string           `json:"veredito"`
	Avisos      []string         `json:"avisos"`
}

func parseData(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func minutos(de, ate time.Time, okDe, okAte bool) int {
	if !okDe || !okAte {
		return -1
	}
	return int(ate.Sub(de).Minutes())
}

// semAcentos baixa a caixa e remove acentos para casar termos.
func semAcentos(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		}
		b.WriteRune(r)
	}
	return b.String()
}

var termosCulpa = []struct{ termo, sugestao string }{
	{"culpado", "troque a pessoa pelo sistema: \"o processo permitiu que…\""},
	{"culpada", "troque a pessoa pelo sistema: \"o processo permitiu que…\""},
	{"culpa de", "descreva a condição que tornou o erro possível, não o dono da culpa"},
	{"culpa do", "descreva a condição que tornou o erro possível, não o dono da culpa"},
	{"culpa da", "descreva a condição que tornou o erro possível, não o dono da culpa"},
	{"negligente", "descreva o que faltou de barreira/alerta, não o caráter de alguém"},
	{"negligencia", "descreva o que faltou de barreira/alerta, não o caráter de alguém"},
	{"incompetente", "descreva a lacuna de treinamento/ferramenta, não a pessoa"},
	{"erro humano", "pergunte por que o sistema permitiu o erro e não o detectou"},
	{"falha humana", "pergunte por que o sistema permitiu a falha e não a detectou"},
	{"descuido", "descreva a condição (cansaço, pressa, tela confusa) que favoreceu o deslize"},
	{"irresponsavel", "descreva a decisão e o contexto dela, sem julgar a pessoa"},
	{"preguicoso", "descreva o incentivo/processo que tornou o atalho atraente"},
	{"nao prestou atencao", "descreva por que o sinal importante não se destacou"},
	{"esqueceu de", "descreva por que nada lembrou/bloqueou: falta de checklist ou automação"},
}

var sinaisSistemicos = []string{
	"processo", "sistema", "alerta", "monitoramento", "automacao", "teste",
	"revisao", "limite", "capacidade", "arquitetura", "desenho", "cultura",
	"treinamento", "runbook", "validacao", "barreira", "guardrail", "falta de",
	"ausencia de", "nao havia", "sem alerta", "sem teste", "checklist",
	"observabilidade", "padrao", "politica", "ferramenta",
}

func trechoDe(texto, termoNorm string) string {
	norm := semAcentos(texto)
	i := strings.Index(norm, termoNorm)
	if i < 0 {
		return texto
	}
	// aproxima o índice no texto original (acentos têm 1 runa também)
	runas := []rune(texto)
	normRunas := []rune(norm)
	pos := len([]rune(norm[:i]))
	ini := pos - 40
	if ini < 0 {
		ini = 0
	}
	fim := pos + len([]rune(termoNorm)) + 40
	if fim > len(runas) {
		fim = len(runas)
	}
	_ = normRunas
	t := strings.TrimSpace(string(runas[ini:fim]))
	if ini > 0 {
		t = "…" + t
	}
	if fim < len(runas) {
		t += "…"
	}
	return t
}

func checarBlameless(inc Incidente) []AchadoCulpa {
	textos := []struct{ onde, texto string }{{"resumo", inc.Resumo}}
	for i, p := range inc.Porques {
		textos = append(textos, struct{ onde, texto string }{fmt.Sprintf("porquê %d", i+1), p})
	}
	for _, e := range inc.Eventos {
		textos = append(textos, struct{ onde, texto string }{"evento " + e.Hora, e.Descricao})
	}
	for _, a := range inc.Acoes {
		textos = append(textos, struct{ onde, texto string }{"ação", a.Titulo})
	}
	achados := []AchadoCulpa{}
	vistos := map[string]bool{}
	for _, t := range textos {
		norm := semAcentos(t.texto)
		for _, tc := range termosCulpa {
			if strings.Contains(norm, tc.termo) {
				chave := tc.termo + "|" + t.onde
				if vistos[chave] {
					continue
				}
				vistos[chave] = true
				achados = append(achados, AchadoCulpa{
					Termo: tc.termo, Onde: t.onde,
					Trecho: trechoDe(t.texto, tc.termo), Sugestao: tc.sugestao,
				})
			}
		}
	}
	return achados
}

func acaoConcluida(status string) bool {
	s := semAcentos(strings.TrimSpace(status))
	for _, ok := range []string{"concluida", "concluido", "feita", "feito", "done", "fechada", "fechado", "resolvida"} {
		if s == ok {
			return true
		}
	}
	return false
}

func semDono(dono string) bool {
	d := semAcentos(strings.TrimSpace(dono))
	return d == "" || d == "-" || d == "—" || d == "ninguem" || d == "a definir" || d == "tbd"
}

// Analisar produz o relatório completo do postmortem.
func Analisar(inc Incidente) Relatorio {
	rel := Relatorio{
		Titulo: strings.TrimSpace(inc.Titulo), Severidade: strings.TrimSpace(inc.Severidade),
		Timeline: []EventoTimeline{}, Culpa: []AchadoCulpa{},
		Deducoes: []Deducao{}, Avisos: []string{},
	}
	deduz := func(pontos int, motivo string) {
		if pontos > 0 {
			rel.Deducoes = append(rel.Deducoes, Deducao{Motivo: motivo, Pontos: pontos})
		}
	}

	inicio, okI := parseData(inc.Inicio)
	deteccao, okD := parseData(inc.Deteccao)
	mitigacao, okM := parseData(inc.Mitigacao)
	resolucao, okR := parseData(inc.Resolucao)
	referencia, okRef := parseData(inc.Referencia)
	if okRef {
		rel.Referencia = referencia.Format("2006-01-02")
	} else {
		rel.Avisos = append(rel.Avisos, "referência ausente/inválida: ações vencidas não foram conferidas")
	}

	marcos := []struct {
		nome string
		ok   bool
	}{{"início", okI}, {"detecção", okD}, {"mitigação", okM}, {"resolução", okR}}
	for _, m := range marcos {
		if !m.ok {
			deduz(6, "marco de "+m.nome+" ausente ou fora do formato RFC3339")
		}
	}
	rel.MTTDMinutos = minutos(inicio, deteccao, okI, okD)
	rel.MTTMMinutos = minutos(deteccao, mitigacao, okD, okM)
	rel.MTTRMinutos = minutos(inicio, resolucao, okI, okR)
	if (okI && okD && deteccao.Before(inicio)) || (okD && okM && mitigacao.Before(deteccao)) ||
		(okM && okR && resolucao.Before(mitigacao)) {
		deduz(8, "marcos fora de ordem cronológica (início ≤ detecção ≤ mitigação ≤ resolução)")
		rel.Avisos = append(rel.Avisos, "marcos fora de ordem: confira os horários antes de arquivar")
	}
	switch {
	case rel.MTTDMinutos > 60:
		deduz(10, fmt.Sprintf("detecção lenta: MTTD de %d min (> 60)", rel.MTTDMinutos))
	case rel.MTTDMinutos > 30:
		deduz(6, fmt.Sprintf("detecção demorada: MTTD de %d min (> 30)", rel.MTTDMinutos))
	}
	switch {
	case rel.MTTRMinutos > 480:
		deduz(12, fmt.Sprintf("incidente longo: MTTR de %d min (> 8h)", rel.MTTRMinutos))
	case rel.MTTRMinutos > 240:
		deduz(8, fmt.Sprintf("incidente longo: MTTR de %d min (> 4h)", rel.MTTRMinutos))
	}

	// Timeline ordenada + maior lacuna.
	type evOrd struct {
		ev Evento
		t  time.Time
		ok bool
	}
	evs := make([]evOrd, 0, len(inc.Eventos))
	for _, e := range inc.Eventos {
		t, ok := parseData(e.Hora)
		if !ok {
			rel.Avisos = append(rel.Avisos, "evento com hora inválida: "+e.Hora+" — "+e.Descricao)
		}
		evs = append(evs, evOrd{e, t, ok})
	}
	sort.SliceStable(evs, func(i, j int) bool {
		if evs[i].ok != evs[j].ok {
			return evs[i].ok
		}
		return evs[i].t.Before(evs[j].t)
	})
	for _, e := range evs {
		mins := -1
		if e.ok && okI {
			mins = int(e.t.Sub(inicio).Minutes())
		}
		rel.Timeline = append(rel.Timeline, EventoTimeline{
			Hora: e.ev.Hora, Tipo: e.ev.Tipo, Descricao: e.ev.Descricao, MinutosDesdeInicio: mins,
		})
	}
	for i := 1; i < len(evs); i++ {
		if !evs[i].ok || !evs[i-1].ok {
			continue
		}
		gap := int(evs[i].t.Sub(evs[i-1].t).Minutes())
		if gap > rel.MaiorLacuna.Minutos {
			rel.MaiorLacuna = Lacuna{
				Minutos: gap, De: evs[i-1].ev.Hora, Ate: evs[i].ev.Hora,
				Entre: evs[i-1].ev.Descricao + " → " + evs[i].ev.Descricao,
			}
		}
	}
	if len(inc.Eventos) < 3 {
		deduz(8, fmt.Sprintf("timeline pobre: %d evento(s), o mínimo útil é 3", len(inc.Eventos)))
	}
	switch {
	case rel.MaiorLacuna.Minutos > 120:
		deduz(10, fmt.Sprintf("maior lacuna da timeline: %d min sem registro (> 120)", rel.MaiorLacuna.Minutos))
	case rel.MaiorLacuna.Minutos > 60:
		deduz(6, fmt.Sprintf("maior lacuna da timeline: %d min sem registro (> 60)", rel.MaiorLacuna.Minutos))
	}

	// 5 porquês.
	porques := []string{}
	for _, p := range inc.Porques {
		if strings.TrimSpace(p) != "" {
			porques = append(porques, strings.TrimSpace(p))
		}
	}
	rel.Porques.Quantidade = len(porques)
	rel.Porques.Completo = len(porques) >= 5
	if len(porques) > 0 {
		ultimo := porques[len(porques)-1]
		rel.Porques.UltimoPorque = ultimo
		norm := semAcentos(ultimo)
		for _, sinal := range sinaisSistemicos {
			if strings.Contains(norm, sinal) {
				rel.Porques.CausaSistemica = true
				break
			}
		}
	}
	if faltam := 5 - len(porques); faltam > 0 {
		deduz(faltam*4, fmt.Sprintf("5 porquês incompletos: %d de 5 (faltam %d)", len(porques), faltam))
	}
	if len(porques) > 0 && !rel.Porques.CausaSistemica {
		deduz(8, "último porquê não chega a causa sistêmica (processo/alerta/automação…)")
	}

	// Ações.
	rel.Acoes = AnaliseAcoes{
		Total: len(inc.Acoes), Vencidas: []string{}, SemDono: []string{}, SemPrazo: []string{},
	}
	for _, a := range inc.Acoes {
		if acaoConcluida(a.Status) {
			rel.Acoes.Concluidas++
			continue
		}
		rel.Acoes.Abertas++
		if semDono(a.Dono) {
			rel.Acoes.SemDono = append(rel.Acoes.SemDono, a.Titulo)
		}
		prazo, okPrazo := parseData(a.Prazo)
		if !okPrazo {
			rel.Acoes.SemPrazo = append(rel.Acoes.SemPrazo, a.Titulo)
		} else if okRef && prazo.Before(referencia) {
			rel.Acoes.Vencidas = append(rel.Acoes.Vencidas,
				fmt.Sprintf("%s (prazo %s, dono: %s)", a.Titulo, prazo.Format("2006-01-02"), donoOu(a.Dono)))
		}
	}
	if len(inc.Acoes) == 0 {
		deduz(12, "nenhuma ação de melhoria registrada")
	}
	deduz(min(18, 6*len(rel.Acoes.Vencidas)),
		fmt.Sprintf("%d ação(ões) vencida(s) em aberto na referência", len(rel.Acoes.Vencidas)))
	deduz(min(15, 5*len(rel.Acoes.SemDono)),
		fmt.Sprintf("%d ação(ões) aberta(s) sem dono", len(rel.Acoes.SemDono)))
	deduz(min(9, 3*len(rel.Acoes.SemPrazo)),
		fmt.Sprintf("%d ação(ões) aberta(s) sem prazo válido", len(rel.Acoes.SemPrazo)))

	// Blameless.
	rel.Culpa = checarBlameless(inc)
	rel.BlamelessOK = len(rel.Culpa) == 0
	deduz(min(15, 5*len(rel.Culpa)),
		fmt.Sprintf("%d trecho(s) com linguagem de culpa (postmortem é blameless)", len(rel.Culpa)))

	// Documento.
	if rel.Titulo == "" {
		deduz(5, "sem título")
	}
	resumo := strings.TrimSpace(inc.Resumo)
	switch {
	case resumo == "":
		deduz(8, "sem resumo do que aconteceu e do impacto")
	case len([]rune(resumo)) < 40:
		deduz(4, "resumo curto demais para registrar impacto e aprendizado")
	}
	if rel.Severidade == "" {
		deduz(3, "sem severidade declarada")
	}

	nota := 100
	for _, d := range rel.Deducoes {
		nota -= d.Pontos
	}
	if nota < 0 {
		nota = 0
	}
	rel.Nota = nota
	switch {
	case nota >= 85:
		rel.Veredito = "exemplar — aprendizado registrado"
	case nota >= 70:
		rel.Veredito = "bom, com ajustes pontuais"
	case nota >= 50:
		rel.Veredito = "incompleto — reforçar antes de arquivar"
	default:
		rel.Veredito = "refazer — falta o essencial"
	}
	return rel
}

func donoOu(d string) string {
	if semDono(d) {
		return "ninguém"
	}
	return strings.TrimSpace(d)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// AnalisarJSON aceita o objeto do incidente direto.
func AnalisarJSON(dados []byte) (Relatorio, error) {
	var inc Incidente
	if err := json.Unmarshal(dados, &inc); err != nil {
		return Relatorio{}, fmt.Errorf("JSON de incidente inválido: %w", err)
	}
	return Analisar(inc), nil
}

func fmtMin(m int) string {
	if m < 0 {
		return "—"
	}
	if m >= 60 {
		return fmt.Sprintf("%d min (%dh%02d)", m, m/60, m%60)
	}
	return fmt.Sprintf("%d min", m)
}

// ResumoTexto é o relatório legível da CLI.
func (r Relatorio) ResumoTexto() string {
	var b strings.Builder
	titulo := r.Titulo
	if titulo == "" {
		titulo = "(sem título)"
	}
	fmt.Fprintf(&b, "CAIXA-PRETA DE INCIDENTES — ARA 764 Postmortem Assistant\n")
	fmt.Fprintf(&b, "Incidente: %s", titulo)
	if r.Severidade != "" {
		fmt.Fprintf(&b, " · severidade %s", r.Severidade)
	}
	if r.Referencia != "" {
		fmt.Fprintf(&b, " · referência %s", r.Referencia)
	}
	fmt.Fprintf(&b, "\nNota %d/100 — %s\n\n", r.Nota, r.Veredito)
	fmt.Fprintf(&b, "Tempos: MTTD (início→detecção) %s · MTTM (detecção→mitigação) %s · MTTR (início→resolução) %s\n",
		fmtMin(r.MTTDMinutos), fmtMin(r.MTTMMinutos), fmtMin(r.MTTRMinutos))
	fmt.Fprintf(&b, "\nFita da timeline (%d eventos):\n", len(r.Timeline))
	for _, e := range r.Timeline {
		marca := "  +?   "
		if e.MinutosDesdeInicio >= 0 {
			marca = fmt.Sprintf("  +%4d ", e.MinutosDesdeInicio)
		}
		hora := e.Hora
		if t, ok := parseData(e.Hora); ok {
			hora = t.Format("15:04")
		}
		fmt.Fprintf(&b, "%smin %s [%s] %s\n", marca, hora, e.Tipo, e.Descricao)
	}
	if r.MaiorLacuna.Minutos > 0 {
		fmt.Fprintf(&b, "Maior lacuna: %d min entre %s e %s\n", r.MaiorLacuna.Minutos,
			horaCurta(r.MaiorLacuna.De), horaCurta(r.MaiorLacuna.Ate))
	}
	fmt.Fprintf(&b, "\n5 porquês: %d registrado(s)", r.Porques.Quantidade)
	if r.Porques.Completo {
		b.WriteString(" (completo)")
	}
	if r.Porques.CausaSistemica {
		b.WriteString(" · chega a causa sistêmica ✓")
	} else if r.Porques.Quantidade > 0 {
		b.WriteString(" · NÃO chega a causa sistêmica")
	}
	b.WriteString("\n")
	if r.Porques.UltimoPorque != "" {
		fmt.Fprintf(&b, "  último: %s\n", r.Porques.UltimoPorque)
	}
	fmt.Fprintf(&b, "\nAções: %d no total, %d aberta(s), %d concluída(s)\n",
		r.Acoes.Total, r.Acoes.Abertas, r.Acoes.Concluidas)
	for _, v := range r.Acoes.Vencidas {
		fmt.Fprintf(&b, "  [vencida] %s\n", v)
	}
	for _, v := range r.Acoes.SemDono {
		fmt.Fprintf(&b, "  [sem dono] %s\n", v)
	}
	for _, v := range r.Acoes.SemPrazo {
		fmt.Fprintf(&b, "  [sem prazo] %s\n", v)
	}
	if r.BlamelessOK {
		b.WriteString("\nBlameless: nenhuma linguagem de culpa encontrada ✓\n")
	} else {
		fmt.Fprintf(&b, "\nBlameless: %d trecho(s) para reformular:\n", len(r.Culpa))
		for _, c := range r.Culpa {
			fmt.Fprintf(&b, "  [%s em %s] \"%s\"\n      → %s\n", c.Termo, c.Onde, c.Trecho, c.Sugestao)
		}
	}
	if len(r.Deducoes) > 0 {
		b.WriteString("\nDeduções da nota:\n")
		for _, d := range r.Deducoes {
			fmt.Fprintf(&b, "  −%d  %s\n", d.Pontos, d.Motivo)
		}
	}
	for _, a := range r.Avisos {
		fmt.Fprintf(&b, "aviso: %s\n", a)
	}
	return b.String()
}

func horaCurta(s string) string {
	if t, ok := parseData(s); ok {
		// mantém o dia quando não é só hora do mesmo dia da fita
		return t.Format("02/01 15:04")
	}
	return s
}
