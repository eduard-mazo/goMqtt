BINARY   := pub
BROKER   ?= tcp://localhost:1883
CLIENT   ?= go-mqtt-pub
USER     ?=
PASS     ?=

# Sparkplug B namespace
GROUP    ?= plant-floor
NODE     ?= valve-eon

# Simulation defaults
SIM      ?= valve
SIGNALS  ?= cycle,step,position_pct,pressure_in_bar,pressure_out_bar,flow_m3h,valve_sp,valve_dp
INTERVAL ?= 500ms
CYCLES   ?= 3
STEPS    ?= 20
NOISE    ?= 0.02

# Web UI
PORT     ?= 8080

.PHONY: build run sim sim-fast linux windows clean proto \
        ui-install ui-build ui-dev web web-dev dev

# ── Core Go builds ───────────────────────────────────────────────────────────

build:
	go build -o $(BINARY) .

linux:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY) .

windows:
	GOOS=windows GOARCH=amd64 go build -o $(BINARY).exe .

# ── CLI mode (unchanged) ─────────────────────────────────────────────────────

# Publish NBIRTH only (no simulation).
run: build
	./$(BINARY) \
		-broker  "$(BROKER)" \
		-client  "$(CLIENT)" \
		-group   "$(GROUP)" \
		-node    "$(NODE)" \
		$(if $(USER),-user "$(USER)") \
		$(if $(PASS),-pass "$(PASS)")

sim: build
	./$(BINARY) \
		-broker   "$(BROKER)" \
		-client   "$(CLIENT)" \
		-group    "$(GROUP)" \
		-node     "$(NODE)" \
		-sim      $(SIM) \
		-signals  "$(SIGNALS)" \
		-interval $(INTERVAL) \
		-cycles   $(CYCLES) \
		-steps    $(STEPS) \
		-noise    $(NOISE) \
		$(if $(USER),-user "$(USER)") \
		$(if $(PASS),-pass "$(PASS)")

sim-fast: build
	./$(BINARY) \
		-broker   "$(BROKER)" \
		-client   "$(CLIENT)" \
		-group    "$(GROUP)" \
		-node     "$(NODE)" \
		-sim      $(SIM) \
		-signals  "$(SIGNALS)" \
		-interval 0s \
		-cycles   $(CYCLES) \
		-steps    $(STEPS) \
		-noise    $(NOISE)

# ── Vue frontend ─────────────────────────────────────────────────────────────

# Install npm dependencies (run once).
ui-install:
	cd web && npm install

# Build the Vue frontend into web/dist.
ui-build:
	cd web && npm run build

# Run the Vite dev server (proxies /api and /ws to the Go server on PORT).
ui-dev:
	cd web && npm run dev

# ── Web UI (embedded) ────────────────────────────────────────────────────────

# Build frontend + embed into the Go binary, then run it.
web: ui-build
	go build -tags embed -o $(BINARY) .
	./$(BINARY) -web -port $(PORT)

# Build Go API server only (no embedded UI) and run it.
# Use alongside `make ui-dev` in another terminal for development.
web-dev: build
	./$(BINARY) -web -port $(PORT)

# One-command dev workflow:
# Terminal 1: make dev       → starts Go API server
# Terminal 2: make ui-dev    → starts Vite dev server with proxy
dev: web-dev

# ── Proto + clean ────────────────────────────────────────────────────────────

# Regenerate sparkplug/sparkplug_b.proto → Go bindings (optional, requires protoc).
# Install: https://grpc.io/docs/protoc-installation/
proto:
	@which protoc > /dev/null 2>&1 || \
		(echo "protoc not found — see https://grpc.io/docs/protoc-installation/ (not required for building goMqtt)"; exit 1)
	protoc --go_out=. --go_opt=paths=source_relative \
		sparkplug/sparkplug_b.proto

clean:
	rm -f $(BINARY) $(BINARY).exe $(BINARY).zip
	rm -rf web/dist
