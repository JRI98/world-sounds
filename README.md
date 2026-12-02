# World Sounds

Platform where users purchase credits (seconds of airtime) and bid to stream audio clips to everyone listening. Uses [Gel](https://www.geldata.com/) for data and auth, [MinIO](https://min.io/) for media storage, `ffmpeg` for audio/image transcoding, and [Paddle](https://www.paddle.com/) for payments.

## Requirements

- Go `1.27+`
- [Gel](https://www.geldata.com/) server (with `ext::auth` enabled)
- `ffmpeg` available in `PATH` (or `./ffmpeg` in the working directory)
- [MinIO](https://min.io/) with buckets for MP3 and WebP files
- Paddle account & webhook secret for credit purchases

## Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `PORT` | No | HTTP server port (defaults to `3000`) |
| `GEL_DSN` | No | Gel connection DSN (falls back to local project/env config) |
| `GEL_CLIENT_TLS_SECURITY` | No | Gel TLS mode (e.g. `insecure` for local dev without trusted certs) |
| `GEL_AUTH_PUBLIC_BASE_URL` | Yes | Public base URL for Gel Auth UI redirects |
| `GEL_AUTH_PRIVATE_BASE_URL` | Yes | Private/internal base URL for Gel Auth token exchange |
| `S3_PUBLIC_ENDPOINT` | Yes | Public MinIO base URL used in stored media URIs (no trailing slash) |
| `S3_PRIVATE_ENDPOINT` | Yes | MinIO endpoint used by the server for uploads |
| `S3_ACCESS_KEY_ID` | Yes | MinIO access key ID |
| `S3_SECRET_ACCESS_KEY` | Yes | MinIO secret access key |
| `S3_MP3_BUCKET` | Yes | MinIO bucket name for transcoded MP3 audio |
| `S3_WEBP_BUCKET` | Yes | MinIO bucket name for transcoded WebP avatars |
| `PADDLE_WEBHOOK_SECRET_KEY` | Yes | Secret key used to verify `Paddle-Signature` headers |

## Running

### Local

```bash
go run .
```

### Docker

```bash
docker build -t world-sounds .
docker run --rm -p 3000:3000 --env-file .env world-sounds
```

### Tests

```bash
go test ./...
```

## Database

Schema is defined in [dbschema/default.esdl](dbschema/default.esdl).

### Migrations

```bash
gel migration create
gel migrate
```

### Queries

```bash
go install github.com/geldata/gel-go/cmd/edgeql-go@latest
go generate models/models.go
```

## API Endpoints

- `GET /` — Checkout demo page
- **Auth**
  - `GET /api/v1/auth/signin` — Start PKCE sign-in flow
  - `GET /api/v1/auth/callback` — Exchange code for session cookie
- **User (`/api/v1/me`)**
  - `GET /api/v1/me` — Fetch current user
  - `PATCH /api/v1/me` — Update username
  - `PATCH /api/v1/me/image` — Upload and transcode avatar image (`image` form file)
  - `GET /api/v1/me/deposits` — List user deposits
  - `GET /api/v1/me/bids` — List user active bids
  - `GET /api/v1/me/stream` — List user streamed clips
- **Bids**
  - `GET /api/v1/bids/top` — List queued bids ordered by credits/second
  - `POST /api/v1/bids` — Create a bid (`credits` form value, `audio` form file)
  - `DELETE /api/v1/bids/:id` — Cancel a bid and refund its credits
- **Stream**
  - `GET /api/v1/stream/latest` — Fetch latest streamed clips (`offset`, `limit`)
- **Deposits**
  - `POST /api/v1/deposits/webhook` — Paddle webhook receiver
