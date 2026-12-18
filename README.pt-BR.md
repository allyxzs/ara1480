[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

# ARA 1480 — Neutrino Observatory Notebook

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Um caderno de campo para partículas fantasma cruzando o gelo.

**caderno de observatórios e detecção de neutrinos** · Go · local-first · `127.0.0.1:14800` · EN/PT/ES

## O que faz

- Probabilidade de oscilação de dois sabores P(νa→νb) com a fase clássica 1,27·Δm²·L/E
- Probabilidade de sobrevivência e estimativa de taxa de eventos (modelo)
- Caderno de observatórios: locais, meio, profundidade e foco de sabor na demo
- Visual de cordas no gelo, desenhado na própria página

## Demo (saída real)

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

![Print da interface escura premium](assets/print.png)

## Gráfico gerado pelo agente

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1480 serve          # http://127.0.0.1:14800
./bin/ara1480 demo
./bin/ara1480 analyze exemplo/entries.json
./bin/ara1480 grafico assets/grafico.svg
./bin/ara1480 --version
make check
```

Comando principal no exemplo incluído: `./bin/ara1480 analyze exemplo/entries.json`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1480","porta":14800}`
- `GET /api/demo` — deterministic offline demo
- `POST /api/analyze` — JSON body with the panel fields; returns the computed results

The web UI is complete in English, Portuguese and Spanish (selector + saved
preference, English by default).

## Testes

```bash
make check
```

Tests cover the core math, the HTTP API and the three languages (same i18n
keys in EN/PT/ES, linked READMEs), plus a byte-for-byte `grafico.svg` diff.

## Privacidade

Local and private: the server binds only to `127.0.0.1:14800`, standard
library only, zero dependencies, no CDN, no telemetry, nothing leaves your
machine.

## Limites honestos

Modelos educativos de brinquedo, com fórmulas de livro-texto e dados fictícios fixos na demo. Não substitui instrumentos profissionais, dados oficiais (COBE/WMAP/Planck, LIGO/Virgo/KAGRA, IceCube, Pierre Auger) nem aconselhamento de especialistas.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
