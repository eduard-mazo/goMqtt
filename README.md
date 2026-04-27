# goMqtt — CLI MQTT Publisher + Process Simulator

Publish a single message **or** run a realistic process simulation over MQTT.

## Build

```bash
make build          # current OS/arch
make linux          # Linux amd64
make windows        # Windows amd64 (.exe)
```

---

## Single publish

```bash
./pub -topic sensors/temp -msg '{"temp": 23.5}'
./pub -broker tcp://host:1883 -topic home/lights -msg '{"on":true}' -qos 1
```

---

## Valve calibration simulation

Publishes **one topic** per step. Payload is a JSON object whose keys are the signal names you define.

**Canonical signal order** (positional mapping):

| # | canonical name | unit | description |
|---|---------------|------|-------------|
| 0 | cycle | — | cycle counter |
| 1 | step | — | step within cycle |
| 2 | position_pct | % | valve position (triangle wave 0→100→0) |
| 3 | pressure_in_bar | bar | inlet pressure (~6 bar + noise) |
| 4 | pressure_out_bar | bar | outlet pressure (drops as valve opens) |
| 5 | flow_m3h | m³/h | flow via equal-% Cv curve |

`-signals` renames those slots. Order matters, names are yours.

### CLI

```bash
./pub -sim valve \
      -topic    a/b/c \
      -signals  "cycle,step,pos,p_in,p_out,flow" \
      -cycles   3 \
      -steps    20 \
      -interval 500ms \
      -noise    0.02
```

**Payload on `a/b/c`:**
```json
{"ts":"2026-04-26T10:00:01.123Z","cycle":1,"step":10,"pos":100.00,"p_in":6.01,"p_out":1.52,"flow":119.87}
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-sim` | — | `valve` to enable simulation |
| `-topic` | `test/topic` | Destination topic |
| `-signals` | `cycle,step,position_pct,pressure_in_bar,pressure_out_bar,flow_m3h` | JSON key names (positional) |
| `-interval` | `500ms` | Delay between steps |
| `-cycles` | `3` | Full strokes |
| `-steps` | `20` | Points per cycle |
| `-noise` | `0.02` | Noise fraction (0.0 clean → 0.1 = 10%) |
| `-broker` | `tcp://localhost:1883` | Broker URI |
| `-qos` | `0` | QoS 0/1/2 |
| `-user` / `-pass` | — | Auth (optional) |

### Makefile shortcuts

```bash
# Default (3 cycles, 500ms, topic=test/topic, signals=cycle,step,pos,p_in,p_out,flow)
make sim

# Custom topic and signal names
make sim TOPIC=plant/FCV-101 SIGNALS="cycle,step,pos,p_in,p_out,flow"

# Remote broker, fast, high noise
make sim BROKER=tcp://192.168.1.10:1883 TOPIC=refinery/valve01 CYCLES=5 INTERVAL=100ms NOISE=0.05

# Burst — no delay between messages
make sim-fast TOPIC=plant/FCV-101
```

### Example console output

```
[SIM] valve  topic=plant/valve01  cycles=3  steps=20  interval=500ms  noise=2.0%
[SIM] signals=[cycle,step,pos,p_in,p_out,flow]

------------------------------------------------------------------------
cycle      | step       | pos        | p_in       | p_out      | flow
------------------------------------------------------------------------
1          | 1          | 0.00       | 6.01       | 5.99       | 0.00
1          | 2          | 10.53      | 6.00       | 5.19       | 18.43
...
1          | 10         | 100.00     | 6.00       | 1.51       | 119.87
--- cycle 1 done ---
...
[SIM] 60 msgs  30.1s  2.0 msg/s

signal                    min       avg       max
----------------------------------------------------
pos                      0.00     50.12    100.00
p_in                     5.88      6.00      6.12
p_out                    1.49      3.72      6.01
flow                     0.00     67.43    121.34
```
