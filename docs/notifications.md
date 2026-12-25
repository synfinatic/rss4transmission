# Notifications & History

## Overview

RSS4Transmission supports five kinds of push notifications via [ntfy](https://ntfy.sh):

- **Torrent started** — sent by rss4transmission immediately after submitting a torrent to
  Transmission. Includes a **More Info** action button that opens a browser confirmation
  page showing torrent details and live download progress. Confirming pauses the torrent in
  Transmission. The torrent stays in Transmission, so you can resume it later.
- **Torrent found** — sent instead of "Torrent started" for feeds configured with
  `Action: notify` (see [Notify-only feeds](feeds.md#notify-only-feeds)). Includes a **Start
  Download** action button that opens a confirmation page; nothing is submitted to Transmission
  until you confirm there. See [Start Endpoint](#start-endpoint) below.
- **Torrent completed** — sent by `watch`'s periodic poll of Transmission (see
  [Torrent Completed Polling](#torrent-completed-polling) below). The poll renders your
  configured templates and sends the notification to ntfy.
- **Config reloaded** — sent by `watch` whenever it picks up a change to the config file, to its
  own `Ntfy.AlertTopic` (separate from the torrent notifications' `Ntfy.Topic`). Reports whether
  the reload succeeded or failed; on failure, the notification body includes the actual error
  (e.g. a YAML parse error), so a bad edit is visible immediately without tailing logs.
- **Port closed / reopened** — see [Port Notifications](#port-notifications) below.
- **Torrent error** — sent to `Ntfy.AlertTopic` when a matched torrent cannot be submitted to
  Transmission or downloaded. See [Torrent Error Notifications](#torrent-error-notifications).

## ntfy and Notifications Configuration

Add `Ntfy` and `Notifications` blocks to your config file:

```yaml
Ntfy:
  BaseURL:    https://ntfy.sh              # your ntfy server
  Topic:      <your-topic-name>            # ntfy topic to publish to (torrent notifications)
  AlertTopic: <your-alert-topic-name>      # ntfy topic to publish to (config-reload / port alerts)
  Token:      tk_<your-access-token>       # ntfy access token

Notifications:
  HMACSecret: <random-32-byte-hex>                   # generate: openssl rand -hex 32
  BaseURL:    https://rss4transmission.yourdomain.com # externally reachable URL
  TokenTTLH:  24                                     # cancel/start link TTL in hours (default: 24), shared by both

# Only needed to enable the port-open check/alerts when Gluetun is NOT configured
# (with Gluetun configured, the check runs automatically). See Port Notifications below.
PortCheck:
  Enabled: true
```

| Field | Default | Description |
|---|---|---|
| `Ntfy.BaseURL` | — | Base URL of the ntfy server |
| `Ntfy.Topic` | — | ntfy topic to publish to |
| `Ntfy.Token` | — | ntfy access token (`Authorization: Bearer`) |
| `Ntfy.StartedTitle` | `"Torrent Started"` | `text/template` string for the started notification title |
| `Ntfy.StartedBody` | `"{{.Title}}\n{{.Size}}"` | `text/template` string for the started notification body |
| `Ntfy.StartedPriority` | `default` | ntfy priority for started notifications |
| `Ntfy.CompletedTitle` | `"Torrent Complete"` | `text/template` string for the completed notification title |
| `Ntfy.CompletedBody` | `"{{.Title}}\n{{.Dir}}"` | `text/template` string for the completed notification body |
| `Ntfy.CompletedPriority` | `default` | ntfy priority for completed notifications |
| `Ntfy.SeenTitle` | `"Torrent Found"` | `text/template` string for the notify-only "found" notification title (`Action: notify` feeds) |
| `Ntfy.SeenBody` | `"{{.Title}}\n{{.Size}}"` | `text/template` string for the notify-only "found" notification body |
| `Ntfy.SeenPriority` | `default` | ntfy priority for notify-only "found" notifications |
| `Ntfy.AlertTopic` | — | ntfy topic to publish config-reload and port-state notifications to |
| `Ntfy.ConfigReloadedTitle` | `"Config Reloaded"` | `text/template` string for the reload-success notification title |
| `Ntfy.ConfigReloadedBody` | `"{{.ConfigFile}}"` | `text/template` string for the reload-success notification body |
| `Ntfy.ConfigReloadedPriority` | `low` | ntfy priority for reload-success notifications |
| `Ntfy.ConfigFailedTitle` | `"Config Reload FAILED"` | `text/template` string for the reload-failure notification title |
| `Ntfy.ConfigFailedBody` | `"{{.ConfigFile}}\n{{.Error}}"` | `text/template` string for the reload-failure notification body |
| `Ntfy.ConfigFailedPriority` | `high` | ntfy priority for reload-failure notifications |
| `Ntfy.PortClosedTitle` | `"Transmission Port Closed"` | `text/template` string for the port-closed notification title |
| `Ntfy.PortClosedBody` | `"{{.Reason}}"` | `text/template` string for the port-closed notification body |
| `Ntfy.PortClosedPriority` | `high` | ntfy priority for port-closed notifications |
| `Ntfy.PortOpenedTitle` | `"Transmission Port Open"` | `text/template` string for the port-reopened notification title |
| `Ntfy.PortOpenedBody` | `"{{.Reason}}"` | `text/template` string for the port-reopened notification body |
| `Ntfy.PortOpenedPriority` | `default` | ntfy priority for port-reopened notifications |
| `Ntfy.VpnRotatingTitle` | `"VPN Rotating"` | `text/template` string for the rotation-requested notification title |
| `Ntfy.VpnRotatingBody` | `"{{.Reason}}\nExit IP: {{.ExitIP}}"` | `text/template` string for the rotation-requested notification body |
| `Ntfy.VpnRotatingPriority` | `default` | ntfy priority for rotation-requested notifications |
| `Ntfy.VpnRotatedTitle` | `"VPN Rotated"` | `text/template` string for the rotation-complete notification title |
| `Ntfy.VpnRotatedBody` | see [VPN Rotation Notifications](#vpn-rotation-notifications) | `text/template` string for the rotation-complete notification body |
| `Ntfy.VpnRotatedPriority` | `default` | ntfy priority for rotation-complete notifications |
| `Ntfy.TorrentErrorTitle` | `"Torrent Error"` | `text/template` string for the torrent-error notification title |
| `Ntfy.TorrentErrorBody` | `"{{.Title}}\n{{.Error}}"` | `text/template` string for the torrent-error notification body |
| `Ntfy.TorrentErrorPriority` | `high` | ntfy priority for torrent-error notifications |
| `PortCheck.Enabled` | `false` | Enables the periodic port-open check when Gluetun is **not** configured (see [Port Notifications](#port-notifications)) |
| `Notifications.HMACSecret` | — | Secret key for signing cancel/start URLs (HMAC-SHA256) |
| `Notifications.BaseURL` | — | Public base URL of rss4transmission (used in cancel/start links) |
| `Notifications.TokenTTLH` | `24` | Hours before a cancel or start link expires (shared by both) |

Cancel/start links are omitted from notifications when `Notifications.HMACSecret` or
`Notifications.BaseURL` is not configured — the torrent started/found notification is still sent,
just without the action link. Ntfy notifications are entirely disabled when `Ntfy.BaseURL` is not
set. `Ntfy.Topic` and `Ntfy.AlertTopic` gate their respective notification groups independently:
torrent started/found/completed notifications require `Topic`, config-reload, port-state, and
torrent-error notifications require `AlertTopic`, and either can be configured without the other.

> **Breaking renames:** `Ntfy.ConfigTopic` was renamed to `Ntfy.AlertTopic`. If your config sets
> `ConfigTopic`, rename it to `AlertTopic` — it now gates both config-reload and port-state
> notifications together. Separately, the `Cancel` config section was renamed to `Notifications`
> (`Cancel.HMACSecret` → `Notifications.HMACSecret`, etc.) since it's now shared by both the
> `/cancel` and `/start` endpoints.

## Notification Templates

The `StartedTitle`, `StartedBody`, `CompletedTitle`, and `CompletedBody` fields accept
[Go `text/template`](https://pkg.go.dev/text/template) strings. The following context variables
are available:

| Field | Type | Description | Notes |
|---|---|---|---|
| `{{.Title}}` | `string` | Torrent/RSS item title | |
| `{{.FeedName}}` | `string` | Name of the feed | Empty for completions |
| `{{.Dir}}` | `string` | Download directory | Populated for completions |
| `{{.Files}}` | `[]string` | List of file names in the torrent | Empty for completions |
| `{{.Labels}}` | `map[string]string` | Extracted labels (e.g. resolution, language) | Empty for completions |
| `{{.SizeBytes}}` | `int64` | Raw size in bytes | `0` when unknown |
| `{{.Size}}` | `string` | Human-readable size (e.g. `"4.32 GB"`) | `"Unknown"` when size is 0 or unavailable; populated for completions from Transmission's reported size |
| `{{.GUID}}` | `string` | RSS item GUID | Empty for completions |
| `{{.Link}}` | `string` | RSS item URL (web page) | Empty for completions |
| `{{.Published}}` | `*time.Time` | RSS item publication time | May be `nil`; guard with `{{if .Published}}` |
| `{{.TorrentID}}` | `int64` | Transmission torrent ID | `0` for "found" notifications, since nothing has been submitted yet |
| `{{.CancelURL}}` | `string` | Signed cancel link | Empty when cancel is not configured; only populated for started notifications |
| `{{.StartURL}}` | `string` | Signed start link | Empty when start is not configured; only populated for found notifications (`Action: notify` feeds) |

Valid `Priority` values: `min`, `low`, `default`, `high`, `max`.

### Template examples

Show feed name in the started notification title:

```yaml
Ntfy:
  StartedTitle: "{{.FeedName}}: {{.Title}}"
```

Show labels in the body:

```yaml
Ntfy:
  StartedBody: |
    {{.Title}}
    {{.Size}} — {{index .Labels "resolution"}} {{index .Labels "language"}}
```

Conditionally show publication date:

```yaml
Ntfy:
  StartedBody: |
    {{.Title}}
    {{- if .Published}} ({{.Published.Format "2006-01-02"}}){{end}}
    {{.Size}}
```

Use high priority for started notifications and low for completed:

```yaml
Ntfy:
  StartedPriority:   high
  CompletedPriority: low
```

> **Note:** Multiline template bodies in YAML require a block scalar (`|`). In a
> double-quoted YAML string, use `\n` for a literal newline:
> `StartedBody: "{{.Title}}\n{{.Size}}"`.

## Config Reload Notification Context

The `ConfigReloadedTitle`, `ConfigReloadedBody`, `ConfigFailedTitle`, and `ConfigFailedBody`
fields also accept `text/template` strings, but with their own, smaller context — they do **not**
have access to `{{.Title}}`, `{{.Size}}`, or any other torrent-notification field:

| Field | Type | Description |
|---|---|---|
| `{{.ConfigFile}}` | `string` | Path to the config file that was (re)loaded |
| `{{.Error}}` | `string` | Reload error text (e.g. a YAML parse error); empty on success |

Include the parse error in the failure body:

```yaml
Ntfy:
  ConfigFailedBody: |
    Failed to reload {{.ConfigFile}}:
    {{.Error}}
```

## Torrent Error Notifications

When a matched torrent fails, it gets the `error` outcome in the history UI, and an alert goes to
`Ntfy.AlertTopic`. For example, the alert is sent when Transmission refuses the connection, or the
`.torrent` file cannot be fetched.

A failed torrent is not added to the seen cache, so each `watch` tick tries it again. To stop an
alert on every retry, the alert for one GUID is sent at most once per hour.

The `TorrentErrorTitle` and `TorrentErrorBody` templates use this context:

| Field | Type | Description |
|---|---|---|
| `{{.Title}}` | `string` | RSS item title |
| `{{.FeedName}}` | `string` | Name of the feed that matched the item |
| `{{.GUID}}` | `string` | RSS item GUID |
| `{{.Link}}` | `string` | RSS item link |
| `{{.Error}}` | `string` | Error text |

## Port Notifications

`watch` periodically checks whether Transmission's peer port is reachable, on a fixed 5-minute
interval (not configurable). Every check is logged — `debug` when open, `warn` when closed. Two
ntfy alerts can fire, both to `Ntfy.AlertTopic`:

- **Transition alerts** — sent the moment the port's state changes: open → closed sends
  `PortClosedTitle`/`PortClosedBody`, closed → open sends `PortOpenedTitle`/`PortOpenedBody`.
- **Startup alert** — if the port is still closed 60 seconds (fixed, not configurable) after
  `watch` starts, `PortClosedTitle`/`PortClosedBody` is sent once, independent of the transition
  alert above.

The check runs automatically whenever `Gluetun.Host`/`Gluetun.Port` are configured — it's the
same check Gluetun already performs for VPN rotation and peer-port sync, now also logged and
alerted on. Without Gluetun, set `PortCheck.Enabled: true` to opt in to the periodic check on
its own (no rotation/sync, just the open/closed poll, logging, and alerts).

### Port Notification Context

The `PortClosedTitle`, `PortClosedBody`, `PortOpenedTitle`, and `PortOpenedBody` fields also
accept `text/template` strings, with their own small context:

| Field | Type | Description |
|---|---|---|
| `{{.Reason}}` | `string` | Why the alert fired, e.g. `"port closed"`, `"port reopened"`, or `"port not open 60s after startup"` |

## VPN Rotation Notifications

A VPN rotation sends two alerts to `Ntfy.AlertTopic`: one when the rotation is requested, and one
once the tunnel is back up.

### Rotation Requested

Sent using `VpnRotatingTitle`/`VpnRotatingBody` when the `SpeedTest` feature decides the VPN egress
is too slow and asks Gluetun to re-pick a server. See [VPN Speed Testing](speedtest.md) for how
that decision is made.

This alert fires when the rotation is *requested*. The VPN restart itself happens on the port-check
loop's next 5-minute tick, so expect a gap of up to five minutes before the second alert arrives.

| Field | Type | Description |
|---|---|---|
| `{{.Reason}}` | `string` | Why the rotation fired, e.g. `"download 42.1 Mbps below 100.0 Mbps threshold"` |
| `{{.DownloadMbps}}` | `float64` | The measured download throughput that triggered the rotation |
| `{{.ExitIP}}` | `string` | The VPN exit IP being rotated away from, as last reported by Gluetun; empty if it hasn't answered yet |

### Rotation Complete

Sent using `VpnRotatedTitle`/`VpnRotatedBody` once Gluetun reports the tunnel running again.
Unlike the request alert, `{{.ExitIP}}` here is the **new** exit — this is the notification that
tells you what address you actually landed on.

It is sent for *every* rotation, including the time-based `Gluetun.RotateTime` and the
`Gluetun.ClosedPortChecks` rotations, not just speed-triggered ones.

| Field | Type | Description |
|---|---|---|
| `{{.ExitIP}}` | `string` | The new VPN exit IP; empty if Gluetun never reported one |
| `{{.PreviousIP}}` | `string` | The exit IP in use before the rotation; empty if it couldn't be read |
| `{{.SameExit}}` | `bool` | True when the reconnect landed on the same exit, so the rotation changed nothing |

The default body is:

```text
Exit IP: {{if .ExitIP}}{{.ExitIP}}{{else}}unknown{{end}}{{if .PreviousIP}}
Previous: {{.PreviousIP}}{{end}}{{if .SameExit}}
Reconnected to the same exit{{end}}
```

`SameExit` is worth alerting on. With a narrow Gluetun server filter (a single city, say) the
restart can reconnect to the same server, which means the rotation cost you a VPN restart and a
new peer port without improving anything.

Example:

```yaml
Ntfy:
  VpnRotatingTitle:   "VPN Rotating"
  VpnRotatingBody:    "{{printf \"%.1f\" .DownloadMbps}} Mbps on {{.ExitIP}} — {{.Reason}}"
  VpnRotatingPriority: high
  VpnRotatedTitle:    "VPN Rotated"
  VpnRotatedBody:     "Now on {{.ExitIP}}{{if .SameExit}} (unchanged!){{end}}"
  VpnRotatedPriority: default
```

## Cancel Endpoint

The `/cancel` endpoint serves a confirmation page where the user can review torrent details and
live download progress before pausing the torrent in Transmission. Transmission keeps the torrent
and its downloaded data, so the user can resume the download later. The endpoint must be reachable
from the internet so ntfy can open it when the user taps Cancel.

There are two deployment models.

**Model 1 — Traefik (or other reverse proxy)**

Use `--private-listen` to start a single web server and let Traefik route only `/cancel`, `/start`,
and `/healthz` externally:

```bash
rss4transmission watch --config config.yaml --private-listen :8080
```

The [docker-compose.yaml](../docker-compose.yaml) example defaults to this model. Its Traefik
labels route only those paths externally while keeping the history page (`/`) internal.

**Model 2 — Direct port-forward (no reverse proxy)**

Use `--public-listen` to start a separate public-facing listener that serves only `/cancel`,
`/start`, and `/healthz`, keeping the history page on `--private-listen` (internal only):

```bash
rss4transmission watch --config config.yaml \
  --public-listen 0.0.0.0:8080 \
  --private-listen 127.0.0.1:9090
```

Port-forward from your firewall directly to the `--public-listen` port. The history page is
never reachable on that port (requests to `/` return 404). `--private-listen` is optional; omit
it if you don't need the history UI.

In Docker:

```yaml
environment:
  - PUBLIC_LISTEN=0.0.0.0:8080
  - PRIVATE_LISTEN=127.0.0.1:9090  # optional
ports:
  - "8080:8080"
```

When using [docker-compose-gluetun.yaml](../docker-compose-gluetun.yaml), set `PUBLIC_LISTEN`
and uncomment the `ports` block to forward the cancel port from your firewall or NAS.

## Start Endpoint

The `/start` endpoint serves a confirmation page for feeds configured with `Action: notify` (see
[Notify-only feeds](feeds.md#notify-only-feeds)): the user reviews the torrent details and clicks
"Start Download" to submit it to Transmission. It shares deployment, listener, and token
configuration with `/cancel` — everything in [Cancel Endpoint](#cancel-endpoint) above (Traefik
vs. direct port-forward, `Notifications.HMACSecret`/`BaseURL`/`TokenTTLH`) applies equally to
`/start`.

`/start` additionally requires `--history-file`: the link's token only carries a feed name and
GUID, which is resolved to the full torrent details (and re-submitted) via the history record. The
in-memory token → (feed, GUID) mapping lives only for the lifetime of the running `watch` process
— it is not persisted, so a `/start` link stops working across a restart, and `once` (which does
not run a long-lived server) can never serve it. `watch` logs a startup warning for any
`Action: notify` feed if `--history-file` is not provided.

Unlike `/cancel`, confirming `/start` is safely repeatable: `retryHistoryItem` already rejects a
record whose outcome is `dispatched`/`downloaded`, so re-visiting or re-submitting the same link
after a successful start is a no-op rather than a duplicate submission.

## History Web UI

Pass `--history-file` to enable history recording. rss4transmission records the outcome of
every feed item it processes (dispatched, downloaded, notified, skipped, excluded, error).

Pass `--private-listen` to start the web UI. That flag accepts a bare port number (binds to
`127.0.0.1`) or a full `host:port` address (including IPv6 `[::1]:port`).

```bash
# Single private listener (Traefik routes /cancel externally)
rss4transmission watch --config config.yaml \
    --history-file /data/history.json \
    --private-listen 8080

# Split listeners (firewall port-forwards to --public-listen)
rss4transmission watch --config config.yaml \
    --history-file /data/history.json \
    --private-listen 127.0.0.1:9090 \
    --public-listen 0.0.0.0:8080
```

If the history file is empty at startup, rss4transmission logs a warning and starts a new history.
If the file is damaged, rss4transmission first renames it to
`<history-file>.corrupt-<timestamp>`. You can delete that copy when you do not need it.

The history page is titled **Torrents** in the UI and shows each item's feed name, title,
publication date, outcome, and extracted labels. Records are pruned on the same schedule as the
seen cache (`SeenCacheDays`). When `SpeedTest` is enabled it carries a nav bar linking the
**VPN Speed** (`/speedtest`) and **Rotations** (`/rotations`) pages; see
[VPN Speed Testing](speedtest.md#viewing-results). The nav bar also links the
[Transmission page](#transmission-page) and, when the respective ntfy topic is configured, the
[Notifications and Alerts pages](#notifications-and-alerts-pages).

When multiple sibling feeds share one RSS URL — for example, separate feeds for different
categories of content that all happen to be published through the same feed URL — the same item
produces one history record per sibling. These are collapsed into a single expandable group
instead of a wall of near-duplicate rows. The visible parent row is chosen by, in order: a record
that actually engaged with the item beats one whose `Groups` never matched at all; among those,
the more informative outcome wins; remaining ties prefer whichever sibling's own extracted labels
actually satisfy its own `Groups.Require` constraints (see
[Feeds & Labels](feeds.md#label-based-feed-configuration)) — this matters because siblings that
share an `Extractor` can extract identical-looking labels for an item that isn't actually theirs,
so only a label value that satisfies a feed's own `Require` counts as evidence. Any remaining tie
breaks alphabetically by feed name.

Rows with outcome `notified`, `skipped`, `excluded`, or `error` show a **Torrent** button when a
`.torrent` URL was captured for that item, letting you manually re-submit it to Transmission
without waiting for the feed to re-offer it. Clicking it re-fetches the `.torrent` fresh, submits
it exactly like an automatic dispatch, and sends the normal "torrent started" ntfy notification
(including a working Cancel link) on success. The button requires the item's feed to still be
present in the config — it's hidden or fails with an error otherwise — and disappears once an
item is successfully torrented. The action lives at `POST /torrent`, served only alongside the
history page (`--private-listen`); it is never reachable on `--public-listen`.

Every row also shows a **Forget** button, which removes that item's `(feed, guid)` pair from
both the seen cache and the history page. Use it to retest a config change — for example after
loosening a `Group.Require` or fixing an `Exclude` regex — without hand-editing `cache.json`.
Unlike Torrent, Forget is available for every outcome, including `dispatched`, since you may
deliberately want to allow a re-download. On success the row disappears from the history page;
the change is persisted to `cache.json` and `history.json` on the next scheduled run. The action
lives at `POST /forget`, served only alongside the history page (`--private-listen`); it is never
reachable on `--public-listen`.

In Docker:

```yaml
environment:
  - HISTORY_FILE=/config/history.json
  - PRIVATE_LISTEN=8080             # binds to 127.0.0.1:8080
  - PUBLIC_LISTEN=0.0.0.0:8080     # optional; enables split-listener mode
```

## Transmission Page

The **Transmission** page (`/transmission`) shows the Transmission web client inside a frame, so
the nav bar covers both tools. The page is on by default. Set `Transmission.WebUI: false` to
remove the page, the nav item, and the proxy below. With the page off, `/transmission` falls
through to the torrents page, the same as any other unknown path.

The frame does not load Transmission directly. It loads `/transmission/`, a reverse proxy on the
private listener that forwards every path and method to the `Transmission.Host`,
`Transmission.Port` and `Transmission.HTTPS` you already configured. The proxy solves three
problems:

- The browser often cannot reach Transmission. In the Gluetun compose, `Transmission.Host` is
  `gluetun`, a name that resolves inside the Docker network only. rss4transmission resolves it
  instead.
- Transmission asks for Basic auth. The proxy attaches `Transmission.Username` and
  `Transmission.Password`, so no login prompt appears in the frame.
- A `X-Frame-Options` or CSP `frame-ancestors` response header would blank the frame. The proxy
  removes both. All other CSP directives pass through.

**Do not expose `--private-listen` to an untrusted network.** The proxy gives its caller full
control of Transmission, with your credentials attached. This is the same trust level the private
listener already needs for `POST /torrent` and `POST /forget`. The proxy is never registered on
`--public-listen`.

`Transmission.Path` is not used by the proxy, because the proxy forwards the request path
unchanged. If you set a custom `Path`, Transmission already sits behind a proxy of your own. Set
`WebUI: false` and use that proxy.

## Notifications and Alerts Pages

The **Notifications** page (`/notifications`) and **Alerts** page (`/alerts`) each show the ntfy
web page for one topic inside a frame, next to the Transmission page in the nav bar. Notifications
frames `Ntfy.Topic` (torrent started/completed/found); Alerts frames `Ntfy.AlertTopic`
(config-reload and port-state alerts). The two pages are gated independently: each is on only
when `Ntfy.BaseURL` and that page's own topic are both set, so you can enable one without the
other.

Unlike the Transmission page, there is no reverse proxy here. The frame loads
`{Ntfy.BaseURL}/{Topic}` (or `{Ntfy.BaseURL}/{AlertTopic}`) directly from the browser. A proxy
would not work the way it does for Transmission: ntfy's web app serves its static assets from the
domain root, so proxying it under a path prefix would break those asset URLs, and proxying the
whole domain would collide with rss4transmission's own routes. This works because `Ntfy.BaseURL`
is already the externally reachable server your ntfy client subscribes to.

Because there is no proxy, the browser talks to the ntfy server directly: it must be reachable
from wherever you view the page, and it must not send `X-Frame-Options` or a CSP
`frame-ancestors` directive that blocks framing, or the frame stays blank.

## Routes Overview

| Route | `--private-listen` (single) | `--private-listen` (split) | `--public-listen` (split) |
|---|---|---|---|
| `/` (torrents page) | ✓ (requires `--history-file`) | ✓ (requires `--history-file`) | — |
| `/torrent` | ✓ (requires `--history-file`) | ✓ (requires `--history-file`) | — |
| `/forget` | ✓ (requires `--history-file`) | ✓ (requires `--history-file`) | — |
| `/transmission` (page) | ✓ (requires `WebUI`) | ✓ (requires `WebUI`) | — |
| `/transmission/` (proxy) | ✓ (requires `WebUI`) | ✓ (requires `WebUI`) | — |
| `/notifications` | ✓ (requires `Ntfy.BaseURL` + `Ntfy.Topic`) | ✓ (requires `Ntfy.BaseURL` + `Ntfy.Topic`) | — |
| `/alerts` | ✓ (requires `Ntfy.BaseURL` + `Ntfy.AlertTopic`) | ✓ (requires `Ntfy.BaseURL` + `Ntfy.AlertTopic`) | — |
| `/cancel` | ✓ | — | ✓ |
| `/start` | ✓ (requires `--history-file`) | — | ✓ (requires `--history-file`) |
| `/healthz` | ✓ | ✓ | ✓ |

## Torrent Completed Polling

`watch` polls Transmission on its own to find torrents that finished downloading, instead of
relying on a script hook installed inside the Transmission container. On each poll, it checks
how many bytes remain to download for every torrent. A torrent that reaches zero bytes
remaining since the last poll triggers a "Torrent completed" ntfy notification, rendered from
your configured `CompletedTitle`, `CompletedBody`, and `CompletedPriority` templates.

A torrent already finished the first time `watch` sees it does not trigger a notification: only
an observed transition counts, matching the port-open check's rule for its own first check.

Set the poll interval with `TorrentComplete.PollInterval` in your config file:

```yaml
TorrentComplete:
  PollInterval: 30s   # default; accepts duration strings like "1m", "90s"
```

`TorrentComplete.PollInterval` is live-reloadable: editing it and saving the config file changes
the poll cadence without a restart, the same way `SpeedTest.Interval` does.

## Per-Feed Opt-Out

Set `NoNotify: true` on any feed to suppress ntfy notifications for that feed only. This is
useful when you want global ntfy enabled but need to silence a high-volume or low-priority feed.
