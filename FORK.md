# Nafania/whatsapp-mcp: fork notes

This is a personal fork of [verygoodplugins/whatsapp-mcp](https://github.com/verygoodplugins/whatsapp-mcp)
used by Ivan's self-hosted messaging MCP host (Proxmox CT 107 `messaging-mcp`,
unit `whatsapp-mcp@ivan`). It exists only to carry a few patches until upstream
ships equivalents. **It is meant to be temporary.**

## Branches

* `main`: mirror of upstream `main` (do not commit here).
* `nafania/main`: the deployed branch. Upstream tag `v0.7.0` plus the carried
  patches below. This is the fork's default branch.

## Upstream base

`v0.7.0` (commit `8954045`, released 2026-09-23). Checked again on 2026-12-23:
no newer release; upstream `main` is still the same 20 unreleased commits ahead
(newest 2026-11-14), none add MCP tool annotations. Upstream `main` still pins
whatsmeow `v0.0.0-20260917111002`, which WhatsApp rejects with 405 since
2026-12-21, so the fork carries a newer whatsmeow (patch 5).

## Carried patches (on top of v0.7.0)

1. **LID <-> phone identity resolution** (`whatsapp-mcp-server/main.py`,
   `whatsapp.py`). `get_contact_identity()` maps `@lid` and phone JIDs through
   `whatsmeow_lid_map`. Used by `get_contact`, message sender fields
   (`sender_jid`, `sender_lid`, `sender_phone`), chat aliases and contact-name
   resolution. Fixes group messages that reported the group JID as the sender.
   Overlaps with upstream PRs #225, #286, #289 (unreleased); re-check on sync.
2. **Inline-base64 `send_file`**: `media_base64` + `filename` (up to 10 MiB), so
   a client on another machine can send a file without a bridge-local path.
   The matching Go bridge change is patch 5.
3. **`readOnlyHint: true` annotations** on read-only tools: search_contacts,
   get_contact, list_messages, list_chats, get_chat, get_direct_chat_by_contact,
   get_contact_chats, get_last_interaction, get_message_context, view_media,
   transcribe_audio. Not annotated: download_media (writes a local file) and the
   write tools send_message, send_reaction, send_file, send_audio_message,
   mark_messages_read.
4. **Signed media download URLs** (backport of upstream PR
   [#312](https://github.com/verygoodplugins/whatsapp-mcp/pull/312), commit
   `cdcdfd6`, unmerged upstream as of 2026-12-13). With
   `WHATSAPP_MEDIA_BASE_URL` set, `download_media` also returns `url`: an
   HMAC-signed link (per-process key, 1 h TTL, dies on restart) served by the
   server's own HTTP transport at `/media/<store-relative path>`. Lets remote
   clients fetch original documents (PDF etc.). Fork-only addition on top:
   `media_links.install_log_redaction()` replaces the `sig=` value with
   `REDACTED` in `uvicorn.access`/`uvicorn.error` logs, so the journal never
   holds a usable link. Drop the backport when upstream releases #312 (keep the
   log redaction unless upstream adds an equivalent).

5. **Go bridge: inline-base64 `/api/send` and whatsmeow update**
   (`whatsapp-bridge/inline_media.go`, `main.go`, `go.mod`, `go.sum`).
   `/api/send` accepts `media_base64` + `filename` (data: URI prefix allowed,
   10 MiB limit, plain filename only, not together with `media_path`) and
   writes the file to a private temp dir that is removed after the send.
   Error strings: "Attachment exceeds 10 MiB", "Invalid media_base64",
   "Provide non-empty media_base64 and a plain filename, or media_path".
   whatsmeow is bumped to `v0.0.0-20261222190848-64f7de68a738` because the v0.7.0 pin gets
   405 from WhatsApp. Re-implemented on 2026-12-23: the original 2026-11-27
   patch was never committed and was lost when the bridge was rebuilt from
   this repo. **Always build the deployed bridge from this branch.**

### Go bridge build

```sh
cd whatsapp-bridge
docker run --rm -v "$PWD":/src -w /src golang:1.26-trixie \
  sh -c 'go test ./... && CGO_ENABLED=1 go build -buildvcs=false -o whatsapp-bridge .'
```

Deploy: copy the binary to `/opt/messaging-mcp/whatsapp-v0.7.0-local/whatsapp-bridge`
on CT 107 (keep the previous one as `whatsapp-bridge.bak-<date>`), restart only
`whatsapp-bridge@ivan`, then check `send_file` with `media_base64` on a private chat.

## Deployment (CT 107)

* Checkout: `/opt/messaging-mcp/whatsapp-mcp-fork` (clone of this fork, branch
  `nafania/main`).
* `whatsapp-mcp@ivan` runs `/opt/messaging-mcp/whatsapp/bin/python
  /usr/local/libexec/messaging-whatsapp-http.py` with
  `PYTHONPATH=/opt/messaging-mcp/whatsapp-mcp-fork/whatsapp-mcp-server`
  (systemd drop-in `20-local-version.conf`). The venv holds only dependencies.
* `whatsapp-bridge@ivan` runs the separate patched binary
  `/opt/messaging-mcp/whatsapp-v0.7.0-local/whatsapp-bridge`.
* Update: `git pull --ff-only` in the checkout, then
  `systemctl restart whatsapp-mcp@ivan` (the bridge keeps the WhatsApp session;
  do not restart it for Python-only changes).

## Syncing with upstream (do this regularly)

```sh
git remote add upstream https://github.com/verygoodplugins/whatsapp-mcp.git   # once
git fetch upstream --tags
git checkout main && git merge --ff-only upstream/main && git push origin main
git checkout nafania/main
git rebase vX.Y.Z      # newest upstream tag you want to base on
# resolve conflicts, run the tests in whatsapp-mcp-server/tests, then:
git push --force-with-lease origin nafania/main
```

Then update the "Upstream base" section here and redeploy as above.

## Drop the fork when

Upstream releases a version whose `tools/list` returns `annotations.readOnlyHint`
for the read-only tools **and** covers (or we no longer need) the LID, inline
base64 and signed media URL patches. Then switch CT 107 back to upstream and archive this fork.
