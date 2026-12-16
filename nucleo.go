// ARA 866 Foley Studio — cue sheet de foley caseiro, local e privado.
//
// Você descreve as cenas e os ruídos (passos, portas, mundos); o estúdio
// devolve a folha de cues numerada, o objeto substituto de cada som, a
// técnica de gravação, a lista de materiais para separar e os avisos de
// timing. Só biblioteca padrão do Go, nada sai da máquina.
package main

import (
	"fmt"
	"sort"
	"strings"
)

const (
	NomeAgente = "Foley Studio"
	Porta      = 8660
	Versao     = "1.0.0"
)

// --- entrada ---

type CueEntrada struct {
	TempoS      float64 `json:"tempo_s"`
	Acao        string  `json:"acao"`
	Detalhe     string  `json:"detalhe,omitempty"`
	Intensidade int     `json:"intensidade,omitempty"` // 1..5, padrão 3
}

type Cena struct {
	Nome     string       `json:"nome"`
	InicioS  float64      `json:"inicio_s"`
	DuracaoS float64      `json:"duracao_s"`
	Cues     []CueEntrada `json:"cues"`
}

type Projeto struct {
	Titulo string `json:"titulo"`
	Cenas  []Cena `json:"cenas"`
}

// --- catálogo de truques de foley ---

type Tecnica struct {
	Chaves   []string
	Objeto   string // objeto substituto
	Material string // o que separar na bancada
	Como     string // gesto de gravação
	MicCm    int    // distância base do microfone
	DuracaoS float64
}

var catalogo = []Tecnica{
	{[]string{"passos", "caminhada", "corrida", "andar"}, "sapatos velhos sobre a caixa da superfície", "caixa de areia/cascalho/tábuas", "ande no lugar marcando o ritmo da cena, peso no calcanhar", 40, 4},
	{[]string{"porta"}, "portinha de armário com dobradiça seca", "porta miniatura + óleo (só depois de gravar o rangido)", "abra devagar em 3 velocidades; o rangido mora no começo", 30, 3},
	{[]string{"chave", "cadeado", "fechadura"}, "molho de chaves de verdade", "chaves + cadeado", "balance perto do mic e trave o cadeado no fim do gesto", 20, 2},
	{[]string{"chuva"}, "arroz cru caindo em bandeja de metal", "arroz + bandeja + papelão", "despeje em fio contínuo variando a altura da mão", 50, 6},
	{[]string{"vento"}, "lençol sacudido + sopro fora do eixo", "lençol", "sacuda em ondas lentas, nunca direto no microfone", 80, 6},
	{[]string{"vidro", "garrafa", "copo"}, "garrafas vazias se tocando", "garrafas e copos", "toques curtos com a unha; quebrar só com vidro dentro de caixa fechada", 35, 2},
	{[]string{"papel", "jornal", "carta", "livro"}, "folhas de jornal amassadas", "jornal + envelope", "amasse perto do mic e desdobre devagar para o farfalhar", 25, 3},
	{[]string{"tecido", "roupa", "capa", "vestido"}, "tecido grosso esfregado", "jeans ou lona", "esfregue as palmas com o tecido entre elas, ritmo da respiração", 30, 4},
	{[]string{"agua", "água", "rio", "mar", "torneira", "mergulho"}, "bacia com água e as mãos em concha", "bacia + jarra", "mexa em círculos e despeje da jarra para correnteza", 45, 6},
	{[]string{"fogo", "fogueira", "vela"}, "celofane amassado bem devagar", "celofane", "amasse e solte em pulsos irregulares, como brasas estalando", 25, 6},
	{[]string{"cavalo", "galope"}, "duas metades de coco em tábua", "coco + tábua de madeira", "ritmo de galope: tá-tá-tá, pausa; acelere aos poucos", 40, 5},
	{[]string{"soco", "impacto", "queda", "baque"}, "almofada grossa + livro pesado", "almofada + livro", "bata na almofada com a mão espalmada; o livro dá o peso grave", 50, 2},
	{[]string{"sino", "campainha"}, "sininho de mesa", "sino pequeno", "um toque só e deixe o decaimento inteiro gravando", 60, 4},
	{[]string{"teclado", "digitar", "maquina de escrever", "máquina"}, "teclado velho desconectado", "teclado mecânico", "digite frases de verdade; pausas naturais vendem a cena", 30, 5},
	{[]string{"carro", "motor", "moto"}, "liquidificador em velocidade baixa (longe!) + boca", "liquidificador", "grave de outro cômodo e some o ronco com a voz por cima", 150, 6},
	{[]string{"neve", "gelo"}, "amido de milho em saco de couro/tecido", "amido de milho + saco", "aperte o saco em passos curtos: o rangido é a neve", 30, 4},
	{[]string{"osso", "fratura", "galho"}, "aipo ou cenoura quebrando", "aipo fresco", "quebre devagar torcendo; um estalo por take", 20, 1.5},
	{[]string{"relógio", "relogio", "tique"}, "metrônomo ou relógio de parede", "metrônomo", "grave 10 segundos limpos e corte o loop no editor", 40, 5},
}

func semAcento(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")
	return r.Replace(strings.ToLower(s))
}

// TecnicaPara acha o truque cuja palavra-chave aparece na ação.
func TecnicaPara(acao string) (Tecnica, bool) {
	alvo := semAcento(acao)
	for _, t := range catalogo {
		for _, chave := range t.Chaves {
			if strings.Contains(alvo, semAcento(chave)) {
				return t, true
			}
		}
	}
	return Tecnica{
		Objeto:   "objeto do dia a dia a experimentar",
		Material: "caixa de tralhas do estúdio",
		Como:     "teste 3 objetos diferentes e grave o que soar mais perto da cena",
		MicCm:    40, DuracaoS: 3,
	}, false
}

// Catalogo devolve os truques conhecidos (para a página e a CLI).
func Catalogo() []Tecnica { return catalogo }

// --- saída ---

type CuePronto struct {
	Numero      string  `json:"numero"`
	TempoCenaS  float64 `json:"tempo_cena_s"`
	TempoAbsS   float64 `json:"tempo_abs_s"`
	Acao        string  `json:"acao"`
	Detalhe     string  `json:"detalhe,omitempty"`
	Intensidade int     `json:"intensidade"`
	RotuloForca string  `json:"rotulo_forca"`
	Objeto      string  `json:"objeto_substituto"`
	Material    string  `json:"material"`
	Como        string  `json:"como_gravar"`
	MicCm       int     `json:"mic_cm"`
	PreparacaoS int     `json:"preparacao_s"`
	Conhecido   bool    `json:"truque_conhecido"`
}

type CenaPronta struct {
	Nome    string      `json:"nome"`
	InicioS float64     `json:"inicio_s"`
	FimS    float64     `json:"fim_s"`
	Cues    []CuePronto `json:"cues"`
}

type ItemMaterial struct {
	Material string   `json:"material"`
	Objetos  []string `json:"objetos"`
	Usos     int      `json:"usos"`
}

type Resultado struct {
	Ok              bool           `json:"ok"`
	Agente          string         `json:"agente"`
	Titulo          string         `json:"titulo"`
	TotalCues       int            `json:"total_cues"`
	DuracaoTotalS   float64        `json:"duracao_total_s"`
	SessaoEstimadaS int            `json:"sessao_estimada_s"`
	Cenas           []CenaPronta   `json:"cenas"`
	Materiais       []ItemMaterial `json:"materiais"`
	Avisos          []string       `json:"avisos"`
	PassosGravacao  []string       `json:"passos_gravacao"`
}

var rotulosForca = map[int]string{
	1: "sussurro", 2: "suave", 3: "natural", 4: "presente", 5: "estrondo",
}

func Validar(p Projeto) error {
	if strings.TrimSpace(p.Titulo) == "" {
		return fmt.Errorf("informe o título do projeto")
	}
	if len(p.Cenas) == 0 {
		return fmt.Errorf("informe ao menos uma cena")
	}
	for _, c := range p.Cenas {
		if strings.TrimSpace(c.Nome) == "" {
			return fmt.Errorf("cena sem nome")
		}
		if c.DuracaoS <= 0 {
			return fmt.Errorf("cena %q: duracao_s deve ser positiva", c.Nome)
		}
		if c.InicioS < 0 {
			return fmt.Errorf("cena %q: inicio_s não pode ser negativo", c.Nome)
		}
		for _, cue := range c.Cues {
			if strings.TrimSpace(cue.Acao) == "" {
				return fmt.Errorf("cena %q: cue sem ação", c.Nome)
			}
			if cue.TempoS < 0 || cue.TempoS > c.DuracaoS {
				return fmt.Errorf("cena %q: cue %q em %.1fs fora da cena (0–%.1fs)",
					c.Nome, cue.Acao, cue.TempoS, c.DuracaoS)
			}
			if cue.Intensidade < 0 || cue.Intensidade > 5 {
				return fmt.Errorf("cena %q: intensidade de %q deve ficar entre 1 e 5", c.Nome, cue.Acao)
			}
		}
	}
	return nil
}

// Montar transforma o projeto na cue sheet completa e ordenada.
func Montar(p Projeto) (Resultado, error) {
	if err := Validar(p); err != nil {
		return Resultado{}, err
	}
	res := Resultado{Ok: true, Agente: "ara866", Titulo: p.Titulo, Avisos: []string{}}
	materiais := map[string]*ItemMaterial{}
	objetosVistos := map[string]bool{}
	sessao := 0.0

	for ci, cena := range p.Cenas {
		pronta := CenaPronta{Nome: cena.Nome, InicioS: cena.InicioS, FimS: cena.InicioS + cena.DuracaoS}
		if pronta.FimS > res.DuracaoTotalS {
			res.DuracaoTotalS = pronta.FimS
		}
		cues := append([]CueEntrada(nil), cena.Cues...)
		sort.SliceStable(cues, func(i, j int) bool { return cues[i].TempoS < cues[j].TempoS })
		for qi, cue := range cues {
			intensidade := cue.Intensidade
			if intensidade == 0 {
				intensidade = 3
			}
			tec, conhecido := TecnicaPara(cue.Acao)
			mic := tec.MicCm - (intensidade-3)*10
			if mic < 15 {
				mic = 15
			}
			prep := 20
			if !objetosVistos[tec.Objeto] {
				prep = 90 // primeira vez: separar, posicionar, testar nível
				objetosVistos[tec.Objeto] = true
			}
			pronta.Cues = append(pronta.Cues, CuePronto{
				Numero:      fmt.Sprintf("C%d.%d", ci+1, qi+1),
				TempoCenaS:  cue.TempoS,
				TempoAbsS:   cena.InicioS + cue.TempoS,
				Acao:        cue.Acao,
				Detalhe:     cue.Detalhe,
				Intensidade: intensidade,
				RotuloForca: rotulosForca[intensidade],
				Objeto:      tec.Objeto,
				Material:    tec.Material,
				Como:        tec.Como,
				MicCm:       mic,
				PreparacaoS: prep,
				Conhecido:   conhecido,
			})
			// 3 takes por cue + preparação
			sessao += float64(prep) + 3*tec.DuracaoS + 10
			item, existe := materiais[tec.Material]
			if !existe {
				item = &ItemMaterial{Material: tec.Material}
				materiais[tec.Material] = item
			}
			item.Usos++
			jaTem := false
			for _, o := range item.Objetos {
				if o == tec.Objeto {
					jaTem = true
				}
			}
			if !jaTem {
				item.Objetos = append(item.Objetos, tec.Objeto)
			}
			if !conhecido {
				res.Avisos = append(res.Avisos, fmt.Sprintf(
					"%s: sem truque conhecido para %q — vale experimentar objetos da caixa de tralhas",
					pronta.Cues[len(pronta.Cues)-1].Numero, cue.Acao))
			}
			if qi > 0 && cue.TempoS-cues[qi-1].TempoS < 0.4 {
				res.Avisos = append(res.Avisos, fmt.Sprintf(
					"cena %q: %q e %q estão a menos de 0,4s — grave separados e some no editor",
					cena.Nome, cues[qi-1].Acao, cue.Acao))
			}
		}
		res.TotalCues += len(pronta.Cues)
		res.Cenas = append(res.Cenas, pronta)
	}

	for _, item := range materiais {
		sort.Strings(item.Objetos)
		res.Materiais = append(res.Materiais, *item)
	}
	sort.Slice(res.Materiais, func(i, j int) bool {
		if res.Materiais[i].Usos != res.Materiais[j].Usos {
			return res.Materiais[i].Usos > res.Materiais[j].Usos
		}
		return res.Materiais[i].Material < res.Materiais[j].Material
	})
	res.SessaoEstimadaS = int(sessao + 0.5)
	res.PassosGravacao = []string{
		"Silencie o cômodo: feche janelas, desligue geladeira e ventilador por 10 minutos.",
		"Separe os materiais da lista sobre o palco, na ordem das cenas.",
		"Grave 5 segundos de silêncio da sala (room tone) para o editor respirar.",
		"Para cada cue: 3 takes seguindo o gesto indicado, mic na distância da folha.",
		"Bata uma palma no início de cada take para sincronizar com a imagem.",
		"Nomeie os arquivos pelo número do cue (C1.1, C1.2…) antes de guardar.",
	}
	return res, nil
}

func formatarTempo(s float64) string {
	min := int(s) / 60
	seg := s - float64(min*60)
	return fmt.Sprintf("%d:%04.1f", min, seg)
}

// TextoFolha é a cue sheet legível para imprimir e levar ao palco.
func TextoFolha(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CUE SHEET DE FOLEY — %s\n%d cues · filme de %s · sessão estimada de %d min\n",
		r.Titulo, r.TotalCues, formatarTempo(r.DuracaoTotalS), (r.SessaoEstimadaS+59)/60)
	for _, cena := range r.Cenas {
		fmt.Fprintf(&b, "\nCena: %s (%s–%s)\n", cena.Nome, formatarTempo(cena.InicioS), formatarTempo(cena.FimS))
		for _, cue := range cena.Cues {
			fmt.Fprintf(&b, "  %s [%s] %s (%s, mic a %d cm)\n      objeto: %s\n      gesto: %s\n",
				cue.Numero, formatarTempo(cue.TempoAbsS), cue.Acao, cue.RotuloForca,
				cue.MicCm, cue.Objeto, cue.Como)
			if cue.Detalhe != "" {
				fmt.Fprintf(&b, "      detalhe: %s\n", cue.Detalhe)
			}
		}
	}
	b.WriteString("\nSeparar na bancada:\n")
	for _, m := range r.Materiais {
		fmt.Fprintf(&b, "  - %s (%d uso(s))\n", m.Material, m.Usos)
	}
	if len(r.Avisos) > 0 {
		b.WriteString("\nAvisos:\n")
		for _, a := range r.Avisos {
			fmt.Fprintf(&b, "  ! %s\n", a)
		}
	}
	return b.String()
}
