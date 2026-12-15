// formulario.go — núcleo do ARA 612 Formulários Vivos.
//
// Um formulário é uma definição JSON (campos com tipo, obrigatoriedade e
// destino). Cada resposta que chega na prancheta é validada campo a campo
// e cai numa gaveta: "planilha" (linha CSV pronta), "crm" (cartão de
// contato) ou "revisao" (com os motivos). Duplicadas pelo e-mail são
// detectadas e não geram cartão novo. Tudo local e determinístico:
// integração externa (planilha/CRM na nuvem) só acontece no comando
// "enviar", com URL e credencial indicados explicitamente pelo usuário.
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Campo é um campo do formulário.
type Campo struct {
	Nome        string   `json:"nome"`
	Rotulo      string   `json:"rotulo"`
	Tipo        string   `json:"tipo"` // texto|email|telefone|numero|escolha|caixa
	Obrigatorio bool     `json:"obrigatorio"`
	Opcoes      []string `json:"opcoes,omitempty"`
	Minimo      *float64 `json:"minimo,omitempty"`
	Maximo      *float64 `json:"maximo,omitempty"`
}

// Formulario é a definição completa.
type Formulario struct {
	Nome   string  `json:"nome"`
	Campos []Campo `json:"campos"`
}

// Resposta é um envio: mapa campo -> valor (string, número ou bool).
type Resposta map[string]any

// Ficha é uma resposta já triada, com a gaveta de destino.
type Ficha struct {
	Indice  int      `json:"indice"`
	Gaveta  string   `json:"gaveta"` // planilha|crm|revisao|duplicada
	Motivos []string `json:"motivos,omitempty"`
	Email   string   `json:"email_mascarado,omitempty"`
	Resumo  string   `json:"resumo"`
}

// Resultado da triagem de um lote de respostas.
type Resultado struct {
	Formulario    string                    `json:"formulario"`
	Total         int                       `json:"total"`
	Planilha      int                       `json:"planilha"`
	CRM           int                       `json:"crm"`
	Revisao       int                       `json:"revisao"`
	Duplicadas    int                       `json:"duplicadas"`
	TaxaValidas   float64                   `json:"taxa_validas_pct"`
	ErrosPorCampo map[string]int            `json:"erros_por_campo"`
	Escolhas      map[string]map[string]int `json:"escolhas,omitempty"`
	Fichas        []Ficha                   `json:"fichas"`
	linhasCSV     [][]string
	cartoesCRM    []map[string]string
}

var tiposValidos = map[string]bool{
	"texto": true, "email": true, "telefone": true,
	"numero": true, "escolha": true, "caixa": true,
}

var reTelefone = regexp.MustCompile(`^\+?[0-9 ()-]{8,20}$`)

// ValidarFormulario confere a definição antes de aceitar respostas.
func ValidarFormulario(f Formulario) error {
	if strings.TrimSpace(f.Nome) == "" {
		return fmt.Errorf("formulário sem nome")
	}
	if len(f.Campos) == 0 {
		return fmt.Errorf("formulário %q sem campos", f.Nome)
	}
	vistos := map[string]bool{}
	for _, c := range f.Campos {
		if c.Nome == "" || vistos[c.Nome] {
			return fmt.Errorf("campo com nome vazio ou repetido: %q", c.Nome)
		}
		vistos[c.Nome] = true
		if !tiposValidos[c.Tipo] {
			return fmt.Errorf("campo %q com tipo desconhecido %q", c.Nome, c.Tipo)
		}
		if c.Tipo == "escolha" && len(c.Opcoes) == 0 {
			return fmt.Errorf("campo de escolha %q sem opções", c.Nome)
		}
		if c.Minimo != nil && c.Maximo != nil && *c.Minimo > *c.Maximo {
			return fmt.Errorf("campo %q com mínimo maior que o máximo", c.Nome)
		}
	}
	return nil
}

func textoDe(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "sim"
		}
		return "não"
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}

// validarResposta devolve os motivos de revisão (vazio = válida).
func validarResposta(f Formulario, r Resposta) []string {
	var motivos []string
	for _, c := range f.Campos {
		bruto, presente := r[c.Nome]
		valor := textoDe(bruto)
		if !presente || valor == "" {
			if c.Obrigatorio {
				motivos = append(motivos, c.Nome+": obrigatório vazio")
			}
			continue
		}
		switch c.Tipo {
		case "email":
			end, err := mail.ParseAddress(valor)
			if err != nil || end.Address != valor || !strings.Contains(valor, ".") {
				motivos = append(motivos, c.Nome+": e-mail inválido")
			}
		case "telefone":
			digitos := 0
			for _, ch := range valor {
				if ch >= '0' && ch <= '9' {
					digitos++
				}
			}
			if !reTelefone.MatchString(valor) || digitos < 8 || digitos > 15 {
				motivos = append(motivos, c.Nome+": telefone inválido")
			}
		case "numero":
			n, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", 1), 64)
			if err != nil {
				motivos = append(motivos, c.Nome+": não é número")
				break
			}
			if c.Minimo != nil && n < *c.Minimo {
				motivos = append(motivos, fmt.Sprintf("%s: abaixo do mínimo %s", c.Nome, textoDe(*c.Minimo)))
			}
			if c.Maximo != nil && n > *c.Maximo {
				motivos = append(motivos, fmt.Sprintf("%s: acima do máximo %s", c.Nome, textoDe(*c.Maximo)))
			}
		case "escolha":
			ok := false
			for _, op := range c.Opcoes {
				if valor == op {
					ok = true
				}
			}
			if !ok {
				motivos = append(motivos, c.Nome+": opção fora da lista")
			}
		case "caixa":
			if _, ehBool := bruto.(bool); !ehBool && valor != "sim" && valor != "não" {
				motivos = append(motivos, c.Nome+": caixa deve ser sim/não")
			}
		}
	}
	// Campos desconhecidos também vão para revisão: nada some em silêncio.
	conhecidos := map[string]bool{}
	for _, c := range f.Campos {
		conhecidos[c.Nome] = true
	}
	var extras []string
	for nome := range r {
		if !conhecidos[nome] {
			extras = append(extras, nome)
		}
	}
	sort.Strings(extras)
	for _, nome := range extras {
		motivos = append(motivos, nome+": campo não existe no formulário")
	}
	return motivos
}

// MascararEmail mostra só o começo e o domínio: ma•••@exemplo.com.
func MascararEmail(email string) string {
	partes := strings.SplitN(email, "@", 2)
	if len(partes) != 2 || partes[0] == "" {
		return "•••"
	}
	local := []rune(partes[0])
	visiveis := 2
	if len(local) < visiveis {
		visiveis = len(local)
	}
	return string(local[:visiveis]) + "•••@" + partes[1]
}

// MascararSegredo mostra só os 4 últimos caracteres: ••••1234.
func MascararSegredo(s string) string {
	r := []rune(s)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}

func campoEmail(f Formulario) string {
	for _, c := range f.Campos {
		if c.Tipo == "email" {
			return c.Nome
		}
	}
	return ""
}

// Processar tria o lote: válida vira linha de planilha e, havendo campo
// de e-mail, também cartão de CRM (a gaveta registrada é "crm" quando o
// cartão é novo; sem e-mail, "planilha"). Inválida vai para "revisao" e
// e-mail repetido para "duplicada" — sem gerar cartão nem linha nova.
func Processar(f Formulario, respostas []Resposta) (Resultado, error) {
	if err := ValidarFormulario(f); err != nil {
		return Resultado{}, err
	}
	res := Resultado{
		Formulario:    f.Nome,
		Total:         len(respostas),
		ErrosPorCampo: map[string]int{},
		Escolhas:      map[string]map[string]int{},
	}
	cabecalho := make([]string, len(f.Campos))
	for i, c := range f.Campos {
		cabecalho[i] = c.Nome
	}
	res.linhasCSV = append(res.linhasCSV, cabecalho)
	nomeEmail := campoEmail(f)
	emailsVistos := map[string]int{}

	for i, r := range respostas {
		ficha := Ficha{Indice: i + 1}
		email := ""
		if nomeEmail != "" {
			email = strings.ToLower(textoDe(r[nomeEmail]))
			if email != "" {
				ficha.Email = MascararEmail(email)
			}
		}
		motivos := validarResposta(f, r)
		switch {
		case len(motivos) > 0:
			ficha.Gaveta = "revisao"
			ficha.Motivos = motivos
			res.Revisao++
			for _, m := range motivos {
				campo := strings.SplitN(m, ":", 2)[0]
				res.ErrosPorCampo[campo]++
			}
		case email != "" && emailsVistos[email] > 0:
			ficha.Gaveta = "duplicada"
			ficha.Motivos = []string{fmt.Sprintf("e-mail já recebido na ficha %d", emailsVistos[email])}
			res.Duplicadas++
		default:
			if email != "" {
				emailsVistos[email] = i + 1
			}
			linha := make([]string, len(f.Campos))
			cartao := map[string]string{}
			for j, c := range f.Campos {
				linha[j] = textoDe(r[c.Nome])
				cartao[c.Nome] = linha[j]
				if c.Tipo == "escolha" && linha[j] != "" {
					if res.Escolhas[c.Nome] == nil {
						res.Escolhas[c.Nome] = map[string]int{}
					}
					res.Escolhas[c.Nome][linha[j]]++
				}
			}
			res.linhasCSV = append(res.linhasCSV, linha)
			res.Planilha++
			if nomeEmail != "" {
				res.cartoesCRM = append(res.cartoesCRM, cartao)
				res.CRM++
				ficha.Gaveta = "crm"
			} else {
				ficha.Gaveta = "planilha"
			}
		}
		ficha.Resumo = resumoFicha(f, r)
		res.Fichas = append(res.Fichas, ficha)
	}
	if res.Total > 0 {
		res.TaxaValidas = float64(res.Planilha) / float64(res.Total) * 100
	}
	return res, nil
}

func resumoFicha(f Formulario, r Resposta) string {
	for _, c := range f.Campos {
		if c.Tipo == "texto" {
			if v := textoDe(r[c.Nome]); v != "" {
				return v
			}
		}
	}
	return "(sem nome)"
}

// CSVPlanilha devolve a planilha (cabeçalho + linhas válidas) em CSV.
func (r Resultado) CSVPlanilha() string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(r.linhasCSV)
	w.Flush()
	return b.String()
}

// JSONCRM devolve os cartões de CRM (só respostas válidas e novas).
func (r Resultado) JSONCRM() string {
	cartoes := r.cartoesCRM
	if cartoes == nil {
		cartoes = []map[string]string{}
	}
	dados, _ := json.MarshalIndent(cartoes, "", "  ")
	return string(dados) + "\n"
}

// LerFormulario / LerRespostas fazem o parse dos JSON de entrada.
func LerFormulario(dados []byte) (Formulario, error) {
	var f Formulario
	if err := json.Unmarshal(dados, &f); err != nil {
		return f, fmt.Errorf("formulário JSON inválido: %w", err)
	}
	return f, ValidarFormulario(f)
}

func LerRespostas(dados []byte) ([]Resposta, error) {
	var rs []Resposta
	if err := json.Unmarshal(dados, &rs); err != nil {
		return nil, fmt.Errorf("respostas JSON inválidas (esperado lista de objetos): %w", err)
	}
	return rs, nil
}
