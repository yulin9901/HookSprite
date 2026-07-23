# Security policy

## Scope

Hook Reminder Native is a local Windows webhook listener. It authenticates each Hook with an independent token, limits request size and rate, and does not persist webhook payloads or notification history.

## Safe deployment

- Treat Hook tokens as passwords and rotate them after accidental disclosure.
- Keep TCP port `18080` limited to trusted private-network clients.
- Do not publish the listener directly to the public internet.
- Use an HTTPS reverse proxy when webhook traffic must cross an untrusted network.
- Never include `%APPDATA%\HookReminder\config.json` or real tokens in bug reports, logs, or commits.

## Reporting a vulnerability

Please report security issues privately to the repository maintainer. Include the affected version, reproduction steps, impact, and a minimal proof of concept. Do not open a public issue for an undisclosed vulnerability.
