# InfOE Bots

Run every bot feature in one Discord session:

```sh
go run main.go --discord-token-file .secrets/discord-token all
```

Individual features remain available as subcommands:

```sh
go run main.go --discord-token-file .secrets/discord-token ping
go run main.go --discord-token-file .secrets/discord-token urlsanitizer
go run main.go --discord-token-file .secrets/discord-token urlstripper
go run main.go --discord-token-file .secrets/discord-token llmpromoter
go run main.go --discord-token-file .secrets/discord-token messagepreview
```

`mango` is a preserved legacy joke subcommand. It is not included in `all` and
runs only when explicitly invoked:

```sh
go run main.go --discord-token-file .secrets/discord-token mango
```

## URL sanitizer

`urlsanitizer` rewrites social-media links for safer sharing and better embeds:
Instagram reels become `kkinstagram` links, X/Twitter links become `fxtwitter`
links with all query parameters removed (including links already using `fxtwitter`),
Facebook `/share/` links are removed with guidance to post a direct link,
and profile-exposing TikTok links get a warning. Links carrying analytics
parameters also get a tracking-free copy (see below); that part runs on its own as
the `urlstripper` mode.

X/Twitter, FxTwitter, and FixVX status links keep `/photo/N` and `/video/N`
selections attached to the converted link while query parameters are removed.

To leave a message untouched by the URL sanitizer, include `-override` as a
separate word anywhere in its text, for example
`https://instagram.com/reel/ABC123/ -override`. The flag is case-insensitive and
skips all URL sanitizer actions for that message.

Instagram replacements are sent before the original message is deleted, so a
failed send leaves the original intact. If deleting the original fails, the bot
attempts to remove its duplicate replacement. Discord can take time to generate
a preview: the bot checks every 5 seconds, up to six times. If any reel still
lacks an image or video embed after roughly 30 seconds (plus API request time),
the replacement is edited to use clean `instagram.com` links and, when there is
room, a “preview unavailable” notice. Commentary, attribution and the author's ❌ deletion control
are preserved, and the edit does not ping anyone. People can open the originals
even when the embed provider fails; private or removed reels may still be
unavailable on Instagram. The bot checks Discord's media metadata, which cannot
guarantee playback on every client. A failed verification request stops the
check without editing the message, including when it has already been deleted.

### Tracking-free links (no-analytics mode)

When a message contains a link whose query string exists only to attribute the
visit, the bot adds a new message to the same channel with the same link, cleaned:

```text
🧹 <@someone>, here are the same links without tracking parameters:

https://cybernews.com/security/europe-supermarket-refrigerator-hacks/

-# Sent · the original poster can react with :x: to delete this message.
```

Unlike the Instagram and X/Twitter rewrites, this mode never deletes anything. The
original message stays exactly where it was; the bot only adds a reply carrying
the clean links, so nobody has to trust the bot with someone else's post.

Removed parameters are the ones that carry attribution rather than page content:
the `utm_`, `mtm_`, `hsa_`, `mc_`, `sfmc_`, `sg_`, `at_`, `trk_`, `klaviyo_`,
`vero_` and `dcm_` prefixes, plus named click ids and referrer tags such as
`fbclid`, `gclid`, `gbraid`, `wbraid`, `msclkid`, `ttclid`, `igsh`, `epst`,
`_gl`, `si`, `ref` and Reddit's `share_id`. The un-prefixed twins `source`,
`medium`, `campaign`, `term` and `content` are removed only when the same link
already carries a `utm_*` parameter, so sites that use those names for real
content keep working.

Guarantees:

- the triggering message is never deleted, edited, or hidden
- parameters that are not on the tracking list, and any URL fragment, are kept
  verbatim, so `?id=7`, `?q=go+language` and `#section` survive intact
- a link is reposted only if something was actually removed; a link with no
  tracking parameters produces no message at all
- a link that cannot be parsed unambiguously is left alone rather than reposted
  in a mangled form
- several links in one message produce one reply listing each clean link once,
  and only human messages are considered, so bot and webhook posts are not
  echoed back at them
- like the other reposts, the message carries the author's ID in its bot-generated
  header, so only the original poster can `:x:` it away
- nothing the bot posts pings anybody: mentions are switched off on these
  messages, including the ping a reply would otherwise send

Stripping is done locally by parsing the URL; the bot never fetches the link's
destination. When the X/Twitter rewrite does replace a message, any other link in
the same message is cleaned the same way before it is carried into the repost.

### Deleting a repost by reaction

When the bot replaces an Instagram reel or X/Twitter link with a rewritten
version, or adds a tracking-free copy of a link, the replacement message offers
self-service deletion. The bot posts the message and pre-seeds a ❌ reaction so it
can be clicked:

```text
https://fxtwitter.com/someone/status/123
-# Converted link for better embeds from <@someone> who can ❌ to delete.
```

Only the original author can delete their own repost. The author's Discord ID is
carried inside the replacement message itself: converted links put attribution
and deletion instructions together in one small-text line directly below the
content. Tracking-free replies and older reposts carry it in their header.
Authorization uses anchored text comparisons rather than a database lookup, so
it keeps working after a bot restart. Every repost is sent with mentions
unparsed, including the ping that a tracking-free reply would otherwise send.

A reaction deletes a message only when all of the following hold:

- the reaction is the Unicode ❌ emoji, not a similarly named custom server emoji
- the reaction was added by someone other than the bot
- the reacted message was authored by this bot
- the message ends with the converted-link footer naming that same user, or
  matches a legacy repost header and its deletion footer

The attribution is matched at the end of new converted posts and at the start of
older posts, so mentions inside copied user text cannot authorize deletion.
Older footer formats remain supported. Deleting removes only the bot's
replacement message, never the message that prompted it.

## Discord message previews

In `all` or `messagepreview` mode, posting a Discord message link produces a reply
with an embed: the original author's display name and avatar, up to 1,200
characters of text, timestamp, first non-spoiler image attachment, and a link back
to the original. Up to three distinct links are checked per post and combined in
one reply. Bot/webhook posts and links wrapped in `<...>` are ignored. The
triggering message is kept, and mentions in the preview never ping anyone.

Enable **Message Content Intent** under **Bot → Privileged Gateway Intents** in
the Discord Developer Portal. The bot requests this intent for its text features.
It needs **View Channel** and **Read Message History** in the source channel, and
**Send Messages** (or **Send Messages in Threads**) and **Embed Links** where it
replies.

Previews stay within the same server. Links within the current channel work for
any source message the bot can read. Cross-channel previews fetch both channels'
permissions and require matching **View Channel** and **Read Message History**
overrides for `@everyone`, every role (including `@core`), and individual members.
Role IDs are compared, so no role-name configuration is needed. Matching
`@core`-restricted channels work; a moderator-only channel cannot preview into a
channel with different access rules. Sending, reactions, and other unrelated
permissions may differ. Neutral overrides and override ordering are ignored.
This conservative comparison can skip channels with different rules even when
those rules happen to produce the same audience. Both channels must be text or
announcement channels; cross-channel thread links are skipped. Age-restricted
sources are only previewed in another age-restricted channel. Inaccessible or deleted messages are skipped silently.

These are snapshots posted to Discord: later edits, deletions, or permission
changes to the original do not update or remove the preview. Preview content and
author metadata are processed in memory only; no local preview cache is stored.

## Releasing a version

A release is a strict SemVer tag on the default branch. Pushing one is the whole
publish step: the `Publish release` workflow builds the Linux/amd64 binary, its
SHA-256 checksum, and a build-provenance attestation, then opens the matching
GitHub Release, which is what `make deploy` later installs.

After a pull request merges, cut the next release with:

```sh
make release            # patch bump: v0.2.0 -> v0.2.1
make release BUMP=minor # minor bump: v0.2.0 -> v0.3.0
make release BUMP=major # major bump: v0.2.0 -> v1.0.0
```

The version is derived from the newest strict SemVer tag on `origin`, using the
same ordering `make deploy` uses to pick the newest release, so the two cannot
disagree about which version is current. Prerelease tags such as `v1.0.0-rc.1`
contribute their stable core; tags the workflow could never publish (`v1.2`,
`v1.2.3.4`) are ignored rather than bumped. Choose an exact version instead of a
bump with `make release VERSION=v1.2.3`, and set `MESSAGE="..."` to give the
annotated tag a description instead of the bare version.

Before anything is written, the release is checked and shown:

```text
base      v0.2.0
release   v0.3.0 (minor bump)
tagger    <the repository-local git identity>
2 commit(s) since v0.2.0:
  653f851 Add a no-analytics mode that reposts links instead of deleting them (#11)
  10ff9df Frame the repost footer as a deletion option for the original poster (#10)
Tag v0.3.0 and publish it? [y/N]
```

Nothing is published until you answer `y`, and a published release cannot be
quietly undone, so the checks are deliberately strict. The release is refused when
the working tree has uncommitted changes, when HEAD is detached or on any branch
other than the default branch, when HEAD is ahead of or behind `origin/main`, when
the tag already exists locally or on `origin`, when the version does not trail the
newest release, when the tagger identity is not the repository-local one, or when
the newest tag already points at HEAD (nothing was merged since the last release).
`make release` runs `make test` first, because a failing build should never reach
the point of publishing.

Preview a release without touching the repository:

```sh
DRY_RUN=true sh scripts/release.sh minor
```

To release from a non-interactive shell, where the prompt cannot be answered, pass
`ASSUME_YES=yes` once you have confirmed the version yourself. Override `ORIGIN` or
`DEFAULT_BRANCH` to release from a fork or a release branch. `make build-release`
is an alias for `make release`; it publishes by pushing the tag, so no separate
build step exists.

## Binary deployment

Store the Discord token in a local file, not in this repository or directly in
`.env`:

```sh
mkdir -p .secrets
printf '%s' "$DISCORD_TOKEN" > .secrets/discord-token
chmod 600 .secrets/discord-token
cp .env.example .env
```

Set `DISCORD_TOKEN_FILE` in `.env` to the absolute path of that token file.
Then deploy a published SemVer release:

```sh
make deploy
```

With no `VERSION`, deployment discovers the newest strict SemVer release tag on
`origin`, downloads the Linux/amd64 binary and checksum, verifies both the
checksum and embedded version, and asks for confirmation before replacing the
running process. To deploy a known version without the interactive confirmation,
specify it explicitly:

```sh
make deploy VERSION=v1.2.3
```

Deployment requires GitHub CLI (`gh`) authenticated with `gh auth login`.
If the binary and checksum are not published yet, it finds the `Publish release`
workflow for the selected tag and watches it with `gh run watch --exit-status`.
It waits up to one minute for a newly pushed tag's run to appear, then waits for
that run to finish before downloading. A failed or cancelled run stops deployment
with a link to the run. Missing assets after a successful run also stop deployment
after a one-minute grace period.

The deployment installs the binary under `~/.local/bin` and runs it in a detached
`screen` session named `infoe-bots`. Output is written under
`~/.local/state/infoe-bots`. If the replacement exits during startup, the previous
binary is restored and restarted.

### Testing local changes in the running bot

To test the current working tree (including uncommitted changes) in your existing
bot session, without publishing a release:

```sh
make deploy-local
make status
make logs
```

`deploy-local` runs tests and vet, builds a Linux/amd64 binary labelled
`v0.0.0-local`, and uses the same checksum/version checks, installer, and startup
rollback as release deployment. It replaces the running bot using the same token,
log, binary, and screen session settings. A successful startup check only confirms
that the process stayed running for three seconds; verify the feature in Discord.

Restore the published release after testing:

```sh
make deploy VERSION=v0.4.0
```

Rollback replaces the binary and restarts the bot; it does not undo Discord
messages sent while testing or changes to feature preferences. No tag or GitHub
Release is created by `deploy-local`.

Because deployment installs a published tag rather than the tip of the default
branch, work can be merged and released-pending without ever reaching the running
bot. To make that visible, `make deploy` prints a drift warning before installing:

```text
warning: release v0.1.1 is 3 commits behind origin/main
```

The check is advisory: it never blocks or alters a deployment, and it stays silent
when the comparison cannot be made (for example offline, or when the default branch
cannot be determined). It compares against the default branch known to your local
repository, refreshing the tag and branch refs from `origin` on a best-effort
basis first, since `make deploy` otherwise discovers tags with `git ls-remote`
without downloading them. Override the comparison with `ORIGIN` and
`DEFAULT_BRANCH`, or run it directly:

```sh
sh scripts/deploy-drift.sh v0.1.1
```

Check the deployed version and process state, or follow the bot's stdout/stderr:

```sh
make status
make logs
```

Press `Ctrl-C` to stop following logs; this does not stop the bot.

## Privacy and retained data

The bot processes Discord events in memory to provide its configured features.
It does not persist message content, usernames, guild IDs, channel IDs, message
IDs, IP addresses, or raw Discord user IDs locally. Discord message previews copy
the selected text, author display name/avatar, and optional image into a reply
stored by Discord.

DiscordGo's guild, channel, member, and private-channel state caches are disabled;
only the bot's own connection identity is retained by the library. DiscordGo's
internal diagnostic logger is also disabled because upstream diagnostics may
include event payloads or Discord resource identifiers.

Repost deletion works without storage by embedding the author's Discord ID in the
replacement message text sent to Discord as a mention. That identifier lives in
the Discord message itself and is never written to local feature data. Bot
messages are sent with mention parsing disabled, so the bot never pings the
author or the person it replies to.

The only persistent feature data is the LLM-promoter opt-out set. Each entry
contains a feature name and an HMAC pseudonym derived from the Discord user ID
using the locally supplied bot token as the key. The token and raw user ID are
not written to this data file. Token rotation intentionally makes previous
pseudonyms unlinkable. Cooldown timestamps are held in memory only and disappear
when the bot restarts.

Local feature data is stored under `~/.infoe-bots` with directory mode `0700`
and file mode `0600`. On startup, legacy data is migrated in place: raw user IDs
are pseudonymized and historical contact timestamps are discarded.

Operational output contains lifecycle messages and generic Discord operation
categories only. It does not log message content, usernames, user IDs, Discord
API response bodies, or tokens. `make deploy` resets the mode-`0600` operational
log before starting a replacement process.

At runtime, the bot connects only to Discord's gateway and API. Deployment
connects to GitHub to discover and download release assets. Social-media URLs are
rewritten and tracking parameters are stripped locally; the bot does not fetch
their destinations.

Tokens are accepted only through a mode-`0600` file. Passing a token directly on
the command line is intentionally unsupported because command arguments may be
retained in shell history or exposed through process listings.

Releases are published by the tag push described in Releasing a version: the
GitHub-hosted workflow tests the code and publishes the binary and SHA-256
checksum as GitHub Release assets.

Cooldown history stays in memory for six hours and is removed by a cleanup task
that runs every minute, including while the bot is idle. Expired entries are also
removed when recording a new response. Opt-out preferences do not expire, so
cleanup never opts users back into unwanted messages.
