BINARY   := pub
BROKER   ?= tcp://localhost:1883
TOPIC    ?= test/topic
MSG      ?= {"value": 42}
CLIENT   ?= go-mqtt-pub
USER     ?=
PASS     ?=
QOS      ?= 0

# Simulation defaults
SIM      ?= valve
SIGNALS  ?= cycle,step,pos,p_in,p_out,flow
INTERVAL ?= 500ms
CYCLES   ?= 3
STEPS    ?= 20
NOISE    ?= 0.02

.PHONY: build run sim sim-fast linux windows clean

build:
	go build -o $(BINARY) .

linux:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY) .

windows:
	GOOS=windows GOARCH=amd64 go build -o $(BINARY).exe .

run: build
	./$(BINARY) \
		-broker  "$(BROKER)" \
		-topic   "$(TOPIC)" \
		-msg     '$(MSG)' \
		-client  "$(CLIENT)" \
		-qos     $(QOS) \
		$(if $(USER),-user "$(USER)") \
		$(if $(PASS),-pass "$(PASS)")

sim: build
	./$(BINARY) \
		-broker   "$(BROKER)" \
		-client   "$(CLIENT)" \
		-qos      $(QOS) \
		-sim      $(SIM) \
		-topic    "$(TOPIC)" \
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
		-qos      $(QOS) \
		-sim      $(SIM) \
		-topic    "$(TOPIC)" \
		-signals  "$(SIGNALS)" \
		-interval 0s \
		-cycles   $(CYCLES) \
		-steps    $(STEPS) \
		-noise    $(NOISE)

clean:
	rm -f $(BINARY) $(BINARY).exe $(BINARY).zip
