<p align="center"><img src="assets/demo.gif" alt="ARA 1096 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1096 logo" width="120"></p>

# ARA 1096 — Guia de Agricultura Urbana

**Seu sol, seu espaço, sua água — doze culturas urbanas classificadas para o seu cantinho exato.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1096/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1096 orienta decisões práticas de agricultura urbana. Você descreve seu perfil de cultivo — horas de sol por dia, espaço em m², vasos ou canteiro, água disponível em L/dia e sua experiência — e o motor de recomendação pontua um catálogo de doze culturas (alface, tomate-cereja, manjericão, hortelã, cenoura, pimentão, morango, couve, rabanete, pepino, feijão-vagem, abobrinha).

Cada cultura recebe nota de 0 a 100 (sol 25, espaço 20, água 20, recipiente 15, nível 10, velocidade do ciclo 10), um veredito (excelente / boa / possível / difícil aqui), quantas plantas seu espaço e sua água realmente sustentam, quantidade sugerida, avisos práticos ("precisa de mais sol", "mantenha em vaso próprio"…) e uma dica. O plano inicial top-3 nunca promete mais água do que seu orçamento diário.

- Controles interativos de perfil: sliders de sol/espaço/água, pílulas vaso×canteiro e experiência, ranking ao vivo
- Anel da melhor escolha, cartões de cultura com barras de nota, dias de ciclo e necessidade de rega
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; nomes e dicas nos três idiomas
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1096](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1096 demo
./bin/ara1096 demo --lang pt
./bin/ara1096 recommend exemplo/perfil.json
./bin/ara1096 grafico assets/grafico.svg
./bin/ara1096 serve   # http://127.0.0.1:10960
make check
```

## Demo determinística

Dados fictícios fixos (data de referência 2026-12-17): varanda ensolarada, 6 h de sol, 2,4 m² de vasos, 6 L/dia, iniciante.

```text
ARA 1096 — Guia de Agricultura Urbana (demo, 2026-12-17)
profile: 6.0 h sun · 2.40 m2 · pot · 6.0 L/day · beginner
- Rabanete           score 100  excellent cycle  30 d  plants 12  water 0.15 L/day each
- Alface             score  98  excellent cycle  45 d  plants 12  water 0.25 L/day each
- Hortelã            score  95  excellent cycle  70 d  plants 12  water 0.40 L/day each
- Couve              score  94  excellent cycle  75 d  plants 10  water 0.60 L/day each
- Manjericão         score  91  excellent cycle  60 d  plants 12  water 0.35 L/day each
best radish (100) · 8 excellent of 12 crops · top-3 plan water 6.00 L/day
```

## Exemplo de entrada

Veja [`exemplo/perfil.json`](exemplo/perfil.json) — dados fictícios fixos, totalmente offline:

```json
{"sun_hours": 6, "space_m2": 2.4, "container": "pot", "water_l_per_day": 6, "experience": "beginner"}
```

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1096","porta":10960}` |
| GET | `/api/demo` | ranking determinístico da demo |
| POST | `/api/recommend` | classifica culturas para um perfil JSON (alias `/api/recomendar`) |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

Os testes cobrem o catálogo nos três idiomas, a ordem do ranking, efeitos de sol/água/recipiente, validação do perfil, os dicionários trilíngues da página e os três READMEs.

## Privacidade

Roda só em `127.0.0.1:10960`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um guia prático de planejamento com valores ilustrativos de catálogo. **Não** substitui agrônomo, assistência técnica agrícola local nem orientação oficial — solo, pragas, microclima, estações e regras locais (uso de água, carga da varanda, normas da horta comunitária) têm sempre a última palavra. Os dados da demo são fictícios e fixos.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
