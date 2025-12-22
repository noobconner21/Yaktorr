package services

import (
	"path/filepath"

	"github.com/noobconner21/yaktorr/internal/core"
)

type TorrentStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Progress  int64  `json:"progress"`
	Peers     int    `json:"peers"`
	Completed bool   `json:"completed"`
}

// Add magnet link
func AddMagnetService(magnet string) (string, error) {
	id, _, err := core.AddMagnet(magnet)
	if err != nil {
		return "", err
	}
	return id, nil
}

// Add torrent file
func AddTorrentFileService(filePath string) (string, error) {
	id, _, err := core.AddTorrentFile(filePath)
	if err != nil {
		return "", err
	}
	return id, nil
}

// Get torrent status
func GetStatusService(id string) (*TorrentStatus, error) {
	t, ok := core.GetTorrent(id)
	if !ok {
		return nil, core.ErrTorrentNotFound
	}

	info := t.Info()
	if info == nil {
		return nil, core.ErrMetadataNotReady
	}

	progress := t.BytesCompleted() * 100 / info.TotalLength()

	status := &TorrentStatus{
		ID:        id,
		Name:      info.Name,
		Progress:  progress,
		Peers:     t.Stats().ActivePeers,
		Completed: t.Seeding(),
	}

	return status, nil
}

// Get the folder path of the downloaded torrent
func GetTorrentDownloadPath(id string) (string, error) {
	t, ok := core.GetTorrent(id)
	if !ok {
		return "", core.ErrTorrentNotFound
	}

	info := t.Info()
	if info == nil {
		return "", core.ErrMetadataNotReady
	}

	// Ensure the torrent finished downloading before allowing download.
	if t.BytesMissing() > 0 {
		return "", core.ErrTorrentIncomplete
	}

	downloadDir := core.GetDownloadDir()
	if downloadDir == "" {
		downloadDir = "internal/storage/torrents"
	}

	path := filepath.Join(downloadDir, info.Name)
	return path, nil
}
