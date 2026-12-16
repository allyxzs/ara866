package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func ajuda() {
	fmt.Printf(`ARA 866 %s %s — palco local de foley caseiro

Uso:
  ara866 demo [--json]              cue sheet do curta de demonstração
  ara866 cuesheet projeto.json      monta a folha a partir do seu projeto
  ara866 catalogo                   truques de foley conhecidos
  ara866 grafico [caminho.svg]      linha do tempo das cues da demo
  ara866 serve                      palco em http://127.0.0.1:%d
  ara866 --version
`, NomeAgente, Versao, Porta)
}

func imprimirJSON(dados any) error {
	corpo, err := json.MarshalIndent(dados, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(corpo))
	return nil
}

func main() {
	args := os.Args[1:]
	comando := "demo"
	if len(args) > 0 {
		comando = args[0]
	}
	var err error
	switch comando {
	case "demo":
		res, e := Montar(ProjetoDemo())
		if e != nil {
			err = e
		} else if len(args) > 1 && args[1] == "--json" {
			err = imprimirJSON(res)
		} else {
			fmt.Print(DemoTexto())
		}
	case "cuesheet":
		if len(args) < 2 {
			err = fmt.Errorf("informe o arquivo do projeto: ara866 cuesheet projeto.json")
			break
		}
		var dados []byte
		dados, err = os.ReadFile(args[1])
		if err != nil {
			break
		}
		var projeto Projeto
		if err = json.Unmarshal(dados, &projeto); err != nil {
			err = fmt.Errorf("JSON inválido em %s: %w", args[1], err)
			break
		}
		var res Resultado
		res, err = Montar(projeto)
		if err != nil {
			break
		}
		if len(args) > 2 && args[2] == "--json" {
			err = imprimirJSON(res)
		} else {
			fmt.Print(TextoFolha(res))
		}
	case "catalogo":
		for _, t := range Catalogo() {
			fmt.Printf("- %v → %s (mic a %d cm)\n", t.Chaves, t.Objeto, t.MicCm)
		}
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		err = os.WriteFile(caminho, []byte(GraficoSVG()), 0o644)
		if err == nil {
			fmt.Printf("gráfico gravado em %s\n", caminho)
		}
	case "serve":
		err = Servir()
	case "--version", "-V", "versao":
		fmt.Printf("ara866 %s\n", Versao)
	case "--help", "-h", "ajuda":
		ajuda()
	default:
		err = fmt.Errorf("comando desconhecido: %q (tente --help)", comando)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
