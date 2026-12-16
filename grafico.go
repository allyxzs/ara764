package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha a fita da timeline da demo: eventos sobre o eixo do
// tempo (minutos desde o início) e as barras MTTD/MTTM/recuperação.
// Determinístico byte a byte.
func GraficoSVG() string {
	rel := RelatorioDemo()
	var b strings.Builder
	const W, H = 760, 340
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="760" height="340" fill="#211d18"/>` + "\n")
	fmt.Fprintf(&b, `<text x="28" y="36" font-family="monospace" font-size="18" letter-spacing="2" fill="#ff7a1a">CAIXA-PRETA · FITA DO INCIDENTE (DEMO)</text>`+"\n")
	fmt.Fprintf(&b, `<text x="28" y="58" font-family="monospace" font-size="12" fill="#cbbfa8">%s · nota %d/100 · %s</text>`+"\n",
		html.EscapeString(rel.Titulo), rel.Nota, html.EscapeString(rel.Veredito))

	// fita de gravação
	const x0, x1, yFita = 48, 712, 120
	total := rel.MTTRMinutos
	if total <= 0 {
		total = 1
	}
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="34" fill="#100e0c" stroke="#4a4238"/>`+"\n", x0-12, yFita-17, x1-x0+24)
	for x := x0; x <= x1; x += 16 { // perfurações da fita
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="6" height="5" fill="#3a342c"/>`+"\n", x, yFita-13)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="6" height="5" fill="#3a342c"/>`+"\n", x, yFita+8)
	}
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#ff7a1a" stroke-width="3"/>`+"\n", x0, yFita, x1, yFita)
	cores := map[string]string{
		"deploy": "#cbbfa8", "sintoma": "#e8c832", "deteccao": "#ff7a1a",
		"diagnostico": "#e8c832", "mitigacao": "#7fb069", "recuperacao": "#7fb069",
		"resolucao": "#7fb069",
	}
	for i, e := range rel.Timeline {
		if e.MinutosDesdeInicio < 0 {
			continue
		}
		x := x0 + (x1-x0)*e.MinutosDesdeInicio/total
		cor := cores[e.Tipo]
		if cor == "" {
			cor = "#cbbfa8"
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="7" fill="%s" stroke="#100e0c" stroke-width="2"/>`+"\n", x, yFita, cor)
		rotuloY, ancora := yFita-30, "middle"
		if i%2 == 1 {
			rotuloY = yFita + 46
		}
		if x < 90 {
			ancora = "start"
		}
		if x > W-90 {
			ancora = "end"
		}
		hora := e.Hora
		if t, ok := parseData(e.Hora); ok {
			hora = t.Format("15:04")
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="%s" font-family="monospace" font-size="12" fill="#f2e9d8">%s %s</text>`+"\n",
			x, rotuloY, ancora, hora, html.EscapeString(e.Tipo))
	}
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="11" fill="#8a7d68">maior lacuna sem registro: %d min</text>`+"\n",
		x0-12, yFita+72, rel.MaiorLacuna.Minutos)

	// barras de duração
	recuperacao := rel.MTTRMinutos - rel.MTTDMinutos - rel.MTTMMinutos
	barras := []struct {
		rotulo string
		min    int
		cor    string
	}{
		{"MTTD detecção", rel.MTTDMinutos, "#ff7a1a"},
		{"MTTM mitigação", rel.MTTMMinutos, "#e8c832"},
		{"recuperação até resolver", recuperacao, "#7fb069"},
	}
	y := 228
	for _, barra := range barras {
		largura := 0
		if barra.min > 0 {
			largura = 380 * barra.min / total
		}
		fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="12" fill="#cbbfa8">%s</text>`+"\n", y+14, barra.rotulo)
		fmt.Fprintf(&b, `<rect x="250" y="%d" width="%d" height="18" fill="%s"/>`+"\n", y, largura, barra.cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#f2e9d8">%s</text>`+"\n", 258+largura, y+14, fmtMin(barra.min))
		y += 34
	}
	b.WriteString("</svg>\n")
	return b.String()
}
