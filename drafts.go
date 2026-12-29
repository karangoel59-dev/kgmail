package main

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
)

// findIMAPDraftsFolder locates the account's Drafts mailbox using the RFC 6154 \Drafts
// attribute first, then common mailbox names.
func findIMAPDraftsFolder(c *client.Client) (string, error) {
	mailboxes := make(chan *imap.MailboxInfo, 50)
	done := make(chan error, 1)
	go func() {
		done <- c.List("", "*", mailboxes)
	}()

	var fallback string
	var specialUse string
	for m := range mailboxes {
		for _, attr := range m.Attributes {
			if strings.EqualFold(attr, imap.DraftsAttr) {
				specialUse = m.Name
			}
		}
		lower := strings.ToLower(m.Name)
		if lower == "drafts" {
			fallback = m.Name
		} else if fallback == "" && lower == "[gmail]/drafts" {
			fallback = m.Name
		}
	}
	if err := <-done; err != nil {
		return "", fmt.Errorf("failed to list mailboxes: %w", err)
	}
	if specialUse != "" {
		return specialUse, nil
	}
	if fallback != "" {
		return fallback, nil
	}
	return "", fmt.Errorf("no Drafts folder found on this IMAP server")
}

// CreateDraft saves msg as a draft without sending it (via IMAP APPEND or Microsoft Graph).
func CreateDraft(cfg AccountConfig, msg OutgoingEmail) (*DraftResult, error) {
	if cfg.IsGraph() {
		return CreateDraftGraph(cfg, msg)
	}

	from := cfg.Username
	if !strings.Contains(from, "@") && cfg.SMTPUser != "" {
		from = cfg.SMTPUser
	}
	data, _, err := buildMessage(from, msg)
	if err != nil {
		return nil, err
	}

	c, err := DialIMAP(cfg, 30*time.Second)
	if err != nil {
		return nil, err
	}
	defer c.Logout()

	folder, err := findIMAPDraftsFolder(c)
	if err != nil {
		return nil, err
	}

	flags := []string{imap.DraftFlag, imap.SeenFlag}
	if err := c.Append(folder, flags, time.Now(), bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("failed to save draft in %s: %w", folder, err)
	}
	return &DraftResult{Folder: folder}, nil
}
