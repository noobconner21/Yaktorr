package core

import (
	"log"
	"sync"

	"github.com/anacrolix/torrent"
)

type TorrentClient struct {
	Client      *torrent.Client
	TorrentMap  map[string]*torrent.Torrent
	MapLock     sync.RWMutex
	DownloadDir string
}

var TClient *TorrentClient

// Initialize the global torrent client

func InitTorrentClient(downloadDir string) error {
	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = downloadDir
	cfg.NoUpload = true
	cfg.DisableIPv6 = true

	c, err := torrent.NewClient(cfg)
	if err != nil {
		return err
	}

	TClient = &TorrentClient{
		Client:      c,
		TorrentMap:  make(map[string]*torrent.Torrent),
		DownloadDir: downloadDir,
	}

	log.Println("Torrent client initialized!..")

	return nil
}

// Add magnet links

func AddMagnet(magnet string) (string, *torrent.Torrent, error) {
	t, err := TClient.Client.AddMagnet(magnet)
	if err != nil {
		return "", nil, err
	}

	hash := t.InfoHash().HexString()

	TClient.MapLock.Lock()
	TClient.TorrentMap[hash] = t
	TClient.MapLock.Unlock()

	// Download once metadata is available to avoid nil info panics.
	go func() {
		<-t.GotInfo()
		t.DownloadAll()
	}()

	return hash, t, nil
}

// Add torrent file

func AddTorrentFile(path string) (string, *torrent.Torrent, error) {
	t, err := TClient.Client.AddTorrentFromFile(path)
	if err != nil {
		return "", nil, err
	}

	hash := t.InfoHash().HexString()

	TClient.MapLock.Lock()
	TClient.TorrentMap[hash] = t
	TClient.MapLock.Unlock()

	// Torrent files already have metadata, but keep consistent async start.
	go func() {
		<-t.GotInfo()
		t.DownloadAll()
	}()

	return hash, t, nil
}

func GetDownloadDir() string {
	if TClient == nil {
		return ""
	}
	return TClient.DownloadDir
}

// Get torrent status

func GetTorrent(hash string) (*torrent.Torrent, bool) {
	TClient.MapLock.RLock()
	defer TClient.MapLock.RUnlock()

	t, exists := TClient.TorrentMap[hash]
	return t, exists

}
