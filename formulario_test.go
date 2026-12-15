package main

import (
	"strings"
	"testing"
)

func TestDemoValoresFixos(t *testing.T) {
	res := resultadoDemo()
	if res.Total != 8 || res.Planilha != 3 || res.CRM != 3 || res.Revisao != 4 || res.Duplicadas != 1 {
		t.Fatalf("demo: total=%d planilha=%d crm=%d revisao=%d dup=%d", res.Total, res.Planilha, res.CRM, res.Revisao, res.Duplicadas)
	}
	if res.TaxaValidas != 37.5 {
		t.Fatalf("taxa = %v, esperado 37.5", res.TaxaValidas)
	}
	for campo, n := range map[string]int{"email": 1, "nome": 1, "turma": 1, "vagas": 1} {
		if res.ErrosPorCampo[campo] != n {
			t.Fatalf("erros[%s] = %d, esperado %d", campo, res.ErrosPorCampo[campo], n)
		}
	}
	if res.Escolhas["turma"]["manhã"] != 1 || res.Escolhas["turma"]["tarde"] != 1 || res.Escolhas["turma"]["noite"] != 1 {
		t.Fatalf("escolhas da demo: %v", res.Escolhas)
	}
	gavetas := []string{"crm", "crm", "duplicada", "revisao", "revisao", "revisao", "crm", "revisao"}
	for i, g := range gavetas {
		if res.Fichas[i].Gaveta != g {
			t.Fatalf("ficha %d na gaveta %s, esperado %s", i+1, res.Fichas[i].Gaveta, g)
		}
	}
}

func TestCSVECRM(t *testing.T) {
	res := resultadoDemo()
	csv := res.CSVPlanilha()
	linhas := strings.Split(strings.TrimRight(csv, "\n"), "\n")
	if len(linhas) != 4 { // cabeçalho + 3 válidas
		t.Fatalf("CSV com %d linhas:\n%s", len(linhas), csv)
	}
	if linhas[0] != "nome,email,telefone,turma,vagas,newsletter" {
		t.Fatalf("cabeçalho inesperado: %s", linhas[0])
	}
	if !strings.Contains(csv, "Marina Duarte,marina@exemplo.com") || strings.Contains(csv, "Caio Melo") {
		t.Fatalf("CSV deveria ter Marina e não Caio:\n%s", csv)
	}
	crm := res.JSONCRM()
	if strings.Count(crm, `"email"`) != 3 || strings.Contains(crm, "theo@") {
		t.Fatalf("CRM inesperado:\n%s", crm)
	}
}

func TestValidacaoTipos(t *testing.T) {
	f := formularioDemo()
	casos := []struct {
		nome     string
		resposta Resposta
		motivo   string
	}{
		{"telefone curto", Resposta{"nome": "Ana", "email": "ana@exemplo.com", "telefone": "123", "turma": "tarde", "vagas": 1.0}, "telefone: telefone inválido"},
		{"vagas texto", Resposta{"nome": "Ana", "email": "ana@exemplo.com", "turma": "tarde", "vagas": "muitas"}, "vagas: não é número"},
		{"vagas abaixo", Resposta{"nome": "Ana", "email": "ana@exemplo.com", "turma": "tarde", "vagas": 0.0}, "vagas: abaixo do mínimo 1"},
		{"campo extra", Resposta{"nome": "Ana", "email": "ana@exemplo.com", "turma": "tarde", "vagas": 1.0, "cor": "azul"}, "cor: campo não existe no formulário"},
		{"caixa estranha", Resposta{"nome": "Ana", "email": "ana@exemplo.com", "turma": "tarde", "vagas": 1.0, "newsletter": "talvez"}, "newsletter: caixa deve ser sim/não"},
	}
	for _, c := range casos {
		motivos := validarResposta(f, c.resposta)
		achou := false
		for _, m := range motivos {
			if m == c.motivo {
				achou = true
			}
		}
		if !achou {
			t.Errorf("%s: motivos %v, esperado conter %q", c.nome, motivos, c.motivo)
		}
	}
	valida := Resposta{"nome": "Ana", "email": "ana@exemplo.com", "turma": "tarde", "vagas": "2,0"}
	if motivos := validarResposta(f, valida); len(motivos) != 0 {
		t.Errorf("resposta válida com motivos: %v", motivos)
	}
}

func TestFormularioInvalido(t *testing.T) {
	if err := ValidarFormulario(Formulario{Nome: "x"}); err == nil {
		t.Fatal("formulário sem campos deveria falhar")
	}
	if err := ValidarFormulario(Formulario{Nome: "x", Campos: []Campo{{Nome: "a", Tipo: "escolha"}}}); err == nil {
		t.Fatal("escolha sem opções deveria falhar")
	}
	if err := ValidarFormulario(Formulario{Nome: "x", Campos: []Campo{{Nome: "a", Tipo: "texto"}, {Nome: "a", Tipo: "texto"}}}); err == nil {
		t.Fatal("campo repetido deveria falhar")
	}
	if _, err := LerRespostas([]byte(`{"nao":"lista"}`)); err == nil {
		t.Fatal("respostas fora de lista deveriam falhar")
	}
}

func TestSemEmailVaiParaPlanilha(t *testing.T) {
	f := Formulario{Nome: "Enquete", Campos: []Campo{{Nome: "voto", Tipo: "escolha", Obrigatorio: true, Opcoes: []string{"sim", "não"}}}}
	res, err := Processar(f, []Resposta{{"voto": "sim"}, {"voto": "sim"}, {"voto": "talvez"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Planilha != 2 || res.CRM != 0 || res.Revisao != 1 || res.Duplicadas != 0 {
		t.Fatalf("sem e-mail: %+v", res)
	}
	if res.Fichas[0].Gaveta != "planilha" {
		t.Fatalf("gaveta = %s", res.Fichas[0].Gaveta)
	}
}

func TestMascaras(t *testing.T) {
	if got := MascararEmail("marina@exemplo.com"); got != "ma•••@exemplo.com" {
		t.Fatalf("MascararEmail = %q", got)
	}
	if got := MascararSegredo("token-secreto-9876"); got != "••••9876" {
		t.Fatalf("MascararSegredo = %q", got)
	}
	if got := MascararSegredo("abc"); got != "••••" {
		t.Fatalf("segredo curto = %q", got)
	}
	// A demo nunca imprime e-mail inteiro nem segredo.
	demo := rodarDemo()
	if strings.Contains(demo, "theo@exemplo.com") && !strings.Contains(demo, "th•••@exemplo.com") {
		t.Fatal("demo deveria mascarar e-mails das fichas")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b || !strings.Contains(a, "37,5% válidas") {
		t.Fatal("gráfico não determinístico ou sem a taxa da demo")
	}
}
