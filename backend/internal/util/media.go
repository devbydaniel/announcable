package util

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	digitsRe     = regexp.MustCompile(`^[0-9]+$`)
	vimeoHashRe  = regexp.MustCompile(`^[0-9a-zA-Z]+$`)
	youtubeIDRe  = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)
	supercutIDRe = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)
	youtubeHosts = map[string]bool{"youtube.com": true, "m.youtube.com": true, "youtube-nocookie.com": true}
)

// TransformMediaLink converts a YouTube, Loom, Vimeo or Supercut share URL into its corresponding embed URL.
// Returns an empty string if the link is not a supported provider.
func TransformMediaLink(mediaLink string) string {
	mediaLink = strings.TrimSpace(mediaLink)
	if mediaLink == "" {
		return ""
	}
	if !strings.Contains(mediaLink, "://") {
		mediaLink = "https://" + mediaLink
	}

	u, err := url.Parse(mediaLink)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	segments := pathSegments(u.Path)

	switch {
	case youtubeHosts[host]:
		return youtubeEmbed(youtubeID(u, segments))
	case host == "youtu.be":
		if len(segments) > 0 {
			return youtubeEmbed(segments[0])
		}
		return ""
	case host == "loom.com":
		return strings.Replace(mediaLink, "share", "embed", 1)
	case host == "vimeo.com" || host == "player.vimeo.com":
		return vimeoEmbed(u, segments)
	case host == "supercut.ai":
		return supercutEmbed(u, segments)
	}

	return ""
}

func pathSegments(path string) []string {
	var segments []string
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			segments = append(segments, s)
		}
	}
	return segments
}

// youtubeID extracts the video ID from youtube.com/watch?v=ID, /embed/ID, /shorts/ID and /live/ID.
func youtubeID(u *url.URL, segments []string) string {
	if v := u.Query().Get("v"); v != "" {
		return v
	}
	if len(segments) >= 2 {
		switch segments[0] {
		case "embed", "shorts", "live", "v":
			return segments[1]
		}
	}
	return ""
}

func youtubeEmbed(id string) string {
	if !youtubeIDRe.MatchString(id) {
		return ""
	}
	return "https://www.youtube.com/embed/" + id
}

// vimeoEmbed supports:
//   - vimeo.com/ID and vimeo.com/ID/HASH (unlisted)
//   - vimeo.com/channels/NAME/ID, vimeo.com/groups/NAME/videos/ID
//   - vimeo.com/showcase/SID/video/ID, vimeo.com/album/AID/video/ID
//   - player.vimeo.com/video/ID?h=HASH
func vimeoEmbed(u *url.URL, segments []string) string {
	id, hash := "", u.Query().Get("h")

	for i, s := range segments {
		if !digitsRe.MatchString(s) {
			continue
		}
		// The video ID is either the first segment or follows "video"/"videos";
		// for other paths (e.g. channels/NAME/ID) fall back to the last numeric segment.
		if i == 0 || segments[i-1] == "video" || segments[i-1] == "videos" {
			id = s
			if hash == "" && i+1 < len(segments) {
				hash = segments[i+1]
			}
			break
		}
		id = s
	}

	if id == "" {
		return ""
	}
	embed := "https://player.vimeo.com/video/" + id
	if hash != "" && vimeoHashRe.MatchString(hash) {
		embed += "?h=" + hash
	}
	return embed
}

// supercutEmbed supports supercut.ai/share/WORKSPACE/ID and supercut.ai/embed/WORKSPACE/ID.
// The embed query parameter is kept if present and defaults to "full".
func supercutEmbed(u *url.URL, segments []string) string {
	if len(segments) != 3 || (segments[0] != "share" && segments[0] != "embed") {
		return ""
	}
	workspace, id := segments[1], segments[2]
	if !supercutIDRe.MatchString(workspace) || !supercutIDRe.MatchString(id) {
		return ""
	}
	mode := u.Query().Get("embed")
	if !supercutIDRe.MatchString(mode) {
		mode = "full"
	}
	return "https://supercut.ai/embed/" + workspace + "/" + id + "?embed=" + mode
}
