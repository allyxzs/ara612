package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorRotas(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara612" {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(corpo), "prancheta") || !strings.Contains(string(corpo), "Arquivo de gavetas") {
		t.Fatal("página sem a prancheta/gavetas")
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var demo Resultado
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.Total != 8 || demo.CRM != 3 || demo.Revisao != 4 {
		t.Fatalf("demo via API: %+v", demo)
	}

	entrada := `{"formulario":{"nome":"Teste","campos":[{"nome":"email","rotulo":"E-mail","tipo":"email","obrigatorio":true}]},
		"respostas":[{"email":"ana@exemplo.com"},{"email":"ruim"}]}`
	resp, err = http.Post(srv.URL+"/api/processar", "application/json", strings.NewReader(entrada))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("processar: %v %v", resp, err)
	}
	var res Resultado
	_ = json.NewDecoder(resp.Body).Decode(&res)
	resp.Body.Close()
	if res.CRM != 1 || res.Revisao != 1 {
		t.Fatalf("processar via API: %+v", res)
	}

	resp, err = http.Post(srv.URL+"/api/processar", "application/json", strings.NewReader(`{quebrado`))
	if err != nil || resp.StatusCode != 400 {
		t.Fatalf("JSON quebrado deveria dar 400: %v %v", resp, err)
	}
	resp.Body.Close()

	resp, err = http.Get(srv.URL + "/nao-existe")
	if err != nil || resp.StatusCode != 404 {
		t.Fatalf("rota desconhecida deveria dar 404: %v", resp)
	}
	resp.Body.Close()
}

func TestEnviarSoComServidorLocal(t *testing.T) {
	// Servidor local de teste (httptest): nenhum serviço externo real.
	var recebido, autorizacao string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dados, _ := io.ReadAll(r.Body)
		recebido = string(dados)
		autorizacao = r.Header.Get("Authorization")
		w.WriteHeader(201)
	}))
	defer srv.Close()

	status, err := enviarCartoes(srv.URL, "token-de-teste-1234", resultadoDemo().JSONCRM())
	if err != nil || status != 201 {
		t.Fatalf("enviar: status=%d err=%v", status, err)
	}
	if autorizacao != "Bearer token-de-teste-1234" {
		t.Fatalf("autorização não enviada ao destino indicado: %q", autorizacao)
	}
	if !strings.Contains(recebido, "marina@exemplo.com") {
		t.Fatal("cartões válidos não chegaram ao destino indicado")
	}
}
