package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testGraphConfig() AccountConfig {
	return AccountConfig{
		Provider:    "graph",
		Username:    "me@example.com",
		TenantID:    "tenant",
		ClientID:    "client",
		AccessToken: "fake-token",
		TokenExpiry: time.Now().Add(time.Hour).Unix(),
	}
}

func TestBuildGraphSearchQuery(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)

	q := buildGraphSearchQuery(SearchFilter{
		From:           "alice@example.com",
		UnreadOnly:     true,
		HasAttachments: true,
		Since:          since,
		Before:         before,
	}, 15)
	if !strings.HasPrefix(q, "$filter=") || !strings.Contains(q, "$orderby=receivedDateTime") {
		t.Fatalf("expected $filter+$orderby for structured-only query, got %s", q)
	}
	decoded, _ := url.QueryUnescape(q)
	for _, want := range []string{
		"receivedDateTime ge 2026-12-01T00:00:00Z",
		"receivedDateTime lt 2026-12-20T00:00:00Z",
		"from/emailAddress/address eq 'alice@example.com'",
		"isRead eq false",
		"hasAttachments eq true",
		"isRead,hasAttachments",
	} {
		if !strings.Contains(decoded, want) {
			t.Errorf("filter query missing %q: %s", want, decoded)
		}
	}

	q = buildGraphSearchQuery(SearchFilter{
		Query:          `hello "world"`,
		From:           "alice",
		UnreadOnly:     true,
		HasAttachments: true,
		Since:          since,
	}, 10)
	if !strings.HasPrefix(q, "$search=") || strings.Contains(q, "$orderby") {
		t.Fatalf("expected $search without $orderby for free-text query, got %s", q)
	}
	decoded, _ = url.QueryUnescape(q)
	for _, want := range []string{`"hello \"world\""`, `from:"alice"`, "isRead:false", "hasAttachments:true", "received>=2026-12-01"} {
		if !strings.Contains(decoded, want) {
			t.Errorf("search query missing %q: %s", want, decoded)
		}
	}
}

func TestSendEmailGraph_ThreadedReply(t *testing.T) {
	var steps []string
	var patched map[string]any
	var uploadedAtt map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		steps = append(steps, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "GET" && r.URL.Path == "/users/me@example.com/messages":
			if !strings.Contains(r.URL.Query().Get("$filter"), "internetMessageId eq '<orig@example.com>'") {
				t.Errorf("unexpected filter: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"value": []map[string]string{{"id": "orig-id"}}})
		case r.Method == "POST" && r.URL.Path == "/users/me@example.com/messages/orig-id/createReply":
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "draft-id"})
		case r.Method == "PATCH" && r.URL.Path == "/users/me@example.com/messages/draft-id":
			_ = json.NewDecoder(r.Body).Decode(&patched)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "draft-id"})
		case r.Method == "POST" && r.URL.Path == "/users/me@example.com/messages/draft-id/attachments":
			_ = json.NewDecoder(r.Body).Decode(&uploadedAtt)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "att-1"})
		case r.Method == "POST" && r.URL.Path == "/users/me@example.com/messages/draft-id/send":
			w.WriteHeader(http.StatusAccepted)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	oldBase := graphBaseURL
	graphBaseURL = srv.URL
	defer func() { graphBaseURL = oldBase }()

	err := SendEmailGraph(testGraphConfig(), OutgoingEmail{
		To:          []string{"bob@example.com"},
		Subject:     "Re: Hello",
		Body:        "Thanks!",
		InReplyTo:   "<orig@example.com>",
		Attachments: []Attachment{{Name: "note.txt", ContentType: "text/plain", Data: []byte("hi")}},
	})
	if err != nil {
		t.Fatalf("SendEmailGraph reply failed: %v", err)
	}
	wantSteps := []string{
		"GET /users/me@example.com/messages",
		"POST /users/me@example.com/messages/orig-id/createReply",
		"PATCH /users/me@example.com/messages/draft-id",
		"POST /users/me@example.com/messages/draft-id/attachments",
		"POST /users/me@example.com/messages/draft-id/send",
	}
	if strings.Join(steps, "|") != strings.Join(wantSteps, "|") {
		t.Errorf("steps = %v, want %v", steps, wantSteps)
	}
	if patched["subject"] != "Re: Hello" {
		t.Errorf("patched subject = %v", patched["subject"])
	}
	if uploadedAtt["name"] != "note.txt" {
		t.Errorf("uploaded attachment = %v", uploadedAtt)
	}
}

func TestCreateDraftGraph_PlainAndReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == "POST" && r.URL.Path == "/users/me@example.com/messages":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "plain-draft"})
		case r.Method == "GET" && r.URL.Path == "/users/me@example.com/messages":
			_ = json.NewEncoder(w).Encode(map[string]any{"value": []map[string]string{{"id": "orig-id"}}})
		case r.Method == "POST" && r.URL.Path == "/users/me@example.com/messages/orig-id/createReply":
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "reply-draft"})
		case r.Method == "PATCH" && r.URL.Path == "/users/me@example.com/messages/reply-draft":
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "reply-draft"})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	oldBase := graphBaseURL
	graphBaseURL = srv.URL
	defer func() { graphBaseURL = oldBase }()

	d1, err := CreateDraftGraph(testGraphConfig(), OutgoingEmail{
		To:      []string{"bob@example.com"},
		Subject: "Draft",
		Body:    "Hello",
	})
	if err != nil || d1.ID != "plain-draft" || d1.Folder != "Drafts" {
		t.Fatalf("plain draft = %+v, err = %v", d1, err)
	}

	d2, err := CreateDraftGraph(testGraphConfig(), OutgoingEmail{
		To:        []string{"bob@example.com"},
		Subject:   "Re: Thread",
		Body:      "Draft reply",
		InReplyTo: "orig@example.com",
	})
	if err != nil || d2.ID != "reply-draft" {
		t.Fatalf("reply draft = %+v, err = %v", d2, err)
	}
}

func TestDownloadAttachmentGraph(t *testing.T) {
	payload := []byte("hello attachment")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/users/me@example.com/messages/m1/attachments":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []map[string]any{
					{"@odata.type": "#microsoft.graph.fileAttachment", "id": "a1", "name": "Report.pdf", "contentType": "application/pdf", "size": len(payload)},
				},
			})
		case "/users/me@example.com/messages/m1/attachments/a1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"@odata.type":  "#microsoft.graph.fileAttachment",
				"name":         "Report.pdf",
				"contentType":  "application/pdf",
				"contentBytes": base64.StdEncoding.EncodeToString(payload),
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	oldBase := graphBaseURL
	graphBaseURL = srv.URL
	defer func() { graphBaseURL = oldBase }()

	dir := t.TempDir()
	res, err := DownloadAttachmentGraph(testGraphConfig(), "m1", "report.pdf", dir)
	if err != nil {
		t.Fatalf("DownloadAttachmentGraph: %v", err)
	}
	got, err := os.ReadFile(res.Path)
	if err != nil || string(got) != string(payload) {
		t.Errorf("saved file mismatch: %q, err=%v", got, err)
	}
	if filepath.Base(res.Path) != "Report.pdf" {
		t.Errorf("unexpected filename: %s", res.Path)
	}

	if _, err := DownloadAttachmentGraph(testGraphConfig(), "m1", "missing.pdf", dir); err == nil || !strings.Contains(err.Error(), "Report.pdf") {
		t.Errorf("expected error listing available attachments, got %v", err)
	}
}
