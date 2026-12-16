package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func responderJSON(w http.ResponseWriter, status int, dados any) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write(corpo)
}

// NovoMux monta as rotas do palco (só 127.0.0.1, sem log de acesso).
func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, PaginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara866", "porta": Porta, "versao": Versao,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, err := Montar(ProjetoDemo())
		if err != nil {
			responderJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, res)
	})
	mux.HandleFunc("GET /api/demo-projeto", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, http.StatusOK, ProjetoDemo())
	})
	mux.HandleFunc("GET /api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		type item struct {
			Chaves   []string `json:"palavras_chave"`
			Objeto   string   `json:"objeto_substituto"`
			Material string   `json:"material"`
			Como     string   `json:"como_gravar"`
			MicCm    int      `json:"mic_cm"`
		}
		itens := []item{}
		for _, t := range Catalogo() {
			itens = append(itens, item{t.Chaves, t.Objeto, t.Material, t.Como, t.MicCm})
		}
		responderJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara866", "truques": itens})
	})
	mux.HandleFunc("POST /api/cuesheet", func(w http.ResponseWriter, r *http.Request) {
		var projeto Projeto
		dec := json.NewDecoder(io.LimitReader(r.Body, 512*1024))
		if err := dec.Decode(&projeto); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": "JSON inválido: " + err.Error()})
			return
		}
		res, err := Montar(projeto)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, res)
	})
	return mux
}

func Servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
	fmt.Printf("ARA 866 Foley Studio em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, NovoMux())
}
