# zcoms-triage

The **triage** component for [zcoms](https://github.com/Zouriel/zcoms). A small,
pure-Go process that periodically reads the owner's unread Telegram (via the core
daemon's IPC socket) and WhatsApp (via the Baileys sidecar), asks an AI agent
which messages matter, DMs the owner a digest, and marks the rest read.

It owns no Telegram session — the core `zcoms` daemon does. This talks to it over
IPC, so it needs no cgo/TDLib.

## Install

```sh
zc install triage      # downloads the prebuilt binary + sets up the service
zc triage 1h           # configure the schedule
```

Manual: drop the release binary at `~/.local/bin/zcoms-triage`, copy
`contrib/zcoms-triage.service` to `~/.config/systemd/user/`, and
`systemctl --user enable --now zcoms-triage`.

Configuration lives in `~/.config/zcoms/agent-settings.json` (`triage` block) and
`agents.json` (`tasks.triage` selects claude/codex).
