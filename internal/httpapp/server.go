package httpapp

import (
	"embed"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/knowledge"
	"github.com/devrei/it-support-workflow/internal/support"
	"github.com/devrei/it-support-workflow/internal/ui"
)

//go:embed static/*
var staticFiles embed.FS

type server struct {
	store     *support.Store
	intakes   *intake.Store
	knowledge *knowledge.Index
}

// New builds the complete application handler from explicit domain dependencies.
func New(store *support.Store, intakes *intake.Store, knowledgeIndex *knowledge.Index) http.Handler {
	app := &server{store: store, intakes: intakes, knowledge: knowledgeIndex}
	mux := http.NewServeMux()

	assets, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(assets)))
	mux.HandleFunc("GET /healthz", app.health)
	mux.HandleFunc("GET /{$}", app.landing)
	mux.HandleFunc("GET /dashboard", app.dashboard)
	mux.HandleFunc("GET /intake", app.intakeForm)
	mux.HandleFunc("GET /how-it-works", app.howItWorks)
	mux.HandleFunc("GET /knowledge", app.knowledgeBase)
	mux.HandleFunc("GET /knowledge/{id}", app.knowledgeArticle)
	mux.HandleFunc("POST /intake", app.createIntake)
	mux.HandleFunc("GET /dashboard/tickets/{id}", app.ticket)
	mux.HandleFunc("POST /tickets/{id}/approve", app.approve)
	mux.HandleFunc("POST /tickets/{id}/reset", app.reset)
	mux.HandleFunc("POST /tickets/{id}/delete", app.deleteIntake)
	mux.HandleFunc("POST /api/tools/{name}", app.runTool)

	return securityHeaders(mux)
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *server) landing(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, ui.LandingPage())
}

func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	sessionID, err := demoSession(w, r)
	if err != nil {
		http.Error(w, "unable to start demo session", http.StatusInternalServerError)
		return
	}
	tickets, err := s.visibleTickets(r, sessionID)
	if err != nil {
		slog.Error("load ticket queue", "error", err)
		http.Error(w, "unable to load ticket queue", http.StatusInternalServerError)
		return
	}
	s.render(w, r, ui.DashboardPage(tickets, tickets[0]))
}

func (s *server) intakeForm(w http.ResponseWriter, r *http.Request) {
	if _, err := demoSession(w, r); err != nil {
		http.Error(w, "unable to start demo session", http.StatusInternalServerError)
		return
	}
	s.render(w, r, ui.IntakePage(intake.Submission{}, ""))
}

func (s *server) howItWorks(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, ui.HowPage())
}

func (s *server) knowledgeBase(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	articles := s.knowledge.Articles()
	if query != "" {
		articles = s.knowledge.Search(query, 20)
	}
	var selected knowledge.Article
	if len(articles) > 0 {
		selected = articles[0]
	}
	s.render(w, r, ui.KnowledgePage(articles, selected, query))
}

func (s *server) knowledgeArticle(w http.ResponseWriter, r *http.Request) {
	selected, ok := s.knowledge.Article(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.render(w, r, ui.KnowledgePage(s.knowledge.Articles(), selected, ""))
}

func (s *server) visibleTickets(r *http.Request, sessionID string) ([]support.Ticket, error) {
	submitted, err := s.intakes.Tickets(r.Context(), sessionID)
	if err != nil {
		return nil, err
	}
	return append(submitted, s.store.Tickets()...), nil
}

func (s *server) render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := component.Render(r.Context(), w); err != nil {
		slog.Error("render failed", "path", r.URL.Path, "error", err)
	}
}

func isHTMX(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("HX-Request"), "true")
}
