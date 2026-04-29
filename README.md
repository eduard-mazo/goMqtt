# goMqtt — Sparkplug B EoN Node + Valve Simulator

Publishes **Sparkplug B v2.2** compliant MQTT messages from a simulated industrial valve.
Pure Go — no CGo, no protoc dependency at build time.

---

## Architecture

```
spBv1.0/{group}/{msgType}/{node}
        │
        ├── NDEATH  (Will — set at connect, QoS 1, binary protobuf)
        ├── NBIRTH  (published after connect, seq=0, bdSeq metric included)
        ├── NDATA   (per-step valve metrics, seq++)
        └── NCMD    (subscribed — host sends Node Control/Rebirth)
```

### Sparkplug B package (`sparkplug/`)

| File | Purpose |
|------|---------|
| `datatype.go` | Datatype enum constants (Unknown=0 … Template=19) |
| `topic.go` | Topic namespace builder (`spBv1.0/{g}/{t}/{n}[/{d}]`) |
| `proto.go` | Hand-rolled protobuf encoder: `Payload`, `Metric`, `Marshal()` |
| `node.go` | EoN Node state machine: bdSeq, seq, NBIRTH/NDEATH/NDATA/NCMD |
| `sparkplug_b.proto` | Reference proto2 schema (Appendix 1) — not compiled at build time |

### Sequence diagram

```
Client                             Broker / Host
  │──── CONNECT (Will: NDEATH) ───────────────────▶│
  │──── SUBSCRIBE spBv1.0/…/NCMD/… ───────────────▶│
  │──── PUBLISH  spBv1.0/…/NBIRTH/… (seq=0) ──────▶│
  │──── PUBLISH  spBv1.0/…/NDATA/…  (seq=1) ──────▶│
  │──── PUBLISH  spBv1.0/…/NDATA/…  (seq=2) ──────▶│
  │                     ⋮
  │◀─── PUBLISH  spBv1.0/…/NCMD/…  (Rebirth) ──────│  ← host command
  │──── PUBLISH  spBv1.0/…/NBIRTH/… (seq=0) ──────▶│
  │                     ⋮
  │──── PUBLISH  spBv1.0/…/NDEATH/… (QoS 1) ──────▶│  ← graceful shutdown
  │──── DISCONNECT ────────────────────────────────▶│
```

---

## Build

```bash
make build          # current OS/arch
make linux          # Linux amd64
make windows        # Windows amd64 (.exe)
```

> **No protoc required.** The binary protobuf encoder is hand-rolled in `sparkplug/proto.go`.
> Run `make proto` only if you want to regenerate Go bindings from the `.proto` file (requires `protoc` + `protoc-gen-go`).

---

## Usage

### NBIRTH only (connect, publish, exit)

```bash
./pub -group plant-floor -node valve-eon
./pub -broker tcp://host:1883 -group site-A -node FCV-101
```

### Valve calibration simulation

```bash
./pub -sim valve \
      -group plant-floor \
      -node  FCV-101 \
      -cycles   3 \
      -steps    20 \
      -interval 500ms \
      -noise    0.02
```

Topics published:
```
spBv1.0/plant-floor/NBIRTH/FCV-101   ← once on connect
spBv1.0/plant-floor/NDATA/FCV-101    ← every step (60 messages for 3×20)
spBv1.0/plant-floor/NDEATH/FCV-101   ← once on exit
```

Payload is binary protobuf. Decode with any Sparkplug B compatible host (e.g. Ignition Cirrus Link, HiveMQ Sparkplug extension, or `protoc --decode`).

---

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-group` | `plant-floor` | Sparkplug B group ID |
| `-node` | `valve-eon` | Sparkplug B EoN node ID |
| `-sim` | — | `valve` to run simulation |
| `-signals` | `cycle,step,position_pct,…` | Console column labels (positional) |
| `-interval` | `500ms` | Delay between NDATA messages |
| `-cycles` | `3` | Full valve strokes |
| `-steps` | `20` | Points per cycle |
| `-noise` | `0.02` | Noise fraction (0.0 = clean, 0.1 = 10%) |
| `-broker` | `tcp://localhost:1883` | Broker URI |
| `-client` | `go-mqtt-pub` | MQTT client ID |
| `-user` / `-pass` | — | Auth (optional) |

---

## Makefile shortcuts

```bash
# Default (3 cycles, 500ms, group=plant-floor, node=valve-eon)
make sim

# Custom group/node
make sim GROUP=site-A NODE=FCV-101

# Remote broker, fast burst
make sim-fast BROKER=tcp://192.168.1.10:1883 GROUP=refinery NODE=valve01 CYCLES=5

# Regenerate Go protobuf bindings (requires protoc)
make proto
```

---

## Metric types

| Metric | Sparkplug type | Proto field |
|--------|---------------|-------------|
| `bdSeq` | UInt64 (8) | `long_value` |
| `cycle` | UInt32 (7) | `int_value` |
| `step` | UInt32 (7) | `int_value` |
| `position_pct` | Double (10) | `double_value` |
| `pressure_in_bar` | Double (10) | `double_value` |
| `pressure_out_bar` | Double (10) | `double_value` |
| `flow_m3h` | Double (10) | `double_value` |

---

## Sparkplug B spec compliance notes

- **Topic namespace**: `spBv1.0/{group}/{msgType}/{eonNode}` — Section 6.1
- **bdSeq**: uint64, carried in NDEATH will and NBIRTH; increments per session, wraps 255→0 — Section 6.3
- **seq**: 0 in NBIRTH, +1 per subsequent message, wraps 255→0 — Section 6.4
- **Timestamps**: Unix epoch milliseconds (uint64) — Section 6.5
- **Payload encoding**: Sparkplug B protobuf (Appendix 1)
- **NDEATH will**: binary payload, QoS 1, retained=false — Section 6.3.2
- **NCMD**: node subscribes and handles `Node Control/Rebirth` — Section 6.6
