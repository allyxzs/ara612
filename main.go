// main.go — CLI do ARA 612 Formulários Vivos.
//
// Integração externa só no comando "enviar", com --url indicada pelo
// usuário e credencial na variável ARA612_TOKEN (mascarada na saída).
// Demo, testes e CI nunca tocam a rede.
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const versao = "1.0.0"

const ajuda = `ARA 612 — Formulários Vivos
A prancheta da recepção: cada resposta cai na gaveta certa —
planilha, CRM ou revisão — sem sair da sua máquina.

Uso:
  ara612 demo                       triagem das 8 fichas fictícias (offline)
  ara612 processar <form.json> <respostas.json>
                                    tria respostas reais e imprime o relatório
  ara612 exportar <form.json> <respostas.json> [planilha.csv] [crm.json]
                                    grava a planilha CSV e os cartões de CRM
  ara612 enviar <form.json> <respostas.json> --url https://seu-servico/hook
                                    envia os cartões válidos (JSON) para a URL
                                    que VOCÊ indicar; credencial opcional na
                                    variável ARA612_TOKEN (nunca impressa)
  ara612 serve [porta]              prancheta web em http://127.0.0.1:6120
  ara612 grafico [arquivo]          gera o SVG das gavetas da demo
                                    (padrão: assets/grafico.svg)
  ara612 versao                     mostra a versão
  ara612 help                       esta ajuda

Sem --url não há envio: demo e processar são 100% locais.
`

func erroUso(msg string) {
	fmt.Fprintln(os.Stderr, "erro:", msg)
	os.Exit(2)
}

func lerPar(formArq, respArq string) Resultado {
	dadosForm, err := os.ReadFile(formArq)
	if err != nil {
		erroUso(err.Error())
	}
	form, err := LerFormulario(dadosForm)
	if err != nil {
		erroUso(err.Error())
	}
	dadosResp, err := os.ReadFile(respArq)
	if err != nil {
		erroUso(err.Error())
	}
	respostas, err := LerRespostas(dadosResp)
	if err != nil {
		erroUso(err.Error())
	}
	res, err := Processar(form, respostas)
	if err != nil {
		erroUso(err.Error())
	}
	return res
}

// enviarCartões faz o POST real — só chamado com URL do usuário.
func enviarCartoes(url, token, corpoJSON string) (int, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(corpoJSON))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cliente := &http.Client{Timeout: 15 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 612 Formulários Vivos %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "processar":
		if len(args) != 3 {
			erroUso("uso: ara612 processar <form.json> <respostas.json>")
		}
		fmt.Print(relatorio(lerPar(args[1], args[2])))
	case "exportar":
		if len(args) < 3 || len(args) > 5 {
			erroUso("uso: ara612 exportar <form.json> <respostas.json> [planilha.csv] [crm.json]")
		}
		res := lerPar(args[1], args[2])
		planilha, crm := "planilha.csv", "crm.json"
		if len(args) > 3 {
			planilha = args[3]
		}
		if len(args) > 4 {
			crm = args[4]
		}
		if err := os.WriteFile(planilha, []byte(res.CSVPlanilha()), 0o644); err != nil {
			erroUso(err.Error())
		}
		if err := os.WriteFile(crm, []byte(res.JSONCRM()), 0o644); err != nil {
			erroUso(err.Error())
		}
		fmt.Printf("planilha: %s (%d linhas) · CRM: %s (%d cartões) · revisão: %d · duplicadas: %d\n",
			planilha, res.Planilha, crm, res.CRM, res.Revisao, res.Duplicadas)
	case "enviar":
		url := ""
		var arquivos []string
		for i := 1; i < len(args); i++ {
			if args[i] == "--url" && i+1 < len(args) {
				url = args[i+1]
				i++
			} else if strings.HasPrefix(args[i], "--url=") {
				url = strings.TrimPrefix(args[i], "--url=")
			} else {
				arquivos = append(arquivos, args[i])
			}
		}
		if len(arquivos) != 2 {
			erroUso("uso: ara612 enviar <form.json> <respostas.json> --url https://seu-servico/hook")
		}
		if url == "" {
			erroUso("sem --url não há envio: indique explicitamente o destino (demo/processar são locais)")
		}
		if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://127.0.0.1") && !strings.HasPrefix(url, "http://localhost") {
			erroUso("a URL deve ser https:// (http só para localhost)")
		}
		res := lerPar(arquivos[0], arquivos[1])
		token := os.Getenv("ARA612_TOKEN")
		credencial := "sem credencial"
		if token != "" {
			credencial = "credencial " + MascararSegredo(token)
		}
		fmt.Printf("enviando %d cartões válidos para %s (%s)…\n", res.CRM, url, credencial)
		status, err := enviarCartoes(url, token, res.JSONCRM())
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro no envio:", err)
			os.Exit(1)
		}
		fmt.Printf("resposta do serviço: HTTP %d\n", status)
		if status < 200 || status >= 300 {
			os.Exit(1)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			erroUso(err.Error())
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6120
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				erroUso("porta inválida: " + args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		erroUso("comando desconhecido: " + args[0] + " (tente: ara612 help)")
	}
}
