<p align="center"><img src="assets/demo.gif" alt="ARA 2028 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2028 logo" width="120"></p>

# ARA 2028 — Laboratório de Semáforos Inteligentes

**Tempos de verde adaptativos e onda verde, ajustados cruzamento a cruzamento — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2028/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 2028 recebe cruzamentos semaforizados descritos por você (fluxos por aproximação, ciclo, verde atual, distância e velocidade de cruzeiro) e calcula a divisão de verde proporcional ao fluxo, uma estimativa de atraso uniforme antes e depois, e o deslocamento da onda verde de cada cruzamento.

- Cálculo real do domínio a partir do seu cenário JSON — sem matemática de fachada
- Dashboard escuro premium único (vidro, neon pontual, números grandes) feito para este agent
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 2028](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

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

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2028","porta":20280}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/tune` | rode seu cenário JSON |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: laboratório local de planejamento com modelo simplificado de atraso uniforme e fluxos fornecidos por você. Não controla semáforos reais e não substitui estudos de engenharia de tráfego nem o órgão viário; nunca altere tempos em campo só com isto.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
