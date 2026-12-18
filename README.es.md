<p align="center"><img src="assets/demo.gif" alt="ARA 2028 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2028 logo" width="120"></p>

# ARA 2028 — Laboratorio de Semáforos Inteligentes

**Tiempos de verde adaptativos y onda verde, ajustados cruce a cruce — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2028/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2028 recibe cruces semaforizados descritos por ti (flujos por acceso, ciclo, verde actual, distancia y velocidad de crucero) y calcula el reparto de verde proporcional al flujo, una estimación de demora uniforme antes y después, y el desfase de la onda verde de cada cruce.

- Cálculo real del dominio a partir de tu escenario JSON — sin matemáticas de fachada
- Panel oscuro premium único (vidrio, neón puntual, números grandes) hecho para este agente
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinística sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 2028](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Go, standard library only — zero dependencies.

```bash
./bin/ara2028 demo
./bin/ara2028 tune exemplo/intersections.json
./bin/ara2028 grafico assets/grafico.svg
./bin/ara2028 serve   # http://127.0.0.1:20280
make check
```

## Demo determinística

```text
ARA 2028 — Smart Traffic Signal Lab (demo, 2026-12-18)
- Av. Central x Rua 1          score  69.69  watch    green NS 30s -> 53s of 90s cycle; delay 23.3s -> 21.7s/veh; green-wave offset 0.0s at 40 km/h
- Av. Central x Rua 4          score  70.24  good     green NS 45s -> 53s of 90s cycle; delay 21.7s -> 21.3s/veh; green-wave offset 37.8s at 40 km/h
- Av. Central x Rua 7          score  72.39  good     green NS 25s -> 46s of 80s cycle; delay 20.8s -> 19.7s/veh; green-wave offset 6.0s at 36 km/h
- Av. Central x Rua 10         score  72.89  good     green NS 60s -> 70s of 100s cycle; delay 21.3s -> 19.4s/veh; green-wave offset 17.0s at 40 km/h
metrics: avg_cycle_s=90.00 · avg_delay_after_s=20.50 · avg_delay_before_s=21.79 · delay_saved_pct=5.92 · intersections=4.00
note: Green split is flow-proportional after 8s lost time; delay is a uniform-delay estimate, not a field measurement.
```

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2028","porta":20280}` |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/tune` | ejecuta tu escenario JSON |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: laboratorio local de planificación con un modelo simplificado de demora uniforme y flujos que aportas. No controla semáforos reales y no sustituye estudios de ingeniería de tráfico ni a la autoridad vial; nunca cambies tiempos en campo solo con esto.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
