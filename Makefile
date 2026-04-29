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
SIGNALS  ?= cycle,step,pos,p_in,p_out,flow
INTERVAL ?= 500ms
CYCLES   ?= 3
STEPS    ?= 20
NOISE    ?= 0.02

.PHONY: build run sim sim-fast linux windows clean proto

build:
	go build -o $(BINARY) .

linux:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY) .

windows:
	GOOS=windows GOARCH=amd64 go build -o $(BINARY).exe .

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

# Regenerate sparkplug/sparkplug_b.proto → Go bindings (optional, requires protoc).
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		sparkplug/sparkplug_b.proto

clean:
	rm -f $(BINARY) $(BINARY).exe $(BINARY).zip
