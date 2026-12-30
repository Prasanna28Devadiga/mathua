// Package pages validates and renders optional interactive HTML learning
// pages. Pages are untrusted learner content: validation rejects active
// network and parent-window access, and rendering wraps the page in a
// sandboxed iframe with no same-origin permission.
package pages

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"html"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxHTMLBytes        = 512 << 10
	MaxTitleRunes       = 200
	MaxDescriptionRunes = 1000
	MaxWorkspaceRunes   = 128
)

var (
	ErrInvalid  = errors.New("pages: invalid")
	ErrNotFound = errors.New("pages: not found")
	ErrConflict = errors.New("pages: conflict")
)

// Page is one versioned learner-owned interactive page.
type Page struct {
	ID             string    `json:"id"`
	StudentID      string    `json:"-"`
	WorkspaceID    string    `json:"workspace_id,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description,omitempty"`
	HTML           string    `json:"html,omitempty"`
	Version        int       `json:"version"`
	SHA256         string    `json:"sha256"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// NewID returns a random page identifier.
func NewID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "page_" + time.Now().UTC().Format("150405.000000000")
	}
	return "page_" + hex.EncodeToString(b[:])
}

// Checksum returns the hex SHA-256 digest of s.
func Checksum(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

var unsafePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<\s*script\b[^>]*\bsrc\s*=`),
	regexp.MustCompile(`(?i)<\s*link\b`),
	regexp.MustCompile(`(?i)<\s*iframe\b`),
	regexp.MustCompile(`(?i)<\s*object\b`),
	regexp.MustCompile(`(?i)<\s*embed\b`),
	regexp.MustCompile(`(?i)<\s*base\b`),
	regexp.MustCompile(`(?i)<\s*meta\b[^>]*http-equiv\s*=\s*["']?refresh`),
	regexp.MustCompile(`(?i)<\s*form\b`),
	regexp.MustCompile(`(?i)\b(fetch|XMLHttpRequest|WebSocket|EventSource|RTCPeerConnection|WebTransport)\s*\(`),
	regexp.MustCompile(`(?i)\b(navigator\s*\.\s*sendBeacon|importScripts|postMessage|eval|Function)\s*\(`),
	regexp.MustCompile(`(?i)\bnew\s+(Function|Worker|SharedWorker)\b`),
	regexp.MustCompile(`(?i)\b(document\s*\.\s*cookie|document\s*\.\s*domain)\b`),
	regexp.MustCompile(`(?i)\b(window|self|top|parent|globalThis)\s*\[`),
	regexp.MustCompile(`(?i)\b(window|self|top|parent)\s*\.\s*(top|parent|opener|open|postMessage)\b`),
	regexp.MustCompile(`(?i)\.\s*(top|parent)\s*\.`),
	regexp.MustCompile(`(?i)\b(localStorage|sessionStorage|indexedDB)\b`),
	regexp.MustCompile(`(?i)\b(target\s*=\s*["']?_(top|parent))`),
	regexp.MustCompile(`(?i)(?:src|href|action|poster|data)\s*=\s*["']?\s*(?:https?:)?//`),
	regexp.MustCompile(`(?i)url\s*\(\s*["']?\s*(?:https?:)?//`),
	regexp.MustCompile(`(?i)\bjavascript:`),
	regexp.MustCompile(`(?i)\bdata:text/html`),
	regexp.MustCompile(`(?i)\bdata:image/svg\+xml`),
	regexp.MustCompile(`(?i)\bdata:(?:application|text)/`),
}

// ValidateHTML rejects active content that could reach the network, read
// cookies or navigate the host window. Inline CSS and JavaScript are allowed
// inside the sandboxed frame.
func ValidateHTML(markup string) error {
	if !utf8.ValidString(markup) {
		return ErrInvalid
	}
	trimmed := strings.TrimSpace(markup)
	if trimmed == "" || len(markup) > MaxHTMLBytes {
		return ErrInvalid
	}
	for _, pattern := range unsafePatterns {
		if pattern.MatchString(markup) {
			return ErrInvalid
		}
	}
	return nil
}

// Validate checks page metadata and body.
func Validate(title, description, markup string) (string, string, error) {
	if !utf8.ValidString(title) || !utf8.ValidString(description) {
		return "", "", ErrInvalid
	}
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" || utf8.RuneCountInString(title) > MaxTitleRunes {
		return "", "", ErrInvalid
	}
	if utf8.RuneCountInString(description) > MaxDescriptionRunes {
		return "", "", ErrInvalid
	}
	for _, r := range title + description {
		if r != '\n' && r != '\t' && r < 0x20 {
			return "", "", ErrInvalid
		}
	}
	if err := ValidateHTML(markup); err != nil {
		return "", "", err
	}
	return title, description, nil
}

const innerCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'"

// OuterCSP is sent as a header on the viewer response. A srcdoc iframe
// inherits its parent policy, so the outer policy must allow the sandboxed
// frame's own inline script, data images and data fonts while keeping
// network, frames and form submission blocked. The iframe still has an
// opaque origin because sandbox omits allow-same-origin.
const OuterCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; frame-src 'self'; connect-src 'none'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// RenderDocument returns the outer viewer document. The learner HTML is only
// embedded through srcdoc inside a sandboxed iframe with allow-scripts and
// never allow-same-origin.
func RenderDocument(p *Page) string {
	if p == nil {
		return ""
	}
	inner := `<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="` +
		html.EscapeString(innerCSP) + `"><style>html,body{margin:0;padding:0;background:transparent;color:inherit;font-family:system-ui,sans-serif}@media (prefers-reduced-motion: reduce){*,*::before,*::after{animation-duration:0.01ms !important;animation-iteration-count:1 !important;transition-duration:0.01ms !important;scroll-behavior:auto !important}}</style></head><body>` +
		p.HTML + `</body></html>`
	title := html.EscapeString(p.Title)
	return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + `</title>
<style>html,body{margin:0;height:100%;background:transparent}iframe{display:block;width:100%;height:100vh;border:0}</style>
</head>
<body>
<iframe title="` + title + `" sandbox="allow-scripts" referrerpolicy="no-referrer" srcdoc="` + html.EscapeString(inner) + `"></iframe>
</body>
</html>`
}
