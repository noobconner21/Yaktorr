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
go run ./cmd/server
```
Data lands in `internal/storage/torrents` and `internal/storage/zips`.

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
# Add a magnet
curl -X POST http://localhost:8080/api/add-magnet \
  -H "Content-Type: application/json" \
  -d '{"magnet": "magnet:?xt=urn:btih:..."}'

# Upload a .torrent file
curl -X POST http://localhost:8080/api/upload-torrent \
  -F "torrent=@/path/to/file.torrent"

# Check status
curl http://localhost:8080/api/status/<id>

# Download zip (once completed)
curl -L http://localhost:8080/api/download/<id> -o myfile.zip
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
