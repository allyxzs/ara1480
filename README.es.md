[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

# ARA 1480 — Neutrino Observatory Notebook

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Un cuaderno de campo para partículas fantasma que cruzan el hielo.

**cuaderno de observatorios y detección de neutrinos** · Go · local-first · `127.0.0.1:14800` · EN/PT/ES

## Qué hace

- Probabilidad de oscilación de dos sabores P(νa→νb) con la fase clásica 1,27·Δm²·L/E
- Probabilidad de supervivencia y estimación de tasa de eventos (modelo)
- Cuaderno de observatorios: sitios, medio, profundidad y foco de sabor en la demo
- Visual de cuerdas en el hielo, dibujado en la propia página

## Demo (salida real)

```bash
./bin/ara1480 demo
```

```json
{
  "headline": {
    "baseline_km": 295,
    "energy_gev": 0.6,
    "oscillation_probability": 0.085473,
    "survival_probability": 0.914527
  }
}
```

![Captura de la interfaz oscura premium](assets/print.png)

## Gráfico generado por el agente

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1480 serve          # http://127.0.0.1:14800
./bin/ara1480 demo
./bin/ara1480 analyze exemplo/entries.json
./bin/ara1480 grafico assets/grafico.svg
./bin/ara1480 --version
make check
```

Comando principal con el ejemplo incluido: `./bin/ara1480 analyze exemplo/entries.json`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1480","porta":14800}`
- `GET /api/demo` — deterministic offline demo
- `POST /api/analyze` — JSON body with the panel fields; returns the computed results

The web UI is complete in English, Portuguese and Spanish (selector + saved
preference, English by default).

## Pruebas

```bash
make check
```

Tests cover the core math, the HTTP API and the three languages (same i18n
keys in EN/PT/ES, linked READMEs), plus a byte-for-byte `grafico.svg` diff.

## Privacidad

Local and private: the server binds only to `127.0.0.1:14800`, standard
library only, zero dependencies, no CDN, no telemetry, nothing leaves your
machine.

## Límites honestos

Modelos educativos de juguete, con fórmulas de libro de texto y datos ficticios fijos en la demo. No sustituye instrumentos profesionales, datos oficiales (COBE/WMAP/Planck, LIGO/Virgo/KAGRA, IceCube, Pierre Auger) ni asesoramiento experto.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
