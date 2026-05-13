package api

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
)

// Server is the HTTP API + WebSocket server.
type Server struct {
	mux  *http.ServeMux
	hub  *Hub
	ctrl *Controller
}

// NewServer constructs the server. staticFS may be nil (API-only mode for dev).
func NewServer(ctrl *Controller, staticFS fs.FS) *Server {
	s := &Server{
		mux:  http.NewServeMux(),
		hub:  ctrl.hub,
		ctrl: ctrl,
	}
	s.routes(staticFS)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes(staticFS fs.FS) {
	s.mux.HandleFunc("/ws", s.hub.ServeWS)

	s.mux.HandleFunc("/api/status", s.handleStatus)
	s.mux.HandleFunc("/api/connect", s.handleConnect)
	s.mux.HandleFunc("/api/disconnect", s.handleDisconnect)
	s.mux.HandleFunc("/api/message/single", s.handleSingleMessage)
	s.mux.HandleFunc("/api/simulation/start", s.handleSimStart)
	s.mux.HandleFunc("/api/simulation/stop", s.handleSimStop)
	s.mux.HandleFunc("/api/stress/start", s.handleStressStart)
	s.mux.HandleFunc("/api/stress/stop", s.handleStressStop)
	s.mux.HandleFunc("/api/benchmark/run", s.handleBenchmarkRun)
	s.mux.HandleFunc("/api/publisher/start", s.handlePublisherStart)
	s.mux.HandleFunc("/api/publisher/stop", s.handlePublisherStop)
	s.mux.HandleFunc("/api/signals", s.handleSignalList)
	s.mux.HandleFunc("/api/publish/signal", s.handlePublishSignal)
	s.mux.HandleFunc("/api/publish/signals", s.handlePublishSignals)

	if staticFS != nil {
		s.mux.Handle("/", http.FileServer(http.FS(staticFS)))
	}
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeOK(w, s.ctrl.Status())
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req ConnectRequest
	if err := decode(r.Body, &req); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.Connect(req); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.ctrl.log("info", "Connected to "+req.Broker)
	s.ctrl.BroadcastStatus()
	writeOK(w, s.ctrl.Status())
}

func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if err := s.ctrl.Disconnect(); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.ctrl.log("info", "Disconnected")
	s.ctrl.BroadcastStatus()
	writeOK(w, nil)
}

func (s *Server) handleSingleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req SingleMessageRequest
	if err := decode(r.Body, &req); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.PublishSingle(req); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (s *Server) handleSimStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var cfg SimulationConfig
	if err := decode(r.Body, &cfg); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.StartSimulation(cfg); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (s *Server) handleSimStop(w http.ResponseWriter, _ *http.Request) {
	s.ctrl.StopSimulation()
	writeOK(w, nil)
}

func (s *Server) handleStressStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var cfg StressConfig
	if err := decode(r.Body, &cfg); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.StartStress(cfg); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (s *Server) handleStressStop(w http.ResponseWriter, _ *http.Request) {
	s.ctrl.StopStress()
	writeOK(w, nil)
}

func (s *Server) handleBenchmarkRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var cfg BenchmarkConfig
	if err := decode(r.Body, &cfg); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	go s.ctrl.RunBenchmark(cfg)
	writeOK(w, map[string]string{"status": "started"})
}

func (s *Server) handlePublisherStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req PublisherStartRequest
	if err := decode(r.Body, &req); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.StartPublisher(req); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (s *Server) handlePublisherStop(w http.ResponseWriter, _ *http.Request) {
	s.ctrl.StopPublisher()
	writeOK(w, nil)
}

func (s *Server) handleSignalList(w http.ResponseWriter, _ *http.Request) {
	sigs := s.ctrl.Signals()
	writeOK(w, SignalListResponse{Count: len(sigs), Signals: sigs})
}

func (s *Server) handlePublishSignal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req PublishSignalRequest
	if err := decode(r.Body, &req); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.PublishSignal(req); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.ctrl.log("info", fmt.Sprintf("published signal %q = %.4f", req.MetricName, req.Value))
	writeOK(w, nil)
}

func (s *Server) handlePublishSignals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeFail(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req PublishSignalsRequest
	if err := decode(r.Body, &req); err != nil {
		writeFail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.ctrl.PublishSignals(req); err != nil {
		writeFail(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.ctrl.log("info", fmt.Sprintf("published %d signals (batch)", len(req.Signals)))
	writeOK(w, nil)
}

func decode(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v)
}

func writeOK(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(APIResponse{Success: true, Data: data})
}

func writeFail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(APIResponse{Success: false, Message: msg})
}
