# Yaktorr
-------
Cloud torrent downloader (Go + Gin). Add torrents by magnet or file, watch progress, and grab the finished zip. Served at `http://localhost:8080`.

**Highlights**
- Magnet or `.torrent` upload to start downloads.
- Progress polling (name, percent, peers, completion).
- Zip download of completed torrents.
- Simple docs page at `/docs`.

**Stack**
- Go + Gin (`github.com/gin-gonic/gin`)
- Torrent engine (`github.com/anacrolix/torrent`)
- Zip creation (`github.com/mholt/archiver/v3`)

**Quickstart**
```bash
cd Yaktorr
cp .env.example .env   # fill Supabase values from Settings → API
go run ./cmd/server
```
`cmd/server` automatically loads `.env` (via `godotenv`) when present, so local runs just need the file. In containers/production set real env vars yourself.
Data lands in `internal/storage/torrents` and `internal/storage/zips`.

### Supabase-authenticated API
All `/api/*` routes now require a Supabase access token issued by GoTrue. The backend verifies
the token using `SUPABASE_JWT_SECRET` (Settings → Auth → JWT). Typical flow:

1. Create/sign in the user from your client via Supabase SDK.
2. Grab `session.access_token`.
3. Call the backend with `Authorization: Bearer <access_token>`.

Required env vars (see `.env.example`):

| Variable | Description |
| --- | --- |
| `SERVER_ADDRESS` | Bind address, defaults to `:8080`. |
| `TORRENT_STORAGE_DIR` | Where torrent data is downloaded. |
| `ZIP_STORAGE_DIR` | Where completed zips are written. |
| `SUPABASE_URL` | Project URL from Supabase settings. |
| `SUPABASE_AUDIENCE` | Expected audience claim (default `authenticated`). |
| `SUPABASE_ANON_KEY` | Public anon key (optional, for future Supabase REST calls). |
| `SUPABASE_SERVICE_ROLE_KEY` | Service role key (optional, backend-only actions). |
| `SUPABASE_JWT_SECRET` | JWT secret used to verify tokens (required). |

> ⚠️ Keep your real Supabase keys in `.env`, never in version control. Regenerate any leaked keys via Supabase dashboard.

### Auth helper endpoints
If you prefer all Supabase traffic to flow through the backend, Yaktorr proxies the core auth calls:

| Method | Path | Description |
| --- | --- | --- |
| POST | `/auth/register` | Creates a user via Supabase `/auth/v1/signup` and returns the Supabase response. |
| POST | `/auth/login` | Performs password login via `/auth/v1/token?grant_type=password` and returns tokens/sessions. |

Payload:

```json
{
  "email": "user@example.com",
  "password": "super-secret"
}
```

Both endpoints simply forward the Supabase JSON body/status, so you get the same session + refresh tokens you would via the Supabase client SDKs.

*Optional database integration*: create a `torrents` table in Supabase Postgres and gate it with RLS
policies so each user can list only their own, then call Supabase REST from the handlers to persist.

**API** (base: `http://localhost:8080/api`)
| Method | Path | Description |
| --- | --- | --- |
| POST | `/add-magnet` | Start download from a magnet link. |
| POST | `/upload-torrent` | Upload a `.torrent` file. |
| GET | `/status/:id` | Check progress and peers for a torrent ID. |
| GET | `/download/:id` | Download a zip of the completed torrent. |
Docs: `http://localhost:8080/docs`

**Examples**
```bash
ACCESS_TOKEN="$(supabase auth --json | jq -r '.access_token')"

# Add a magnet
curl -X POST http://localhost:8080/api/add-magnet \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${ACCESS_TOKEN}" \
  -d '{"magnet": "magnet:?xt=urn:btih:..."}'

# Upload a .torrent file
curl -X POST http://localhost:8080/api/upload-torrent \
  -H "Authorization: Bearer ${ACCESS_TOKEN}" \
  -F "torrent=@/path/to/file.torrent"

# Check status
curl -H "Authorization: Bearer ${ACCESS_TOKEN}" http://localhost:8080/api/status/<id>

# Download zip (once completed)
curl -H "Authorization: Bearer ${ACCESS_TOKEN}" -L http://localhost:8080/api/download/<id> -o myfile.zip
```

**Notes**
- IPv6 tracker announces are disabled to avoid “network is unreachable” warnings on hosts without IPv6.
- Downloads are allowed only after the torrent finishes; otherwise you get `torrent not fully downloaded yet`.
- For production, set `GIN_MODE=release`.

**Development**
```bash
cd backend
GOCACHE=$(pwd)/.cache go test ./...
```

— built with love by ShayC
