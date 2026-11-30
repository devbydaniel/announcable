package util

import "testing"

func TestTransformMediaLink(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"unsupported", "https://example.com/video/123", ""},

		// YouTube
		{"youtube watch", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube watch extra params", "https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=42s", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube mobile", "https://m.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube short link", "https://youtu.be/dQw4w9WgXcQ?si=abc", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube shorts", "https://www.youtube.com/shorts/dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube embed", "https://www.youtube.com/embed/dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube no scheme", "youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"youtube without id", "https://www.youtube.com/watch", ""},

		// Loom
		{"loom share", "https://www.loom.com/share/abc123", "https://www.loom.com/embed/abc123"},

		// Vimeo
		{"vimeo", "https://vimeo.com/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo unlisted", "https://vimeo.com/76979871/a1b2c3d4e5", "https://player.vimeo.com/video/76979871?h=a1b2c3d4e5"},
		{"vimeo unlisted query hash", "https://vimeo.com/76979871?h=a1b2c3d4e5", "https://player.vimeo.com/video/76979871?h=a1b2c3d4e5"},
		{"vimeo channel", "https://vimeo.com/channels/staffpicks/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo group", "https://vimeo.com/groups/shortfilms/videos/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo showcase", "https://vimeo.com/showcase/1234567/video/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo player", "https://player.vimeo.com/video/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo player hash", "https://player.vimeo.com/video/76979871?h=a1b2c3d4e5&badge=0", "https://player.vimeo.com/video/76979871?h=a1b2c3d4e5"},
		{"vimeo www", "https://www.vimeo.com/76979871", "https://player.vimeo.com/video/76979871"},
		{"vimeo without id", "https://vimeo.com/channels/staffpicks", ""},

		// Supercut
		{"supercut share", "https://supercut.ai/share/ayunis/EhHcezqIWzD4q5JDLv5NJt?embed=full", "https://supercut.ai/embed/ayunis/EhHcezqIWzD4q5JDLv5NJt?embed=full"},
		{"supercut share no param", "https://supercut.ai/share/ayunis/EhHcezqIWzD4q5JDLv5NJt", "https://supercut.ai/embed/ayunis/EhHcezqIWzD4q5JDLv5NJt?embed=full"},
		{"supercut embed", "https://supercut.ai/embed/ayunis/i6h6xYlqOKqyhhQTUgv6NW?embed=full", "https://supercut.ai/embed/ayunis/i6h6xYlqOKqyhhQTUgv6NW?embed=full"},
		{"supercut www", "https://www.supercut.ai/share/ayunis/EhHcezqIWzD4q5JDLv5NJt", "https://supercut.ai/embed/ayunis/EhHcezqIWzD4q5JDLv5NJt?embed=full"},
		{"supercut without id", "https://supercut.ai/share/ayunis", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TransformMediaLink(tt.input); got != tt.want {
				t.Errorf("TransformMediaLink(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
