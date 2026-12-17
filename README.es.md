<p align="center"><img src="assets/demo.gif" alt="ARA 1096 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1096 logo" width="120"></p>

# ARA 1096 — Guía de Agricultura Urbana

**Tu sol, tu espacio, tu agua: doce cultivos urbanos clasificados para tu rincón exacto.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1096/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1096 orienta decisiones prácticas de agricultura urbana. Describes tu perfil de cultivo — horas de sol al día, espacio en m², macetas o bancal, agua disponible en L/día y tu experiencia — y el motor de recomendación puntúa un catálogo de doce cultivos (lechuga, tomate cherry, albahaca, menta, zanahoria, pimiento, fresa, col rizada, rábano, pepino, judía verde, calabacín).

Cada cultivo recibe una puntuación de 0 a 100 (sol 25, espacio 20, agua 20, recipiente 15, nivel 10, velocidad del ciclo 10), un veredicto (excelente / buena / posible / difícil aquí), cuántas plantas sostienen de verdad tu espacio y tu agua, una cantidad sugerida, avisos prácticos («necesita más sol», «déjala en su propia maceta»…) y un consejo. El plan inicial top-3 nunca promete más agua que tu presupuesto diario.

- Controles interactivos de perfil: deslizadores de sol/espacio/agua, píldoras maceta×bancal y experiencia, clasificación en vivo
- Anillo de la mejor opción, tarjetas de cultivo con barras de puntuación, días de ciclo y necesidad de riego
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada; nombres y consejos en los tres idiomas
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1096](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1096 demo
./bin/ara1096 demo --lang es
./bin/ara1096 recommend exemplo/perfil.json
./bin/ara1096 grafico assets/grafico.svg
./bin/ara1096 serve   # http://127.0.0.1:10960
make check
```

## Demo determinista

Datos ficticios fijos (fecha de referencia 2026-12-17): balcón soleado, 6 h de sol, 2,4 m² de macetas, 6 L/día, principiante.

```text
ARA 1096 — Guía de Agricultura Urbana (demo, 2026-12-17)
profile: 6.0 h sun · 2.40 m2 · pot · 6.0 L/day · beginner
- Rábano             score 100  excellent cycle  30 d  plants 12  water 0.15 L/day each
- Lechuga            score  98  excellent cycle  45 d  plants 12  water 0.25 L/day each
- Menta              score  95  excellent cycle  70 d  plants 12  water 0.40 L/day each
- Col rizada         score  94  excellent cycle  75 d  plants 10  water 0.60 L/day each
- Albahaca           score  91  excellent cycle  60 d  plants 12  water 0.35 L/day each
best radish (100) · 8 excellent of 12 crops · top-3 plan water 6.00 L/day
```

## Ejemplo de entrada

Mira [`exemplo/perfil.json`](exemplo/perfil.json): datos ficticios fijos, totalmente sin conexión:

```json
{"sun_hours": 6, "space_m2": 2.4, "container": "pot", "water_l_per_day": 6, "experience": "beginner"}
```

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1096","porta":10960}` |
| GET | `/api/demo` | clasificación determinista de la demo |
| POST | `/api/recommend` | clasifica cultivos para un perfil JSON (alias `/api/recomendar`) |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

Las pruebas cubren el catálogo en los tres idiomas, el orden de la clasificación, los efectos de sol/agua/recipiente, la validación del perfil, los diccionarios trilingües de la página y los tres README.

## Privacidad

Funciona solo en `127.0.0.1:10960`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es una guía práctica de planificación con valores ilustrativos de catálogo. **No** sustituye a un agrónomo, a la asistencia técnica agrícola local ni a la orientación oficial: el suelo, las plagas, el microclima, las estaciones y las normas locales (uso del agua, carga del balcón, reglas del huerto comunitario) tienen siempre la última palabra. Los datos de la demo son ficticios y fijos.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
