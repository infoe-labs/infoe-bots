package urlsanitizer

import (
	"net/url"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

var instagramFallbackNotice = smallText("Instagram preview unavailable. Open the original link above to view the reel.")

// instagramMediaReady requires media for each reel, so unrelated previews and
// provider error cards cannot make a failed conversion look successful.
func instagramMediaReady(content string, message *discordgo.Message) bool {
	if message == nil {
		return false
	}
	links := instagramReelRegex.FindAllString(strings.ReplaceAll(content, "https://kkinstagram.com/", "https://instagram.com/"), -1)
	for _, link := range links {
		parsed, err := url.Parse(link)
		if err != nil {
			return false
		}
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) != 2 {
			return false
		}
		found := false
		for _, embed := range message.Embeds {
			if embed == nil {
				continue
			}
			embedURL, err := url.Parse(embed.URL)
			if err != nil || (embedURL.Hostname() != "kkinstagram.com" && embedURL.Hostname() != "instagram.com" && embedURL.Hostname() != "www.instagram.com") {
				continue
			}
			embedParts := strings.Split(strings.Trim(embedURL.Path, "/"), "/")
			if len(embedParts) == 2 && embedParts[1] == parts[1] &&
				((embed.Video != nil && embed.Video.URL != "") || (embed.Image != nil && embed.Image.URL != "")) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return len(links) > 0
}

// Discord unfurls links asynchronously. Check for up to three intervals, then
// replace the proxy links with clean originals rather than removing the content.
// A read error stops verification: it may mean the author already deleted it.
func verifyInstagramRepost(s *discordgo.Session, channelID, userID, content string, message *discordgo.Message, interval time.Duration) {
	for attempt := 0; attempt < 3; attempt++ {
		if instagramMediaReady(content, message) {
			return
		}
		time.Sleep(interval)
		var err error
		message, err = s.ChannelMessage(channelID, message.ID)
		if err != nil {
			return
		}
	}
	if instagramMediaReady(content, message) {
		return
	}
	fallback := strings.ReplaceAll(strings.TrimRight(content, "\r\n"), "https://kkinstagram.com/", "https://instagram.com/")
	// Near Discord's message limit, prioritize preserving the links and author
	// over adding a notice that could cause the entire edit to be rejected.
	if len(fallback)+len("\n"+instagramFallbackNotice)+len(convertedLinkNotice(userID)) <= 2000 {
		fallback += "\n" + instagramFallbackNotice
	}
	fallback += convertedLinkNotice(userID)
	s.ChannelMessageEditComplex(&discordgo.MessageEdit{
		ID: message.ID, Channel: channelID, Content: &fallback, AllowedMentions: noPings,
	})
}
