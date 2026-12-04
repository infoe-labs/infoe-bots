package urlsanitizer

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestInstagramMediaReady(t *testing.T) {
	if instagramMediaReady("https://kkinstagram.com/reel/%zz/", &discordgo.Message{}) {
		t.Fatal("malformed URL must not count as ready")
	}
	for _, tt := range []struct {
		name   string
		embeds []*discordgo.MessageEmbed
		want   bool
	}{
		{"no preview", nil, false},
		{"error card", []*discordgo.MessageEmbed{{URL: "https://kkinstagram.com/reel/ABC123/", Title: "Unable to load reel"}}, false},
		{"unrelated media", []*discordgo.MessageEmbed{{URL: "https://example.com/reel/ABC123/", Video: &discordgo.MessageEmbedVideo{URL: "https://example.com/video.mp4"}}}, false},
		{"different reel", []*discordgo.MessageEmbed{{URL: "https://kkinstagram.com/reel/other/", Video: &discordgo.MessageEmbedVideo{URL: "https://example.com/video.mp4"}}}, false},
		{"video", []*discordgo.MessageEmbed{{URL: "https://kkinstagram.com/reel/ABC123/", Video: &discordgo.MessageEmbedVideo{URL: "https://example.com/video.mp4"}}}, true},
		{"image", []*discordgo.MessageEmbed{{URL: "https://www.instagram.com/p/ABC123/", Image: &discordgo.MessageEmbedImage{URL: "https://example.com/image.jpg"}}}, true},
		{"nil embed", []*discordgo.MessageEmbed{nil}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			message := &discordgo.Message{Embeds: tt.embeds}
			if got := instagramMediaReady("watch https://kkinstagram.com/reel/ABC123/", message); got != tt.want {
				t.Fatalf("ready = %v, want %v", got, tt.want)
			}
			if instagramMediaReady("https://kkinstagram.com/reel/ABC123/ https://kkinstagram.com/reel/SECOND/", message) {
				t.Fatal("one preview cannot satisfy multiple reels")
			}
		})
	}
}

func TestVerifyInstagramRepost(t *testing.T) {
	for _, tt := range []struct {
		name                           string
		readyAt, readStatus, wantReads int
		wantEdit                       bool
	}{
		{"delayed embed", 2, 200, 2, false},
		{"embed after old deadline", 4, 200, 4, false},
		{"embed at deadline", 6, 200, 6, false},
		{"timeout restores original", 0, 200, 6, true},
		{"already deleted", 0, 404, 1, false},
		{"read forbidden", 0, 403, 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := discordgo.New("Bot test-token")
			reads, edits := 0, 0
			s.Client = &http.Client{Transport: reactionTransport(func(r *http.Request) (*http.Response, error) {
				status := http.StatusOK
				message := &discordgo.Message{ID: "repost"}
				switch r.Method {
				case http.MethodGet:
					reads++
					status = tt.readStatus
					if reads == tt.readyAt {
						message.Embeds = []*discordgo.MessageEmbed{{URL: "https://kkinstagram.com/reel/ABC123/", Video: &discordgo.MessageEmbedVideo{URL: "https://example.com/video.mp4"}}}
					}
				case http.MethodPatch:
					edits++
					var payload struct {
						Content         string           `json:"content"`
						AllowedMentions *allowedMentions `json:"allowed_mentions"`
					}
					if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
						t.Fatal(err)
					}
					want := "watch https://instagram.com/reel/ABC123/ please\n" + instagramFallbackNotice + convertedLinkNotice("123")
					if payload.Content != want {
						t.Fatalf("fallback = %q, want %q", payload.Content, want)
					}
					requireNoPings(t, &postedMessage{allowedMentions: payload.AllowedMentions})
					if !canDeleteRepost(&discordgo.Message{Author: &discordgo.User{ID: "bot"}, Content: payload.Content}, "bot", "123") {
						t.Fatal("fallback must remain deletable by owner")
					}
				default:
					t.Fatalf("unexpected method: %s", r.Method)
				}
				body, _ := json.Marshal(message)
				return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
			})}
			verifyInstagramRepost(s, "channel", "123", "watch https://kkinstagram.com/reel/ABC123/ please", &discordgo.Message{ID: "repost"}, 0)
			if reads != tt.wantReads || (edits == 1) != tt.wantEdit {
				t.Fatalf("reads = %d, edits = %d", reads, edits)
			}
		})
	}
}

func TestOverrideLeavesMessageUntouched(t *testing.T) {
	for _, content := range []string{
		"https://instagram.com/reel/ABC123/?igsh=tracking -override",
		"-override\nhttps://instagram.com/reel/ABC123/",
		"https://instagram.com/reel/ABC123/ -OVERRIDE",
		"https://x.com/example/status/20 -override",
		"https://example.com/article?utm_source=share -override",
	} {
		t.Run(content, func(t *testing.T) {
			s := testSession(t, &postedMessage{})
			s.Client.Transport = reactionTransport(func(r *http.Request) (*http.Response, error) {
				t.Fatalf("override must not make Discord requests: %s", r.Method)
				return nil, nil
			})
			HandleMessage(s, &discordgo.MessageCreate{Message: &discordgo.Message{
				ID: "original", ChannelID: "channel", Author: &discordgo.User{ID: "123"}, Content: content,
			}})
		})
	}
}

func TestInstagramReplacementFailuresPreserveOriginal(t *testing.T) {
	for _, failSend := range []bool{true, false} {
		t.Run(map[bool]string{true: "send fails", false: "delete fails"}[failSend], func(t *testing.T) {
			posted := &postedMessage{}
			s := testSession(t, posted)
			transport := s.Client.Transport
			cleanedUp := false
			s.Client.Transport = reactionTransport(func(r *http.Request) (*http.Response, error) {
				if (failSend && r.Method == http.MethodPost) || (r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/original")) {
					return &http.Response{StatusCode: 403, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"message":"Missing Permissions","code":50013}`)), Request: r}, nil
				}
				if r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/clean") {
					cleanedUp = true
					return &http.Response{StatusCode: 204, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
				}
				return transport.RoundTrip(r)
			})
			HandleMessage(s, &discordgo.MessageCreate{Message: &discordgo.Message{ID: "original", ChannelID: "channel", Author: &discordgo.User{ID: "123"}, Content: "https://instagram.com/reel/ABC123/?igsh=tracking"}})
			if posted.deleted {
				t.Fatal("original must survive replacement failure")
			}
			if cleanedUp == failSend {
				t.Fatal("only a successfully sent duplicate should be cleaned up")
			}
		})
	}
}
