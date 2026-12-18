# ARA 1792 — Fan Chant and Culture Notebook

English · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

**Keep the terrace singing, in order.**

## What it does

Catalogues chants and rituals with energy, singalong ease, length and tempo, ranks the setlist for the match and totals the lines your notebook holds.

Input JSON: `{"items":[{"name":"...", `energy`, `singalong`, `lines`, `bpm`}]}` — see `exemplo/exemplo.json`.
Interface: terrace banner wall, dark premium dashboard, accent `#fbbf24`. Trilingual EN/PT/ES
(selector + saved preference, English by default).

## Demo result (fixed offline data, 2026-12-18)

| Item | Score | Verdict |
|---|---:|---|
| Opening roar | 91.38 | Terrace anthem |
| Last-minute push | 86.22 | Terrace anthem |
| Derby classic | 78.06 | Terrace anthem |
| Scarf sway | 75.12 | Terrace anthem |

Average **82.69** · best **Opening roar** · totals `{"energy": 35.0, "singalong": 34.0, "lines": 25.0, "bpm": 479.0}`

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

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

## Tests

`make check` — unit/integration tests (including EN/PT/ES dictionary parity and the
three READMEs), deterministic `grafico.svg` diff, demo and the example command.

## Privacy

Local-first: binds only `127.0.0.1:17920`, standard library only, zero
dependencies, no CDN, no telemetry, no external network.

## Honest limits

A personal notebook: chant texts are yours to write and check. Respect club, league and local rules on banners and language in the stadium.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
