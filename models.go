package main

import (
	"time"
)

// EmailSummary provides lightweight metadata for unread or searched emails.
type EmailSummary struct {
	Account        string    `json:"account"`
	ID             string    `json:"id"`
	From           string    `json:"from"`
	Subject        string    `json:"subject"`
	Date           time.Time `json:"date"`
	Snippet        string    `json:"snippet"`
	MessageID      string    `json:"message_id,omitempty"`
	IsRead         *bool     `json:"is_read,omitempty"`
	HasAttachments *bool     `json:"has_attachments,omitempty"`
}

// SearchFilter defines optional criteria for searching emails.
type SearchFilter struct {
	Query          string
	From           string
	UnreadOnly     bool
	HasAttachments bool
	Since          time.Time
	Before         time.Time
}

// IsEmpty reports whether no search criteria were specified.
func (f SearchFilter) IsEmpty() bool {
	return f.Query == "" && f.From == "" && !f.UnreadOnly && !f.HasAttachments && f.Since.IsZero() && f.Before.IsZero()
}

// DownloadedAttachment describes an attachment saved to disk.
type DownloadedAttachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type,omitempty"`
	Size        int    `json:"size"`
	Path        string `json:"path"`
}

// DraftResult summarizes a newly created draft email.
type DraftResult struct {
	ID     string `json:"id,omitempty"`
	Folder string `json:"folder"`
}

// EmailDetail represents full content and metadata of an email.
type EmailDetail struct {
	Account     string            `json:"account"`
	ID          string            `json:"id"`
	MessageID   string            `json:"message_id"`
	From        string            `json:"from"`
	To          []string          `json:"to"`
	Cc          []string          `json:"cc,omitempty"`
	Subject     string            `json:"subject"`
	Date        time.Time         `json:"date"`
	Body        string            `json:"body"`
	Attachments []string          `json:"attachments,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
}

// AccountStatus provides connection test results.
type AccountStatus struct {
	Name      string `json:"name"`
	Provider  string `json:"provider"`
	Username  string `json:"username"`
	Host      string `json:"host"`
	Enabled   bool   `json:"enabled"`
	Connected bool   `json:"connected"`
	Error     string `json:"error,omitempty"`
}
