package httpapp

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/devrei/it-support-workflow/internal/intake"
	"github.com/devrei/it-support-workflow/internal/knowledge"
	"github.com/devrei/it-support-workflow/internal/support"
)

func TestTicketHTMXRequestReturnsFragment(t *testing.T) {
	handler := newTestHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/dashboard/tickets/IT-1047", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if strings.Contains(body, "<!doctype html>") {
		t.Error("HTMX response contained a full document")
	}
	if !strings.Contains(body, `id="app-shell"`) {
		t.Error("HTMX response did not contain the app shell")
	}
}

func TestHowItWorksIsASeparateScreen(t *testing.T) {
	handler := newTestHandler(t)

	dashboardResponse := httptest.NewRecorder()
	handler.ServeHTTP(dashboardResponse, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if strings.Contains(dashboardResponse.Body.String(), `id="how-it-works"`) {
		t.Fatal("agent dashboard included the recruiter architecture section")
	}

	howResponse := httptest.NewRecorder()
	handler.ServeHTTP(howResponse, httptest.NewRequest(http.MethodGet, "/how-it-works", nil))
	if howResponse.Code != http.StatusOK {
		t.Fatalf("how-it-works status = %d, want %d", howResponse.Code, http.StatusOK)
	}
	body := howResponse.Body.String()
	if !strings.Contains(body, `id="how-it-works"`) || !strings.Contains(body, "The model interprets") {
		t.Fatal("how-it-works screen did not contain the architecture narrative")
	}
}

func TestLandingAndAgentWorkspaceAreSeparateScreens(t *testing.T) {
	handler := newTestHandler(t)

	landingResponse := httptest.NewRecorder()
	handler.ServeHTTP(landingResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	landingBody := landingResponse.Body.String()
	if !strings.Contains(landingBody, "Support decisions you can inspect") || strings.Contains(landingBody, `id="app-shell"`) {
		t.Fatal("landing page did not remain separate from the operational dashboard")
	}

	dashboardResponse := httptest.NewRecorder()
	handler.ServeHTTP(dashboardResponse, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	dashboardBody := dashboardResponse.Body.String()
	if !strings.Contains(dashboardBody, `id="app-shell"`) || !strings.Contains(dashboardBody, "Agent workspace") {
		t.Fatal("dashboard route did not render the operational workspace")
	}
	if !strings.Contains(dashboardBody, `href="/dashboard" class="is-active"`) {
		t.Fatal("dashboard navigation tab was not active")
	}
}

func TestBrowserAIFieldsHaveLengthLimits(t *testing.T) {
	handler := newTestHandler(t)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	body := response.Body.String()
	for _, want := range []string{
		`id="chat-question" maxlength="600"`,
		`id="chat-model" value="gpt-oss:20b" maxlength="128"`,
		`id="chat-key" type="password" maxlength="256"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("dashboard did not contain %q", want)
		}
	}
}

func TestKnowledgeSearchRejectsOversizedQuery(t *testing.T) {
	handler := newTestHandler(t)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/knowledge?q="+strings.Repeat("x", 121), nil)
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestFullPagesExposeAbsoluteSharingMetadata(t *testing.T) {
	handler := newTestHandler(t)
	tests := []struct {
		path      string
		canonical string
		title     string
	}{
		{"/", "https://support.example.test/", "Inspectable AI support workflow"},
		{"/dashboard", "https://support.example.test/dashboard", "Agent workspace"},
		{"/intake", "https://support.example.test/intake", "Request support"},
		{"/knowledge/kb-vpn", "https://support.example.test/knowledge/kb-vpn", "Diagnose a VPN connection failure"},
		{"/how-it-works", "https://support.example.test/how-it-works", "How Northstar works"},
		{"/technology", "https://support.example.test/technology", "Technology"},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			body := response.Body.String()
			for _, want := range []string{
				`<link rel="canonical" href="` + test.canonical + `">`,
				`<meta property="og:url" content="` + test.canonical + `">`,
				`<meta property="og:image" content="https://support.example.test/assets/social-preview.webp">`,
				`<meta name="twitter:card" content="summary_large_image">`,
				`<link rel="icon" href="/assets/favicon.svg" type="image/svg+xml">`,
				test.title,
				`<script src="/assets/theme.js"></script>`,
				`data-theme-toggle`,
			} {
				if !strings.Contains(body, want) {
					t.Fatalf("%s did not contain %q", test.path, want)
				}
			}
		})
	}
}

func TestKnowledgeArticlesAreBrowsableAndSearchable(t *testing.T) {
	handler := newTestHandler(t)

	indexResponse := httptest.NewRecorder()
	handler.ServeHTTP(indexResponse, httptest.NewRequest(http.MethodGet, "/knowledge", nil))
	indexBody := indexResponse.Body.String()
	if indexResponse.Code != http.StatusOK || !strings.Contains(indexBody, "Diagnose a VPN connection failure") || !strings.Contains(indexBody, "kb-mfa-reset") {
		t.Fatal("knowledge index did not list the approved articles")
	}

	articleResponse := httptest.NewRecorder()
	handler.ServeHTTP(articleResponse, httptest.NewRequest(http.MethodGet, "/knowledge/kb-vpn", nil))
	articleBody := articleResponse.Body.String()
	if articleResponse.Code != http.StatusOK || !strings.Contains(articleBody, "team-wide or time-critical failure") || !strings.Contains(articleBody, "internal/knowledge/articles/vpn.md") {
		t.Fatal("article route did not render the approved passage and source")
	}

	searchResponse := httptest.NewRecorder()
	handler.ServeHTTP(searchResponse, httptest.NewRequest(http.MethodGet, "/knowledge?q=payroll+contractor", nil))
	if body := searchResponse.Body.String(); !strings.Contains(body, "Handle access to restricted business data") || strings.Contains(body, "Diagnose a VPN connection failure") {
		t.Fatal("knowledge search did not limit the article directory to relevant results")
	}

	notFoundResponse := httptest.NewRecorder()
	handler.ServeHTTP(notFoundResponse, httptest.NewRequest(http.MethodGet, "/knowledge/not-an-article", nil))
	if notFoundResponse.Code != http.StatusNotFound {
		t.Fatalf("unknown article status = %d, want %d", notFoundResponse.Code, http.StatusNotFound)
	}
}

func TestApproveWorksWithAndWithoutHTMX(t *testing.T) {
	for _, test := range []struct {
		name       string
		htmx       bool
		wantStatus int
	}{
		{name: "progressive enhancement", htmx: false, wantStatus: http.StatusSeeOther},
		{name: "fragment update", htmx: true, wantStatus: http.StatusOK},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := newTestHandler(t)
			request := httptest.NewRequest(http.MethodPost, "/tickets/IT-1042/approve", nil)
			if test.htmx {
				request.Header.Set("HX-Request", "true")
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if test.htmx && !strings.Contains(response.Body.String(), "Approved for simulated execution") {
				t.Error("HTMX response did not contain the approved state")
			}
		})
	}
}

func TestIntakeAppearsOnlyInSameSessionQueue(t *testing.T) {
	handler := newTestHandler(t)
	form := "requester=Demo+Person&department=Operations&category=Network+and+VPN&request_kind=Something+is+broken&impact=A+team&urgency=Time-critical+operations&title=VPN+will+not+connect&request=The+fictional+VPN+fails+after+the+latest+update."
	createRequest := httptest.NewRequest(http.MethodPost, "/intake", strings.NewReader(form))
	createRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRequest.Header.Set("HX-Request", "true")
	createResponse := httptest.NewRecorder()

	handler.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusOK {
		t.Fatalf("create status = %d, want %d", createResponse.Code, http.StatusOK)
	}
	cookies := createResponse.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("intake response did not set a demo session cookie")
	}

	queueRequest := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	queueRequest.AddCookie(cookies[0])
	queueResponse := httptest.NewRecorder()
	handler.ServeHTTP(queueResponse, queueRequest)
	if !strings.Contains(queueResponse.Body.String(), "VPN will not connect") {
		t.Error("same-session queue did not contain submitted ticket")
	}
	if !strings.Contains(queueResponse.Body.String(), "Network Operations") || !strings.Contains(queueResponse.Body.String(), "Tier 2") {
		t.Error("same-session queue did not show derived routing")
	}

	otherQueueRequest := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	otherQueueResponse := httptest.NewRecorder()
	handler.ServeHTTP(otherQueueResponse, otherQueueRequest)
	if strings.Contains(otherQueueResponse.Body.String(), "VPN will not connect") {
		t.Error("submitted ticket leaked into another demo session")
	}
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	intakes, err := intake.Open(filepath.Join(t.TempDir(), "intake.db"), time.Now)
	if err != nil {
		t.Fatalf("intake.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = intakes.Close() })
	knowledgeIndex, err := knowledge.NewIndex()
	if err != nil {
		t.Fatalf("knowledge.NewIndex() error = %v", err)
	}
	return New(support.NewStore(time.Now), intakes, knowledgeIndex, "https://support.example.test")
}
