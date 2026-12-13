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

`v0.7.0` (commit `8954045`, released 2026-09-23). Upstream `main` was 20
unreleased commits ahead on 2026-12-02; none of them add MCP tool annotations.

## Carried patches (on top of v0.7.0)

1. **LID <-> phone identity resolution** (`whatsapp-mcp-server/main.py`,
   `whatsapp.py`). `get_contact_identity()` maps `@lid` and phone JIDs through
   `whatsmeow_lid_map`. Used by `get_contact`, message sender fields
   (`sender_jid`, `sender_lid`, `sender_phone`), chat aliases and contact-name
   resolution. Fixes group messages that reported the group JID as the sender.
   Overlaps with upstream PRs #225, #286, #289 (unreleased); re-check on sync.
2. **Inline-base64 `send_file`**: `media_base64` + `filename` (up to 10 MiB), so
   a client on another machine can send a file without a bridge-local path.
   **Needs a matching Go bridge change** (see "Go bridge" below).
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

### Go bridge (not in this repo yet)

The running bridge binary is a local build of upstream `v0.7.0` with
uncommitted changes (`vcs.modified=true`); its `/api/send` accepts
`media_base64` and `filename` (error strings "Attachment exceeds 10 MiB",
"Provide non-empty media_base64 and a plain filename, or media_path"). The Go
source of that patch was built on 2026-11-27 and **is not stored in this repo**.
Until it is recovered or re-implemented, do not rebuild or replace the bridge
binary from this repo: keep the deployed binary and use the backups on CT 107.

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
