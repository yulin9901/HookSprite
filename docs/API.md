# Hook Reminder Native HTTP API

The webhook listener uses the configured listener host and port. The default is `0.0.0.0:18080`.

## Endpoints

### Hook-specific endpoint

```http
POST /hook/{hook_id}
```

The Hook ID is part of the URL. Example: `/hook/db-backup`.

### Unified endpoint

```http
POST /api/hook
```

The request body must include `hook_id` when using the unified endpoint.

### Health check

```http
GET /healthz
```

The health endpoint does not require a Hook token. It returns the number of currently enabled Hooks and is intended for local or trusted-network monitoring.

## Authentication

Recommended:

```http
Authorization: Bearer <hook-token>
```

Also supported:

```http
X-Hook-Token: <hook-token>
```

For compatibility, a `token` query parameter is accepted. Avoid it in production because URLs can be logged by proxies, shells, and monitoring tools.

## Request body

Content type must be `application/json`.

```json
{
  "hook_id": "db-backup",
  "status": "success",
  "title": "Database backup completed",
  "message": "The backup archive is ready.",
  "detail": "Optional fallback message",
  "host": "backup-server-01",
  "duration": "3m 12s"
}
```

| Field | Required | Description |
| --- | --- | --- |
| `hook_id` | Unified endpoint only | Hook ID configured in the UI. |
| `status` | No | `success`, `failed`, `warning`, or `info`; omitted/unknown values become `info`. Common aliases such as `ok`, `done`, `error`, and `warn` are accepted. |
| `title` | No | Notification title; maximum 120 Unicode characters. |
| `message` | No | Notification message; maximum 2,000 Unicode characters. If empty, `detail` is used. |
| `detail` | No | Fallback message when `message` is empty. |
| `host` | No | Source host displayed with the notification; maximum 255 Unicode characters. |
| `duration` | No | Job duration. It may be a string, number, or another JSON scalar; maximum 100 characters after conversion. |

The maximum request body size is 256 KiB. The server does not persist the request or notification after processing it.

## Successful response

```http
HTTP/1.1 202 Accepted
Content-Type: application/json
```

```json
{
  "ok": true,
  "accepted": true,
  "request_id": "random-request-id"
}
```

## Error responses

All errors use JSON with `ok: false` and a human-readable `error` field.

| Status | Meaning |
| --- | --- |
| `400` | Invalid JSON. |
| `401` | Missing or invalid Hook token. |
| `404` | Hook does not exist or is disabled. |
| `405` | HTTP method is not `POST` for a Hook endpoint. |
| `413` | Request body exceeds 256 KiB. |
| `429` | Source IP exceeded 60 requests per minute. |

## Health response

```json
{
  "ok": true,
  "service": "hook-reminder",
  "hooks": 2
}
```

## Example: shell notification

```bash
curl --fail --show-error \
  -X POST "http://127.0.0.1:18080/hook/db-backup" \
  -H "Authorization: Bearer ${HOOK_TOKEN}" \
  -H "Content-Type: application/json" \
  --data '{"status":"success","title":"Backup complete","message":"Archive created"}'
```

## Network security

Tokens are credentials. Restrict TCP port `18080` to trusted clients, do not expose the listener directly to the public internet, and use an HTTPS reverse proxy when encrypted transport is required. The built-in listener does not provide TLS.
