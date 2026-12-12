package httpapp

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestSearchKnowledgeToolReturnsCitedPassages(t *testing.T) {
	handler := newTestHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/tools/search_knowledge", strings.NewReader(`{"query":"VPN connection failure for a team"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, `"id":"kb-vpn"`) || !strings.Contains(body, `"source":"internal/knowledge/articles/vpn.md"`) {
		t.Fatalf("response did not contain the cited VPN passage: %s", body)
	}
}

func TestLookupToolsExposeOnlySyntheticTicketState(t *testing.T) {
	handler := newTestHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/tools/lookup_account", strings.NewReader(`{"ticket_id":"IT-1042"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if body := response.Body.String(); !strings.Contains(body, `"synthetic":true`) || !strings.Contains(body, `"source":"mock-directory"`) {
		t.Fatalf("response did not identify its synthetic source: %s", body)
	}
}

func TestUnknownToolIsRejected(t *testing.T) {
	handler := newTestHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/tools/delete_account", strings.NewReader(`{}`))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestLookupToolCannotReadAnotherSessionsIntake(t *testing.T) {
	handler := newTestHandler(t)
	form := "requester=Demo+Person&department=Operations&category=Device+support&request_kind=Something+is+broken&impact=One+person&urgency=Work+blocked&title=Laptop+will+not+start&request=The+fictional+laptop+does+not+start+after+an+update."
	createRequest := httptest.NewRequest(http.MethodPost, "/intake", strings.NewReader(form))
	createRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRequest.Header.Set("HX-Request", "true")
	createResponse := httptest.NewRecorder()
	handler.ServeHTTP(createResponse, createRequest)

	id := regexp.MustCompile(`DEMO-[A-F0-9]+`).FindString(createResponse.Body.String())
	if id == "" || len(createResponse.Result().Cookies()) == 0 {
		t.Fatalf("create response lacked ticket ID or session cookie: %s", createResponse.Body.String())
	}
	body := `{"ticket_id":"` + id + `"}`

	sameSession := httptest.NewRequest(http.MethodPost, "/api/tools/lookup_device", strings.NewReader(body))
	sameSession.AddCookie(createResponse.Result().Cookies()[0])
	sameResponse := httptest.NewRecorder()
	handler.ServeHTTP(sameResponse, sameSession)
	if sameResponse.Code != http.StatusOK {
		t.Fatalf("same-session status = %d, want %d", sameResponse.Code, http.StatusOK)
	}

	otherSession := httptest.NewRequest(http.MethodPost, "/api/tools/lookup_device", strings.NewReader(body))
	otherResponse := httptest.NewRecorder()
	handler.ServeHTTP(otherResponse, otherSession)
	if otherResponse.Code != http.StatusNotFound {
		t.Fatalf("other-session status = %d, want %d", otherResponse.Code, http.StatusNotFound)
	}
}
