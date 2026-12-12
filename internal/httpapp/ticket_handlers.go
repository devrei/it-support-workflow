package httpapp

import (
	"errors"
	"net/http"

	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/support"
	"github.com/devrei/it-support-workflow/internal/ui"
)

func (s *server) ticket(w http.ResponseWriter, r *http.Request) {
	s.renderTicket(w, r, r.PathValue("id"))
}

func (s *server) approve(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.Approve(id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.respondAfterMutation(w, r, id)
}

func (s *server) reset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.store.Reset(id); err != nil {
		s.writeStoreError(w, err)
		return
	}
	s.respondAfterMutation(w, r, id)
}

func (s *server) deleteIntake(w http.ResponseWriter, r *http.Request) {
	sessionID, err := demoSession(w, r)
	if err != nil {
		http.Error(w, "unable to start demo session", http.StatusInternalServerError)
		return
	}
	if err := s.intakes.Delete(r.Context(), sessionID, r.PathValue("id")); err != nil {
		if errors.Is(err, intake.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to delete temporary ticket", http.StatusInternalServerError)
		return
	}
	if !isHTMX(r) {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	tickets, err := s.visibleTickets(r, sessionID)
	if err != nil {
		http.Error(w, "unable to load ticket queue", http.StatusInternalServerError)
		return
	}
	s.render(w, r, ui.AppShell(tickets, tickets[0]))
}

func (s *server) respondAfterMutation(w http.ResponseWriter, r *http.Request, id string) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/dashboard/tickets/"+id, http.StatusSeeOther)
		return
	}
	s.renderTicket(w, r, id)
}

func (s *server) renderTicket(w http.ResponseWriter, r *http.Request, id string) {
	sessionID, err := demoSession(w, r)
	if err != nil {
		http.Error(w, "unable to start demo session", http.StatusInternalServerError)
		return
	}
	ticket, ok := s.store.Ticket(id)
	if !ok {
		ticket, err = s.intakes.Ticket(r.Context(), sessionID, id)
		if errors.Is(err, intake.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "unable to load ticket", http.StatusInternalServerError)
			return
		}
	}
	tickets, err := s.visibleTickets(r, sessionID)
	if err != nil {
		http.Error(w, "unable to load ticket queue", http.StatusInternalServerError)
		return
	}
	if isHTMX(r) {
		s.render(w, r, ui.AppShell(tickets, ticket))
		return
	}
	meta := s.pageMeta("/dashboard/tickets/"+ticket.ID, ticket.Title+" | Northstar Service Desk",
		"Review the synthetic "+ticket.TicketType+" assigned to "+ticket.RoutingQueue+", including mock system state, proposed action, and audit history.")
	s.render(w, r, ui.DashboardPage(meta, tickets, ticket))
}

func (s *server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, support.ErrTicketNotFound):
		http.Error(w, "ticket not found", http.StatusNotFound)
	case errors.Is(err, support.ErrApprovalNotRequired):
		http.Error(w, "approval is not required", http.StatusConflict)
	default:
		http.Error(w, "workflow update failed", http.StatusInternalServerError)
	}
}
