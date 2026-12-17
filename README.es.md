# ARA 1236 · Consultor de Mantenimiento

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![ARA 1236 Consultor de Mantenimiento demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1236 logo" width="96" align="left">

**Diagnostica cuellos de botella de mantenimiento activo a activo — Pareto de fallos, espera de repuestos y fallos repetidos, calculado localmente.**

ARA 1236 · Consultor de Mantenimiento. Calcula una puntuación priorizada por elemento a partir del JSON que proporcionas, un resumen y el siguiente paso recomendado: Ataca primero el activo con mayor cuello de botella; vuelve a diagnosticar tras 30 días de nuevos datos de fallos.
Everything runs on your machine: no account, no telemetry, no external
network, zero dependencies (Go standard library only).

<br clear="left">

![Failure diagnosis rings](assets/print.png)

## Qué hace

- Ranked score (0–100) and band per item, most important first.
- Summary indicators plus the top item and the recommended next step.
- **Página trilingüe** — complete interface in English (default), Portuguese
  and Spanish, visible EN/PT/ES selector, preference saved in
  `localStorage`; hero: failure diagnosis rings. Edit the JSON in the
  page and re-run the analysis locally.
- Deterministic offline demo with fixed fictional data (2026-12-17).

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1236 demo
ARA 1236 Maintenance Consultant — demo (fictional assets) (2026-12-17)
Assets: 5 · total downtime 114.9h · critical 2 · Pareto top-2 66.06% of downtime
Top bottleneck: M1 — chronic-repeat-failures: root-cause analysis; spare-part-wait: stock critical spares
  M1  score 82.52  [critical]  CNC mill — failures 9/30d · MTTR 5.5h · downtime 49.5h (43.08% of total) · spare wait 18h · repeat 44% · age 11y — chronic-repeat-failures: root-cause analysis; spare-part-wait: stock critical spares
  M3  score 75.9  [critical]  Packaging line — failures 12/30d · MTTR 2.2h · downtime 26.4h (22.98% of total) · spare wait 9h · repeat 58% · age 9y — chronic-repeat-failures: root-cause analysis
  M5  score 48.72  [watch]  Boiler — failures 3/30d · MTTR 8h · downtime 24h (20.89% of total) · spare wait 11h · repeat 33% · age 15y — spare-part-wait: stock critical spares; slow-repair: procedures/training; aging-asset: plan overhaul/replacement
  M2  score 33.48  [healthy]  Air compressor — failures 4/30d · MTTR 3h · downtime 12h (10.44% of total) · spare wait 2h · repeat 25% · age 7y — no dominant bottleneck
  M4  score 13.18  [healthy]  Forklift fleet — failures 2/30d · MTTR 1.5h · downtime 3h (2.61% of total) · spare wait 0.5h · repeat 0% · age 4y — no dominant bottleneck
```

Analiza tu propio JSON (ver `exemplo/ativos.json`):

```console
$ ./bin/ara1236 diagnose exemplo/ativos.json
$ ./bin/ara1236 diagnose exemplo/ativos.json --json
```

## Cómo ejecutarlo

```console
$ ./bin/ara1236 serve
# open http://127.0.0.1:12360
$ make check
```

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1236","porta":12360}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/diagnose` → analyse a JSON body in the example format

## Pruebas

`make check` runs the test suite (including trilingual checks: EN/PT/ES
dictionaries with identical keys, selector + `localStorage`, the 3
READMEs linking to each other), verifies `assets/grafico.svg` byte for
byte against the `grafico` command, and runs the demo and the example.

## Privacidad

Local/private by design: binds only `127.0.0.1:12360`, no external
network, no CDN, no telemetry, no account. Your data never leaves the
machine.

## Límites honestos

Diagnóstico a partir de los indicadores que proporcionas; no inspecciona equipos y no sustituye a un ingeniero de mantenimiento cualificado ni los procedimientos de seguridad.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
