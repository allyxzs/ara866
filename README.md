# ARA 866 · Foley Studio

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" align="left" alt="logo do ARA 866">

**Passos, portas e mundos inteiros com tralha de casa.** Você descreve as
cenas e os ruídos do seu curta, jogo ou podcast; o palco devolve a **cue
sheet numerada**, o **objeto substituto** de cada som (chuva é arroz em
bandeja, neve é amido de milho, galope é coco na tábua), o gesto de
gravação, a distância do microfone e a lista do que separar na bancada.
Tudo local, sem nuvem.

<br clear="left">

![palco de foley com portinhas e caixas de areia e cascalho](assets/print.png)

## O que faz

- **Cue sheet por cena**: cues ordenados por tempo, numerados (`C1.1`,
  `C2.3`…), com tempo absoluto no filme e intensidade de 1 (sussurro) a 5
  (estrondo) — a intensidade também aproxima ou afasta o microfone sugerido.
- **Catálogo de 18 truques** de foley caseiro: passos, porta, chave, chuva,
  vento, vidro, papel, tecido, água, fogo, cavalo, impacto, sino, teclado,
  carro, neve, osso/galho e relógio. Cada um com objeto substituto, material,
  gesto e distância de mic. Ruído sem truque conhecido entra na folha com
  aviso para experimentar a caixa de tralhas.
- **Avisos de timing**: cues a menos de 0,4 s um do outro são sinalizados
  para gravar separados e somar no editor.
- **Lista de materiais** agregada por uso e **estimativa de sessão**
  (preparação de cada objeto novo + 3 takes por cue).
- **Gravação caseira guiada**: os 6 passos do ritual — silenciar o cômodo,
  room tone, palma de sincronia, nomear pelo número do cue…
- **Palco web** em `127.0.0.1:8660`: assoalho de tábuas, portinhas em
  miniatura, caixas de areia/cascalho/tábuas e a folha pregada na parede,
  editável em JSON e remontada na hora.

## Demo conferida

Saída real de `./bin/ara866 demo` (trecho; determinística, referência
2026-12-16):

```text
ARA 866 Foley Studio — demo determinística (referência 2026-12-16)
Palco de foley caseiro: 10 cues em 3 cenas, sessão estimada de 15 min.

CUE SHEET DE FOLEY — A chave da adega (curta)
10 cues · filme de 0:55.0 · sessão estimada de 15 min

Cena: Quintal de cascalho (0:00.0–0:18.0)
  C1.1 [0:01.0] passos no cascalho (natural, mic a 40 cm)
      objeto: sapatos velhos sobre a caixa da superfície
      gesto: ande no lugar marcando o ritmo da cena, peso no calcanhar
      detalhe: chegando devagar
  C1.2 [0:06.5] chave no cadeado (presente, mic a 15 cm)
      objeto: molho de chaves de verdade
      gesto: balance perto do mic e trave o cadeado no fim do gesto
  C1.3 [0:09.0] porta rangendo (presente, mic a 20 cm)
      objeto: portinha de armário com dobradiça seca
      gesto: abra devagar em 3 velocidades; o rangido mora no começo
      detalhe: a adega abre
```

![linha do tempo das cues da demo](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ — só biblioteca padrão, zero dependências.

```sh
./bin/ara866 demo                              # cue sheet do curta de demonstração
./bin/ara866 demo --json                       # a mesma folha em JSON
./bin/ara866 cuesheet exemplo/cena-demo.json   # monta a folha do seu projeto
./bin/ara866 cuesheet meu-projeto.json --json
./bin/ara866 catalogo                          # os 18 truques conhecidos
./bin/ara866 grafico assets/grafico.svg        # regenera a linha do tempo
./bin/ara866 serve                             # palco em http://127.0.0.1:8660
./bin/ara866 --version
```

Ou pelos atalhos do `Makefile`: `make demo`, `make serve`, `make test`,
`make check` (vet + testes + gráfico byte a byte + folha do exemplo).

O projeto é um JSON simples — cenas com início/duração e cues com tempo,
ação e intensidade (veja `exemplo/cena-demo.json`):

```json
{"titulo": "Meu curta", "cenas": [
  {"nome": "Rua", "inicio_s": 0, "duracao_s": 12, "cues": [
    {"tempo_s": 1.5, "acao": "passos no cascalho", "intensidade": 3},
    {"tempo_s": 7.0, "acao": "porta rangendo", "detalhe": "devagar", "intensidade": 4}
  ]}
]}
```

## API local

| Rota | O que devolve |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara866","porta":8660,"versao":"1.0.0"}` |
| `GET /api/demo` | cue sheet completa do curta de demonstração |
| `GET /api/catalogo` | os truques com objeto, material, gesto e mic |
| `POST /api/cuesheet` | projeto JSON → cue sheet, materiais, avisos e passos |

## Testes

```sh
go test ./... -count=1   # ou: make test (com go vet)
```

9 testes cobrem: a demo (10 cues, 3 cenas, numeração e tempos absolutos),
os truques e objetos substitutos, ordenação e aviso de proximidade,
intensidade ajustando mic e rótulo, materiais agregados e sessão,
validação de projeto ruim, determinismo de demo/gráfico e o servidor
(health, demo, POST válido/inválido, página do palco e catálogo).

## Privacidade

Local e privado por construção: o servidor escuta **só** em `127.0.0.1:8660`,
não há rede externa, CDN, telemetria nem dependências. Suas cenas e sua
cue sheet nunca saem da máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
