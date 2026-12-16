package main

import "fmt"

// ProjetoDemo é o curta fixo da demonstração (referência 2026-12-16).
func ProjetoDemo() Projeto {
	return Projeto{
		Titulo: "A chave da adega (curta)",
		Cenas: []Cena{
			{Nome: "Quintal de cascalho", InicioS: 0, DuracaoS: 18, Cues: []CueEntrada{
				{TempoS: 1.0, Acao: "passos no cascalho", Detalhe: "chegando devagar", Intensidade: 3},
				{TempoS: 6.5, Acao: "chave no cadeado", Intensidade: 4},
				{TempoS: 9.0, Acao: "porta rangendo", Detalhe: "a adega abre", Intensidade: 4},
			}},
			{Nome: "Dentro da adega", InicioS: 18, DuracaoS: 22, Cues: []CueEntrada{
				{TempoS: 2.0, Acao: "passos na madeira", Intensidade: 2},
				{TempoS: 8.0, Acao: "garrafa de vidro", Detalhe: "tintim na prateleira", Intensidade: 2},
				{TempoS: 14.0, Acao: "tecido da capa", Intensidade: 2},
				{TempoS: 19.5, Acao: "queda de caixa", Intensidade: 5},
			}},
			{Nome: "Chuva na saída", InicioS: 40, DuracaoS: 15, Cues: []CueEntrada{
				{TempoS: 0.5, Acao: "chuva no telhado", Intensidade: 3},
				{TempoS: 4.0, Acao: "passos na lama", Intensidade: 3},
				{TempoS: 11.0, Acao: "porta fechando", Intensidade: 5},
			}},
		},
	}
}

func DemoTexto() string {
	r, err := Montar(ProjetoDemo())
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("ARA 866 Foley Studio — demo determinística (referência 2026-12-16)\n"+
		"Palco de foley caseiro: %d cues em %d cenas, sessão estimada de %d min.\n\n%s",
		r.TotalCues, len(r.Cenas), (r.SessaoEstimadaS+59)/60, TextoFolha(r))
}
