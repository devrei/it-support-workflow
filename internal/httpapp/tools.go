package httpapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/support"
)

type toolRequest struct {
	Query    string `json:"query"`
	TicketID string `json:"ticket_id"`
}

type toolResponse struct {
	OK     bool   `json:"ok"`
	Result any    `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

func (s *server) runTool(w http.ResponseWriter, r *http.Request) {
	// The route name is matched against a closed allowlist below. Model output
	// never becomes a database query, URL, or arbitrary function invocation.
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request toolRequest
	if err := decoder.Decode(&request); err != nil {
		s.writeToolError(w, http.StatusBadRequest, "Tool arguments must be valid JSON.")
		return
	}

	switch r.PathValue("name") {
	case "search_knowledge":
		query := strings.TrimSpace(request.Query)
		if len(query) < 3 || len(query) > 300 {
			s.writeToolError(w, http.StatusBadRequest, "query must contain 3 to 300 characters")
			return
		}
		articles := s.knowledge.Search(query, 3)
		s.writeToolResult(w, map[string]any{
			"query": query, "passages": articles, "count": len(articles),
			"note": "Only approved synthetic support articles were searched.",
		})
	case "lookup_account", "lookup_device":
		ticket, err := s.visibleTicket(w, r, strings.TrimSpace(request.TicketID))
		if errors.Is(err, intake.ErrNotFound) || errors.Is(err, support.ErrTicketNotFound) {
			s.writeToolError(w, http.StatusNotFound, "ticket is not visible in this demo session")
			return
		}
		if err != nil {
			s.writeToolError(w, http.StatusInternalServerError, "the simulated lookup failed")
			return
		}
		if r.PathValue("name") == "lookup_account" {
			s.writeToolResult(w, map[string]any{
				"ticket_id": ticket.ID, "requester": ticket.Requester, "account_state": ticket.AccountState,
				"source": "mock-directory", "synthetic": true,
			})
			return
		}
		s.writeToolResult(w, map[string]any{
			"ticket_id": ticket.ID, "requester": ticket.Requester, "device_state": ticket.Device,
			"source": "mock-device-management", "synthetic": true,
		})
	default:
		s.writeToolError(w, http.StatusNotFound, "unknown support tool")
	}
}

func (s *server) visibleTicket(w http.ResponseWriter, r *http.Request, id string) (support.Ticket, error) {
	if id == "" || len(id) > 32 {
		return support.Ticket{}, support.ErrTicketNotFound
	}
	if ticket, ok := s.store.Ticket(id); ok {
		return ticket, nil
	}
	sessionID, err := demoSession(w, r)
	if err != nil {
		return support.Ticket{}, fmt.Errorf("start demo session: %w", err)
	}
	return s.intakes.Ticket(r.Context(), sessionID, id)
}

func (s *server) writeToolResult(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(toolResponse{OK: true, Result: result})
}

func (s *server) writeToolError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(toolResponse{OK: false, Error: message})
}
