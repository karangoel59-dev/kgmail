package main

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"
)

func TestParseDateFilter(t *testing.T) {
	tm, err := parseDateFilter("2026-12-05")
	if err != nil || tm.Format("2006-01-02") != "2026-12-05" {
		t.Fatalf("parseDateFilter date = %v, %v", tm, err)
	}
	if tm, err := parseDateFilter(""); err != nil || !tm.IsZero() {
		t.Errorf("expected zero time for empty string, got %v, %v", tm, err)
	}
	if _, err := parseDateFilter("not-a-date"); err == nil {
		t.Errorf("expected error for invalid date")
	}
}

func TestBuildIMAPSearchCriteria(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	c := buildIMAPSearchCriteria(SearchFilter{
		Query:      "invoice",
		From:       "billing@example.com",
		UnreadOnly: true,
		Since:      since,
		Before:     before,
	})
	if len(c.Text) != 1 || c.Text[0] != "invoice" {
		t.Errorf("Text = %v", c.Text)
	}
	if c.Header.Get("From") != "billing@example.com" {
		t.Errorf("From = %q", c.Header.Get("From"))
	}
	if len(c.WithoutFlags) != 1 || c.WithoutFlags[0] != imap.SeenFlag {
		t.Errorf("WithoutFlags = %v", c.WithoutFlags)
	}
	if !c.Since.Equal(since) || !c.Before.Equal(before) {
		t.Errorf("Since/Before = %v / %v", c.Since, c.Before)
	}
}

func TestHasAttachment(t *testing.T) {
	if hasAttachment(nil) {
		t.Errorf("nil should be false")
	}
	plain := &imap.BodyStructure{MIMEType: "text", MIMESubType: "plain"}
	if hasAttachment(plain) {
		t.Errorf("plain text should be false")
	}
	nested := &imap.BodyStructure{
		MIMEType: "multipart",
		Parts: []*imap.BodyStructure{
			plain,
			{MIMEType: "application", MIMESubType: "pdf", Disposition: "attachment", DispositionParams: map[string]string{"filename": "inv.pdf"}},
		},
	}
	if !hasAttachment(nested) {
		t.Errorf("expected attachment to be detected")
	}
	named := &imap.BodyStructure{
		MIMEType: "image",
		Params:   map[string]string{"name": "chart.png"},
	}
	if !hasAttachment(named) {
		t.Errorf("expected named non-text part to count as attachment")
	}
}

func TestWriteSummariesMarkdown_Flags(t *testing.T) {
	f := false
	tr := true
	var sb strings.Builder
	writeSummariesMarkdown(&sb, []EmailSummary{
		{ID: "1", From: "a@x.com", Subject: "Hi", Date: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC), IsRead: &f, HasAttachments: &tr},
		{ID: "2", From: "b@x.com", Subject: "Read", Date: time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC), IsRead: &tr, HasAttachments: &f},
	})
	out := sb.String()
	if !strings.Contains(out, "[unread, 📎]") {
		t.Errorf("expected unread + attachment marker:\n%s", out)
	}
	if strings.Contains(out, "**ID: `2`**") && strings.Contains(strings.Split(out, "\n")[3], "[") {
		t.Errorf("read message without attachment should not have markers:\n%s", out)
	}
}
