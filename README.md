# holdamp

Tray app that sits between Cursor hooks and cliamp. Plays waiting music while the agent works. Stops only the playback it started. Mute it from the tray when you dont want it.

Left click the icon (or the checkbox) to turn it on/off. If cliamp is already playing something, holdamp leaves it alone.

## Commands

```
holdamp            start the tray daemon
holdamp start      Cursor hook: agent started
holdamp stop       Cursor hook: agent finished
holdamp enable
holdamp disable
holdamp toggle
holdamp status
holdamp quit
```

## Build

Needs Go 1.27+ (asdf pin is in `.tool-versions`) and `cliamp` on `PATH`.

```
make install
```

Binary goes to `~/.local/bin/holdamp`. Unit files go to `~/.config/systemd/user/`.

## systemd user services

Two units:

- `cliamp.service` — `cliamp -d`. Wanted by `default.target`. Starts with your user systemd instance.
- `holdamp.service` — the tray. Wants/After `cliamp.service`. Wanted by `graphical-session.target` so it comes up with Plasma (or whatever provides that target).

Units live in `contrib/`. `make install` copies them into place. Or do it by hand:

```
install -Dm755 holdamp ~/.local/bin/holdamp
install -Dm644 contrib/cliamp.service ~/.config/systemd/user/cliamp.service
install -Dm644 contrib/holdamp.service ~/.config/systemd/user/holdamp.service
```

`holdamp.service` runs `%h/.local/bin/holdamp`. `cliamp.service` runs `/usr/bin/cliamp -d`. Change those if yours live somewhere else.

### Enable linger (boot)

Without linger, user units start at login. With linger, `cliamp` is up at boot, before you sit down.

```
loginctl enable-linger $USER
```

### Enable and start

```
systemctl --user daemon-reload
systemctl --user enable --now cliamp.service
systemctl --user enable --now holdamp.service
```

Check:

```
systemctl --user status cliamp.service holdamp.service
holdamp status
cliamp status
```

If you already had a hand-started `cliamp -d` or `holdamp`, stop those first. Two daemons will fight over the sockets.

```
holdamp quit
pkill -x cliamp
```

### Cursor hooks

`~/.cursor/hooks.json`:

```json
{
  "version": 1,
  "hooks": {
    "beforeSubmitPrompt": [{ "command": "holdamp start" }],
    "stop": [{ "command": "holdamp stop" }]
  }
}
```

`start`/`stop` fail open if the daemon is down, so a dead tray will not block the agent.
