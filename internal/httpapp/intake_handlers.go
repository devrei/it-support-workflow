package httpapp

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/ui"
)

func (s *server) createIntake(w http.ResponseWriter, r *http.Request) {
	sessionID, err := demoSession(w, r)
	if err != nil {
		http.Error(w, "unable to start demo session", http.StatusInternalServerError)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	submission := intake.Submission{
		SessionID:   sessionID,
		Requester:   strings.TrimSpace(r.FormValue("requester")),
		Department:  strings.TrimSpace(r.FormValue("department")),
		Title:       strings.TrimSpace(r.FormValue("title")),
		Request:     strings.TrimSpace(r.FormValue("request")),
		Category:    strings.TrimSpace(r.FormValue("category")),
		RequestKind: strings.TrimSpace(r.FormValue("request_kind")),
		Impact:      strings.TrimSpace(r.FormValue("impact")),
		Urgency:     strings.TrimSpace(r.FormValue("urgency")),
	}
	if message := validateSubmission(submission); message != "" {
		if isHTMX(r) {
			s.render(w, r, ui.IntakePanel(submission, message))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		meta := s.pageMeta("/intake", "Request support | Northstar Service Desk",
			"Submit a temporary synthetic request and see deterministic ticket type, priority, support tier, queue, and SLA routing.")
		s.render(w, r, ui.IntakePage(meta, submission, message))
		return
	}
	submission.ID, err = demoTicketID()
	if err != nil {
		http.Error(w, "unable to create ticket reference", http.StatusInternalServerError)
		return
	}
	ticket, err := s.intakes.Create(r.Context(), submission)
	if err != nil {
		slog.Error("create intake ticket", "error", err)
		http.Error(w, "unable to save the demo ticket", http.StatusInternalServerError)
		return
	}
	if !isHTMX(r) {
		http.Redirect(w, r, "/dashboard/tickets/"+ticket.ID, http.StatusSeeOther)
		return
	}
	s.render(w, r, ui.IntakeConfirmation(ticket))
}
