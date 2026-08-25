package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"cpm-float/internal/network"
	"cpm-float/internal/pert"
	"cpm-float/internal/runbook"
)

type Server struct {
	mux  *http.ServeMux
	addr string
	book *runbook.Book
}

func New(addr string) *Server {
	s := &Server{
		mux:  http.NewServeMux(),
		addr: addr,
		book: runbook.NewBook(64),
	}
	s.routes()
	return s
}

func Serve(addr string) error {
	return New(addr).ListenAndServe()
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) Book() *runbook.Book {
	return s.book
}

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/plan", s.handlePlan)
	s.mux.HandleFunc("/api/history", s.handleHistory)
	s.mux.HandleFunc("/api/health", s.handleHealth)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, http.StatusOK, s.book.List())
}

func (s *Server) handlePlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req struct {
		Input  network.Input `json:"network"`
		Target *float64      `json:"target,omitempty"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	triples, err := pert.ExtractTriples(req.Input)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	var activities []runbook.ActivitySummary
	var duration float64
	var path []string
	var mean, stddev, prob *float64
	if len(triples) > 0 {
		filled := pert.FillDurations(req.Input, triples)
		proj, err := pert.BuildProject(filled, triples)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		duration = proj.Duration
		path = proj.CriticalWithoutDummies()
		activities = pertSummaries(filled, proj)
		mean = &proj.Duration
		stddev = &proj.StdDev
		if req.Target != nil {
			p := proj.Probability(*req.Target)
			prob = &p
		}
	} else {
		plan, err := network.Plan(req.Input)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		plan = network.HoldDurLive(plan)
		plan = HoldAPILive(plan)
		duration = plan.MaxDuration()
		path = plan.PathActivities
		crit := plan.CriticalIDSet()
		activities = make([]runbook.ActivitySummary, 0, len(plan.Activities))
		for _, ref := range plan.Activities {
			n := ref.Node
			activities = append(activities, runbook.ActivitySummary{
				ID:       ref.ID,
				ES:       n.ES,
				EF:       n.EF,
				LS:       n.LS,
				LF:       n.LF,
				TF:       n.TF,
				FF:       ref.Free,
				Critical: crit[ref.ID],
			})
		}
	}
	entry := runbook.Entry{
		ID:           fmt.Sprintf("run-%d", s.book.NextSeq()+1),
		Input:        req.Input,
		Duration:     duration,
		CriticalPath: path,
		Activities:   activities,
		Mean:         mean,
		StdDev:       stddev,
		Probability:  prob,
		Note:         "cpm-float plan",
	}
	if err := s.book.Add(entry); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, planResponse{
		Duration:     duration,
		CriticalPath: path,
		Activities:   activities,
		Mean:         mean,
		StdDev:       stddev,
		Probability:  prob,
	})
}

func pertSummaries(in network.Input, proj *pert.Project) []runbook.ActivitySummary {
	out := make([]runbook.ActivitySummary, 0, len(in.Activities))
	for _, a := range in.Activities {
		out = append(out, runbook.ActivitySummary{
			ID:       a.ID,
			Critical: proj.IsCritical(a.ID),
		})
	}
	return out
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type planResponse struct {
	Duration     float64                   `json:"duration"`
	CriticalPath []string                  `json:"critical_path"`
	Activities   []runbook.ActivitySummary `json:"activities"`
	Mean         *float64                  `json:"mean,omitempty"`
	StdDev       *float64                  `json:"std_dev,omitempty"`
	Probability  *float64                  `json:"probability,omitempty"`
}
