package types

import (
	"strings"
	"unicode/utf8"
)

const (
	MessageMimeType     = "application/vnd.boeingbot.chat.message+json"
	HistoryMimeType     = "application/vnd.boeingbot.chat.history+json"
	ToolResultMimeType  = "application/vnd.boeingbot.tool.result+json"
	ErrorMimeType       = "application/vnd.boeingbot.error+json"
	AgentMimeType       = "application/vnd.boeingbot.agent+json"
	SessionMimeType     = "application/vnd.boeingbot.session+json"
	ElicitationMimeType = "application/vnd.boeingbot.elicitation+json"
	MetaBoeingbot         = "ai.boeingbot"

	MessageURI     = "chat://message/%s"
	HistoryURI     = "chat://history"
	ProgressURI    = "chat://progress"
	ElicitationURI = "chat://elicitation"
)

var (
	ImageMimeTypes = map[string]struct{}{
		"image/png":  {},
		"image/jpeg": {},
		"image/webp": {},
	}
	TextMimeTypes = map[string]struct{}{
		"text/plain":             {},
		"text/markdown":          {},
		"text/html":              {},
		"text/csv":               {},
		"application/json":       {},
		"application/xml":        {},
		"application/javascript": {},
		"image/svg+xml":          {},
	}
	PDFMimeTypes = map[string]struct{}{
		"application/pdf": {},
	}
)

// ResourceContentUseBlob reports whether file bytes should be sent in MCP ResourceContent.blob
// (base64) rather than ResourceContent.text (UTF-8 string). Binary formats such as Office
// documents must use blob; interpreting them as Go strings corrupts the payload.
func ResourceContentUseBlob(mimeType string, content []byte) bool {
	if strings.HasPrefix(mimeType, "text/") {
		return false
	}
	if _, ok := TextMimeTypes[mimeType]; ok {
		return false
	}
	if _, ok := ImageMimeTypes[mimeType]; ok {
		return true
	}
	if _, ok := PDFMimeTypes[mimeType]; ok {
		return true
	}
	// OOXML (docx, xlsx, pptx, templates, etc.) is always binary (ZIP package).
	if strings.HasPrefix(mimeType, "application/vnd.openxmlformats") {
		return true
	}
	if mimeType == "application/zip" {
		return true
	}
	if strings.HasPrefix(mimeType, "audio/") || strings.HasPrefix(mimeType, "video/") || strings.HasPrefix(mimeType, "font/") {
		return true
	}
	// Other image/* (e.g. gif) — SVG is listed in TextMimeTypes above.
	if strings.HasPrefix(mimeType, "image/") {
		return true
	}
	if mimeType == "application/octet-stream" || mimeType == "" {
		return !utf8.ValidString(string(content))
	}
	if strings.HasPrefix(mimeType, "application/") {
		return !utf8.ValidString(string(content))
	}
	return true
}
