// web.go — servidor local do ARA 612 (só 127.0.0.1).
// Rotas: GET / (prancheta), GET /api/health, GET /api/demo,
// POST /api/processar {formulario, respostas}.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, paginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara612", "nome": "Formulários Vivos", "versao": versao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}
		escreverJSON(w, resultadoDemo())
	})
	mux.HandleFunc("/api/processar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}
		var entrada struct {
			Formulario Formulario `json:"formulario"`
			Respostas  []Resposta `json:"respostas"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		if err := dec.Decode(&entrada); err != nil {
			escreverErro(w, "JSON inválido: "+err.Error())
			return
		}
		res, err := Processar(entrada.Formulario, entrada.Respostas)
		if err != nil {
			escreverErro(w, err.Error())
			return
		}
		escreverJSON(w, res)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func escreverErro(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": msg})
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	ouvinte, err := net.Listen("tcp", endereco)
	if err != nil {
		return err
	}
	fmt.Printf("ARA 612 — Formulários Vivos em http://%s (só local, Ctrl+C para parar)\n", endereco)
	return http.Serve(ouvinte, novoMux())
}
