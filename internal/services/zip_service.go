package services

import (
	"path/filepath"

	"github.com/mholt/archiver/v3"
	"github.com/noobconner21/yaktorr/internal/config"
	"github.com/noobconner21/yaktorr/internal/core"
)

// CreateZipFromFolder zips the downloaded torrent folder
func CreateZipFromFolder(folderPath string, name string) (string, error) {
	zipDir := "internal/storage/zips"
	if cfg := config.Current(); cfg != nil && cfg.ZipStorageDir != "" {
		zipDir = cfg.ZipStorageDir
	}

	zipPath := filepath.Join(zipDir, name+".zip")

	err := archiver.Archive([]string{folderPath}, zipPath)
	if err != nil {
		return "", core.ErrZipFailed
	}

	return zipPath, nil
}
