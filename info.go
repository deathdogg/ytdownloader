package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
)

type YTDLPInfo struct {
	ExtractorKey  ExtractorKey `json:"extractor_key"`
	Playlist      string       `json:"playlist"`
	PlaylistIndex int          `json:"playlist_index"`
	Title         string       `json:"title"`
	Type          URLType      `json:"_type"`
	Uploader      string       `json:"uploader"`
	UploadDate    string       `json:"upload_date"`
}

func GetYTInfo(ctx context.Context, url string) (YTDLPInfo, error) {
	command := exec.CommandContext(ctx,
		"yt-dlp",
		"-J",
		"--flat-playlist",
		"--no-warnings",
		url,
	)
	command.Stderr = os.Stderr
	output, err := command.Output()
	if err != nil {
		return YTDLPInfo{}, err
	}
	var info YTDLPInfo
	err = json.Unmarshal(output, &info)
	if err != nil {
		return YTDLPInfo{}, err
	}
	return info, nil
}

func (info YTDLPInfo) IsPlaylist() bool {
	return info.Type == UrlPlaylist

}

func (info YTDLPInfo) IsVideo() bool {
	return info.Type == UrlVideo
}
func (info YTDLPInfo) IsChannel() bool {
	return info.Type == UrlChannel
}
