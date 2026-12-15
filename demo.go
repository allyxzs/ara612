// demo.go — demonstração determinística e offline do ARA 612.
// Oito fichas fictícias caem na prancheta: três viram linha de planilha
// e cartão de CRM, uma é duplicada e quatro vão para a gaveta de
// revisão com motivo. Nenhuma rede, nenhum segredo, valores fixos.
package main

import (
	"fmt"
	"sort"
	"strings"
)

func formularioDemo() Formulario {
	um, quatro := 1.0, 4.0
	return Formulario{
		Nome: "Inscrição — Oficina de Cerâmica",
		Campos: []Campo{
			{Nome: "nome", Rotulo: "Nome completo", Tipo: "texto", Obrigatorio: true},
			{Nome: "email", Rotulo: "E-mail", Tipo: "email", Obrigatorio: true},
			{Nome: "telefone", Rotulo: "Telefone", Tipo: "telefone"},
			{Nome: "turma", Rotulo: "Turma", Tipo: "escolha", Obrigatorio: true, Opcoes: []string{"manhã", "tarde", "noite"}},
			{Nome: "vagas", Rotulo: "Vagas", Tipo: "numero", Obrigatorio: true, Minimo: &um, Maximo: &quatro},
			{Nome: "newsletter", Rotulo: "Receber novidades", Tipo: "caixa"},
		},
	}
}

func respostasDemo() []Resposta {
	return []Resposta{
		{"nome": "Marina Duarte", "email": "marina@exemplo.com", "telefone": "(11) 98765-4321", "turma": "manhã", "vagas": 2.0, "newsletter": true},
		{"nome": "Paulo Serra", "email": "paulo@exemplo.com", "turma": "tarde", "vagas": 1.0, "newsletter": false},
		{"nome": "Marina Duarte", "email": "MARINA@exemplo.com", "turma": "noite", "vagas": 1.0},
		{"nome": "Lia Prado", "email": "lia@@exemplo", "turma": "manhã", "vagas": 1.0},
		{"email": "rafa@exemplo.com", "turma": "tarde", "vagas": 2.0},
		{"nome": "Theo Ramos", "email": "theo@exemplo.com", "turma": "madrugada", "vagas": 1.0},
		{"nome": "Bia Lemos", "email": "bia@exemplo.com", "telefone": "(21) 97654-3210", "turma": "noite", "vagas": 3.0, "newsletter": true},
		{"nome": "Caio Melo", "email": "caio@exemplo.com", "turma": "manhã", "vagas": 9.0},
	}
}

func resultadoDemo() Resultado {
	res, err := Processar(formularioDemo(), respostasDemo())
	if err != nil {
		panic(err) // dados da demo são fixos e válidos por construção
	}
	return res
}

var rotuloGaveta = map[string]string{
	"crm":       "CRM + planilha",
	"planilha":  "planilha",
	"revisao":   "REVISÃO",
	"duplicada": "duplicada",
}

func relatorio(res Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Prancheta: %s\n", res.Formulario)
	fmt.Fprintf(&b, "Fichas recebidas: %d\n\n", res.Total)
	for _, f := range res.Fichas {
		linha := fmt.Sprintf("  ficha %d  %-16s %-14s %s", f.Indice, f.Resumo, rotuloGaveta[f.Gaveta], f.Email)
		b.WriteString(strings.TrimRight(linha, " ") + "\n")
		for _, m := range f.Motivos {
			fmt.Fprintf(&b, "           ↳ %s\n", m)
		}
	}
	fmt.Fprintf(&b, "\nGavetas: planilha %d linhas · CRM %d cartões · revisão %d · duplicadas %d\n",
		res.Planilha, res.CRM, res.Revisao, res.Duplicadas)
	fmt.Fprintf(&b, "Taxa de fichas válidas: %s%% (%d de %d)\n", strings.Replace(fmt.Sprintf("%.1f", res.TaxaValidas), ".", ",", 1), res.Planilha, res.Total)
	if len(res.ErrosPorCampo) > 0 {
		campos := make([]string, 0, len(res.ErrosPorCampo))
		for c := range res.ErrosPorCampo {
			campos = append(campos, c)
		}
		sort.Strings(campos)
		partes := make([]string, len(campos))
		for i, c := range campos {
			partes[i] = fmt.Sprintf("%s %d", c, res.ErrosPorCampo[c])
		}
		fmt.Fprintf(&b, "Erros por campo: %s\n", strings.Join(partes, " · "))
	}
	for campo, contagem := range res.Escolhas {
		opcoes := make([]string, 0, len(contagem))
		for op := range contagem {
			opcoes = append(opcoes, op)
		}
		sort.Strings(opcoes)
		partes := make([]string, len(opcoes))
		for i, op := range opcoes {
			partes[i] = fmt.Sprintf("%s %d", op, contagem[op])
		}
		fmt.Fprintf(&b, "Escolhas em %s (válidas): %s\n", campo, strings.Join(partes, " · "))
	}
	return b.String()
}

func rodarDemo() string {
	return "ARA 612 — Formulários Vivos · demo offline (fichas fictícias, simulação local)\n\n" +
		relatorio(resultadoDemo()) +
		"\nPlanilha gerada (CSV):\n" + resultadoDemo().CSVPlanilha() +
		"\nNada saiu desta máquina: planilha e CRM aqui são arquivos locais.\n" +
		"Para enviar a um serviço real, use \"enviar\" com a URL e a credencial suas.\n"
}
