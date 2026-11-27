package create

import (
	"net/http"

	"github.com/devbydaniel/announcable/internal/util"
)

// HandleMediaEmbedPreview handles GET /release-notes/media-embed?url=...
// It returns the embed URL for a supported media link as plain text (empty if unsupported),
// so the create/edit form preview uses the same transformation as the widget and release page.
func (h *Handlers) HandleMediaEmbedPreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if _, err := w.Write([]byte(util.TransformMediaLink(r.URL.Query().Get("url")))); err != nil {
		h.deps.Log.Error().Err(err).Msg("Error writing media embed response")
	}
}
