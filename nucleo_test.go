package main

import (
	"strings"
	"testing"
)

func TestDemoMontaDezCuesEmTresCenas(t *testing.T) {
	r, err := Montar(ProjetoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalCues != 10 || len(r.Cenas) != 3 {
		t.Fatalf("cues=%d cenas=%d", r.TotalCues, len(r.Cenas))
	}
	if r.DuracaoTotalS != 55 {
		t.Fatalf("duração total %.1f, esperado 55", r.DuracaoTotalS)
	}
	if r.Cenas[0].Cues[0].Numero != "C1.1" || r.Cenas[2].Cues[2].Numero != "C3.3" {
		t.Fatalf("numeração errada: %s %s", r.Cenas[0].Cues[0].Numero, r.Cenas[2].Cues[2].Numero)
	}
	// tempo absoluto = início da cena + tempo na cena
	if got := r.Cenas[1].Cues[3].TempoAbsS; got != 37.5 {
		t.Fatalf("tempo absoluto %.1f, esperado 37.5", got)
	}
}

func TestTruquesConhecidosEObjetoSubstituto(t *testing.T) {
	casos := map[string]string{
		"passos no cascalho": "sapatos",
		"porta rangendo":     "portinha",
		"chuva no telhado":   "arroz",
		"galope do cavalo":   "coco",
		"fogueira acesa":     "celofane",
	}
	for acao, trecho := range casos {
		tec, conhecido := TecnicaPara(acao)
		if !conhecido || !strings.Contains(tec.Objeto, trecho) {
			t.Errorf("%q → %q (conhecido=%v), esperava conter %q", acao, tec.Objeto, conhecido, trecho)
		}
	}
	if _, conhecido := TecnicaPara("teletransporte quântico"); conhecido {
		t.Error("ação desconhecida não deveria ter truque")
	}
}

func TestCuesOrdenadosEAvisoDeProximidade(t *testing.T) {
	p := Projeto{Titulo: "Teste", Cenas: []Cena{{Nome: "Rua", InicioS: 0, DuracaoS: 10, Cues: []CueEntrada{
		{TempoS: 5, Acao: "porta"}, {TempoS: 1, Acao: "passos"}, {TempoS: 1.2, Acao: "chave"},
	}}}}
	r, err := Montar(p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Cenas[0].Cues[0].Acao != "passos" || r.Cenas[0].Cues[2].Acao != "porta" {
		t.Fatalf("ordem errada: %+v", r.Cenas[0].Cues)
	}
	achou := false
	for _, a := range r.Avisos {
		if strings.Contains(a, "0,4s") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("esperava aviso de proximidade, avisos=%v", r.Avisos)
	}
}

func TestIntensidadeAjustaMicERotulo(t *testing.T) {
	p := Projeto{Titulo: "Teste", Cenas: []Cena{{Nome: "Sala", DuracaoS: 10, Cues: []CueEntrada{
		{TempoS: 1, Acao: "porta", Intensidade: 1},
		{TempoS: 5, Acao: "porta", Intensidade: 5},
		{TempoS: 8, Acao: "sino"}, // padrão 3
	}}}}
	r, err := Montar(p)
	if err != nil {
		t.Fatal(err)
	}
	suave, forte, padrao := r.Cenas[0].Cues[0], r.Cenas[0].Cues[1], r.Cenas[0].Cues[2]
	if suave.RotuloForca != "sussurro" || forte.RotuloForca != "estrondo" {
		t.Fatalf("rótulos: %s %s", suave.RotuloForca, forte.RotuloForca)
	}
	if !(suave.MicCm > forte.MicCm) {
		t.Fatalf("mic deveria aproximar no estrondo: %d vs %d", suave.MicCm, forte.MicCm)
	}
	if padrao.Intensidade != 3 || padrao.RotuloForca != "natural" {
		t.Fatalf("padrão errado: %+v", padrao)
	}
	// objeto repetido prepara mais rápido na segunda vez
	if !(forte.PreparacaoS < suave.PreparacaoS) {
		t.Fatalf("preparação repetida deveria cair: %d vs %d", suave.PreparacaoS, forte.PreparacaoS)
	}
}

func TestMateriaisAgregadosESessao(t *testing.T) {
	r, err := Montar(ProjetoDemo())
	if err != nil {
		t.Fatal(err)
	}
	totalUsos := 0
	for _, m := range r.Materiais {
		totalUsos += m.Usos
	}
	if totalUsos != r.TotalCues {
		t.Fatalf("usos de materiais %d != cues %d", totalUsos, r.TotalCues)
	}
	if r.SessaoEstimadaS <= 0 || len(r.PassosGravacao) < 5 {
		t.Fatalf("sessão=%d passos=%d", r.SessaoEstimadaS, len(r.PassosGravacao))
	}
}

func TestValidacaoRejeitaProjetoRuim(t *testing.T) {
	ruins := []Projeto{
		{Titulo: "", Cenas: []Cena{{Nome: "x", DuracaoS: 1}}},
		{Titulo: "x"},
		{Titulo: "x", Cenas: []Cena{{Nome: "y", DuracaoS: 0}}},
		{Titulo: "x", Cenas: []Cena{{Nome: "y", DuracaoS: 5, Cues: []CueEntrada{{TempoS: 9, Acao: "porta"}}}}},
		{Titulo: "x", Cenas: []Cena{{Nome: "y", DuracaoS: 5, Cues: []CueEntrada{{TempoS: 1, Acao: "porta", Intensidade: 9}}}}},
	}
	for i, p := range ruins {
		if _, err := Montar(p); err == nil {
			t.Errorf("caso %d deveria falhar", i)
		}
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if DemoTexto() != DemoTexto() {
		t.Fatal("demo não determinística")
	}
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(DemoTexto(), "A chave da adega") {
		t.Fatal("demo sem o título do curta")
	}
	if !strings.Contains(GraficoSVG(), "C2.4") {
		t.Fatal("gráfico sem os números dos cues")
	}
	if len(Catalogo()) < 15 {
		t.Fatalf("catálogo pequeno demais: %d", len(Catalogo()))
	}
}
