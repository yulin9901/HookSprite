# HookSprite

English · [中文](README.md)

HookSprite is a lightweight Windows desktop webhook notifier. It receives HTTP requests from backup jobs, CI/CD pipelines, scheduled tasks, and other automation, then immediately shows a Windows notification, sound alert, and optional desktop character.

The current application version is 1.0.0. The existing application directory and binary names remain Hook Reminder Native for installer compatibility.

## Features

- Create, edit, enable, disable, and delete multiple Hooks.
- Give every Hook its own URL, ID, and token.
- Support success, failed, warning, and info notification states.
- Windows tray notifications and state-specific sounds.
- Custom GIF/PNG desktop character.
- Independent idle, success, failed, and warning animations.
- Drag position, size, opacity, always-on-top, and mouse-through settings.
- Tray background mode and optional Windows startup launch.
- One-click Windows installation, portable mode, and complete uninstall.
- Bearer-token authentication, per-IP rate limiting, and request-size limits.
- No notification history, task results, webhook payloads, or telemetry.

## Installation

If a packaged release is available on GitHub Releases, download the latest Hook-Reminder-Setup-*.exe and run it. You can also build the installer from the source tree:

~~~powershell
.\scripts\build.ps1
~~~

Default locations:

- Application: %LOCALAPPDATA%\Programs\Go Hook Reminder
- Configuration and characters: %APPDATA%\HookReminder

The installer attempts to create a Windows Firewall rule for Private networks. If that fails, local requests still work; remote servers need an inbound TCP 18080 rule.

## Quick start

1. Start HookSprite.
2. Open the configuration page from the tray menu or desktop shortcut.
3. In Hook Management, copy a Hook URL and its token.
4. Send a POST request from the job or server that should trigger the reminder.

PowerShell example:

~~~powershell
$body = @{
  status   = "success"
  title    = "Database backup completed"
  message  = "The backup archive is ready."
  host     = $env:COMPUTERNAME
  duration = "3m 12s"
} | ConvertTo-Json

Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:18080/hook/db-backup" -Headers @{ Authorization = "Bearer YOUR_HOOK_TOKEN" } -ContentType "application/json" -Body $body
~~~

curl example:

~~~bash
curl --fail --show-error \
  -X POST "http://WINDOWS_IP:18080/hook/db-backup" \
  -H "Authorization: Bearer YOUR_HOOK_TOKEN" \
  -H "Content-Type: application/json" \
  --data '{
    "status": "failed",
    "title": "Database backup failed",
    "message": "The backup command exited with code 1.",
    "host": "backup-server-01"
  }'
~~~

An authenticated request queued for immediate display returns 202 Accepted:

~~~json
{
  "ok": true,
  "accepted": true,
  "request_id": "..."
}
~~~

See docs/API.md for request fields, status aliases, response codes, and the unified endpoint.

## Security

The default listener binds to 0.0.0.0:18080 so another machine on the local network can call it. Treat every Hook token as a password:

- Never commit tokens or %APPDATA%\HookReminder\config.json.
- Restrict inbound access to trusted servers on a Private network.
- Do not expose port 18080 directly to the public internet.
- The built-in listener does not terminate TLS. Use a trusted HTTPS reverse proxy when encrypted transport is required.
- Prefer Authorization: Bearer <token> or X-Hook-Token: <token>.
- Query-string tokens are supported only for compatibility and may be logged by intermediaries.

The service limits request bodies to 256 KiB and allows at most 60 requests per source IP per minute.

## Desktop character

In Character Settings, upload a GIF or PNG for each state:

- idle: waiting state
- success: successful task
- failed: failed task
- warning: warning task

GIF files are animated; PNG files are displayed as static images. The default character is a white-haired, blue-eyed catgirl desktop pet with idle breathing, success bounce, failed shake, and warning motion. It uses a frameless transparent window, stays on top by default, and docks near the lower-right corner; when click-through is disabled, dragging has momentum and snaps to screen edges.

The pet uses PetDex-style interactions: left-drag to move, double-click to open the main window, and right-click to cycle through idle, running, waving, waiting, review, jumping, success, warning, and failed states. Unconfigured states fall back to the idle GIF. Custom files are stored below %APPDATA%\HookReminder\characters\custom.

## Development and build

Requirements:

- Windows 10/11 x64.
- Go 1.23 or newer.
- PowerShell 5.1 or newer.

Run tests:

~~~powershell
go test ./internal/core ./internal/webui
~~~

Build the Windows application, portable copy, installer, and uninstaller:

~~~powershell
.\scripts\build.ps1
~~~

Build outputs are placed in build\:

- HookReminder.exe: portable application
- Hook-Reminder-Portable-1.0.0.exe: portable package
- Hook-Reminder-Setup-1.0.0.exe: installer
- Uninstall.exe: uninstaller
- SHA256SUMS.txt: SHA-256 checksums

The build validates the embedded PowerShell desktop helper before running Go tests and compiling. The build\ directory and installer payloads are ignored by Git.

## Project layout

~~~text
cmd/hookreminder/       Windows desktop application entry point
cmd/installer/          Self-contained installer
cmd/uninstaller/        Uninstaller
internal/core/          Configuration, listener, authentication, rate limiting
internal/desktop/       Windows tray and character bridge
internal/webui/         Local configuration UI and API
internal/bundle/        Character assets, sounds, and PowerShell helper
docs/                   HTTP API and UI documentation
samples/                PowerShell and shell integration examples
scripts/                Build scripts
~~~

## Troubleshooting

### The request returns 401

Copy the token again from the Hook editor. Make sure the header is exactly Authorization: Bearer YOUR_HOOK_TOKEN or use X-Hook-Token.

### The request returns 404

Check the exact Hook ID and confirm that the Hook is enabled. Hook IDs are normalized to lowercase letters, numbers, _ and -.

### The request returns 202 but nothing appears

Use the built-in test notification on the Notifications page and confirm that system, sound, and character notifications are enabled. If the installed version is old, reinstall the current package; the desktop helper includes a Windows PowerShell 5.1 encoding compatibility fix.

### A remote server cannot connect

Check the listener state, Windows network profile, and inbound TCP 18080 rule. Test locally with:

~~~text
http://127.0.0.1:18080/healthz
~~~

## Privacy

HookSprite stores only Hook configuration, user-selected character files, and local UI settings. It does not save notification history, task output, webhook payloads, or analytics data.

## Contributing

Bug reports and pull requests are welcome. Include the Windows version, application version, request URL shape without the token, HTTP status code, and reproduction steps. Never include a real Hook token in an issue or pull request.

## License

Released under the MIT License.
