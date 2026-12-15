// grafico.go — grafico.svg determinístico gerado pelo próprio código:
// fichas da demo por gaveta (planilha/CRM, revisão, duplicadas).
package main

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	res := resultadoDemo()
	type barra struct {
		rotulo string
		valor  int
		cor    string
	}
	barras := []barra{
		{"CRM + planilha", res.CRM, "#2e7d5b"},
		{"Revisão", res.Revisao, "#b3543f"},
		{"Duplicadas", res.Duplicadas, "#c9a227"},
	}
	maximo := 1
	for _, b := range barras {
		if b.valor > maximo {
			maximo = b.valor
		}
	}
	var s strings.Builder
	s.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="360" viewBox="0 0 820 360">` + "\n")
	s.WriteString(`<rect width="820" height="360" fill="#f7f1e3"/>` + "\n")
	s.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#3a2c1c">ARA 612 — fichas da demo por gaveta</text>` + "\n")
	s.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="Georgia,serif" font-size="15" fill="#6b5836">%s · %d fichas · %s%% válidas</text>`+"\n",
		res.Formulario, res.Total, strings.Replace(fmt.Sprintf("%.1f", res.TaxaValidas), ".", ",", 1)))
	for i, b := range barras {
		y := 116 + i*72
		largura := float64(b.valor) / float64(maximo) * 480
		s.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="Georgia,serif" font-size="17" fill="#3a2c1c">%s</text>`+"\n", y+24, b.rotulo))
		s.WriteString(fmt.Sprintf(`<rect x="220" y="%d" width="%.1f" height="34" rx="4" fill="%s"/>`+"\n", y, largura, b.cor))
		s.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="Georgia,serif" font-size="19" fill="#3a2c1c">%d</text>`+"\n", 232+largura, y+24, b.valor))
	}
	s.WriteString(`<text x="40" y="340" font-family="Georgia,serif" font-size="13" fill="#6b5836">Gerado pelo comando grafico do próprio agente — determinístico, offline.</text>` + "\n")
	s.WriteString("</svg>\n")
	return s.String()
}
