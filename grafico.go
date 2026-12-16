package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha a linha do tempo da demo: uma faixa por cena,
// um losango por cue, determinístico byte a byte.
func GraficoSVG() string {
	r, err := Montar(ProjetoDemo())
	if err != nil {
		panic(err)
	}
	const larg, margem = 920.0, 150.0
	util := larg - margem - 30
	altura := 120 + len(r.Cenas)*86
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"920\" height=\"%d\" viewBox=\"0 0 920 %d\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"920\" height=\"%d\" fill=\"#241a12\"/>\n", altura)
	b.WriteString("<text x=\"30\" y=\"42\" font-family=\"Georgia,serif\" font-size=\"24\" fill=\"#f0dfc2\">ARA 866 · Foley Studio</text>\n")
	fmt.Fprintf(&b, "<text x=\"30\" y=\"66\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#c9ab7c\">cue sheet de “%s” · %d cues · %s de filme</text>\n",
		html.EscapeString(r.Titulo), r.TotalCues, formatarTempo(r.DuracaoTotalS))
	cores := []string{"#d9a441", "#b7c26a", "#7fb2c9", "#d97b5a"}
	for i, cena := range r.Cenas {
		y := 96 + i*86
		cor := cores[i%len(cores)]
		x0 := margem + cena.InicioS/r.DuracaoTotalS*util
		x1 := margem + cena.FimS/r.DuracaoTotalS*util
		fmt.Fprintf(&b, "<text x=\"30\" y=\"%d\" font-family=\"Georgia,serif\" font-size=\"14\" fill=\"#f0dfc2\">%s</text>\n",
			y+26, html.EscapeString(cena.Nome))
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%d\" width=\"%.1f\" height=\"44\" rx=\"6\" fill=\"#38281a\" stroke=\"%s\"/>\n",
			x0, y, x1-x0, cor)
		for _, cue := range cena.Cues {
			cx := margem + cue.TempoAbsS/r.DuracaoTotalS*util
			cy := float64(y + 22)
			fmt.Fprintf(&b, "<path d=\"M%.1f %.1f L%.1f %.1f L%.1f %.1f L%.1f %.1f Z\" fill=\"%s\"/>\n",
				cx, cy-13, cx+10, cy, cx, cy+13, cx-10, cy, cor)
			fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"11\" fill=\"#c9ab7c\">%s</text>\n",
				cx, y+62, cue.Numero)
		}
	}
	for s := 0.0; s <= r.DuracaoTotalS; s += 10 {
		x := margem + s/r.DuracaoTotalS*util
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"11\" fill=\"#8a7355\">%s</text>\n",
			x, altura-14, formatarTempo(s))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
