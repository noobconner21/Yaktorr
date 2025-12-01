package core

import "errors"

var (
	ErrTorrentNotFound   = errors.New("torrent not found")
	ErrMetadataNotReady  = errors.New("torrent metadata not ready")
	ErrZipFailed         = errors.New("failed to create zip file")
	ErrTorrentIncomplete = errors.New("torrent not fully downloaded yet")
)
