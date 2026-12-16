package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	mux := NovoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agente":"ara866"`) ||
		!strings.Contains(rec.Body.String(), `"porta":8660`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.TotalCues != 10 {
		t.Fatalf("demo: err=%v cues=%d", err, res.TotalCues)
	}
}

func TestPostCuesheetEPagina(t *testing.T) {
	mux := NovoMux()
	corpo := `{"titulo":"Teste","cenas":[{"nome":"Rua","inicio_s":0,"duracao_s":10,` +
		`"cues":[{"tempo_s":2,"acao":"passos na areia","intensidade":4}]}]}`
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/cuesheet", strings.NewReader(corpo)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "C1.1") {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/cuesheet", strings.NewReader(`{"titulo":"x"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("post inválido deveria dar 400, deu %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	pagina := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(pagina, "caixa de cascalho") ||
		!strings.Contains(pagina, "portinha") {
		t.Fatalf("página sem o palco: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/catalogo", nil))
	if !strings.Contains(rec.Body.String(), "celofane") {
		t.Fatal("catálogo sem o truque do fogo")
	}
}
