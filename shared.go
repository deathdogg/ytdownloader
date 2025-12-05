package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
)

type YTDLPConfig struct {
	AudioPath    string
	OutputString string
	Path         string
	TempPath     string
	Url          string
	VideoPath    string
}

func NewConfig(p string, url string) (YTDLPConfig, error) {
	if p == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Println(err)
			return YTDLPConfig{}, err
		}
		p = filepath.Join(homeDir, "Downloads", "yt-dlp")
	}
	p = filepath.Clean(p)
	tempP := filepath.Join(os.TempDir(), "yt-dlp")
	return YTDLPConfig{
		AudioPath: filepath.Join(p, "audio"),
		Path:      p,
		TempPath:  tempP,
		Url:       url,
		VideoPath: filepath.Join(p, "video"),
	}, nil
}

type Job struct {
	id     int
	cancel context.CancelFunc
	ctx    context.Context
	url    string
}
