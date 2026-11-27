package create

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/devbydaniel/announcable/internal/handler/shared"
	"github.com/rs/zerolog"
)

func TestHandleMediaEmbedPreview(t *testing.T) {
	log := zerolog.Nop()
	h := New(&shared.Dependencies{Log: &log})

	tests := []struct {
		link string
		want string
	}{
		{"https://vimeo.com/76979871/a1b2c3d4e5", "https://player.vimeo.com/video/76979871?h=a1b2c3d4e5"},
		{"https://youtu.be/dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"https://example.com", ""},
		{"", ""},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/release-notes/media-embed?url="+url.QueryEscape(tt.link), nil)
		rec := httptest.NewRecorder()
		h.HandleMediaEmbedPreview(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("%q: status = %d, want 200", tt.link, rec.Code)
		}
		if got := rec.Body.String(); got != tt.want {
			t.Errorf("%q: body = %q, want %q", tt.link, got, tt.want)
		}
	}
}
