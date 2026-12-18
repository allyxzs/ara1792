# ARA 1792 — Cuaderno de Cánticos y Cultura de la Hinchada

[English](README.md) · [Português](README.pt-BR.md) · Español

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Mantén la grada cantando, en orden.**

## Qué hace

Cataloga cánticos y rituales con energía, facilidad para seguirlos, extensión y tempo, ordena el repertorio del partido y suma los versos del cuaderno.

Input JSON: `{"items":[{"name":"...", `energy`, `singalong`, `lines`, `bpm`}]}` — see `exemplo/exemplo.json`.
Interface: terrace banner wall, dark premium dashboard, accent `#fbbf24`. Trilingual EN/PT/ES
(selector + saved preference, English by default).

## Resultado de la demo (datos fijos sin conexión, 2026-12-18)

| Elemento | Nota | Veredicto |
|---|---:|---|
| Opening roar | 91.38 | Terrace anthem |
| Last-minute push | 86.22 | Terrace anthem |
| Derby classic | 78.06 | Terrace anthem |
| Scarf sway | 75.12 | Terrace anthem |

Average **82.69** · best **Opening roar** · totals `{"energy": 35.0, "singalong": 34.0, "lines": 25.0, "bpm": 479.0}`

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make check
./bin/ara1792 demo
./bin/ara1792 notebook exemplo/exemplo.json
./bin/ara1792 grafico assets/grafico.svg
./bin/ara1792 serve   # http://127.0.0.1:17920
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1792","porta":17920}`
- `GET /api/demo`
- `POST /api/notebook` with the JSON above

## Pruebas

`make check` — unit/integration tests (including EN/PT/ES dictionary parity and the
three READMEs), deterministic `grafico.svg` diff, demo and the example command.

## Privacidad

Local-first: binds only `127.0.0.1:17920`, standard library only, zero
dependencies, no CDN, no telemetry, no external network.

## Límites honestos

A personal notebook: chant texts are yours to write and check. Respect club, league and local rules on banners and language in the stadium.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
