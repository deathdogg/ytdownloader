package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func downloadPlaylist(ctx context.Context, config YTDLPConfig) {
	uInfo, err := GetYTInfo(ctx, config.Url)
	if err != nil {
		log.Println("Failed to get URL info:", err)
		return
	}
	if uInfo.ExtractorKey != ExtractorYoutubeTab {
		log.Println("Provided URL is not a YouTube playlist:", config.Url)
		return
	}
	if !uInfo.IsPlaylist() {
		log.Println("Provided URL is not a playlist:", config.Url)
		return
	}
	outputString := "youtube/%(uploader)s/%(playlist)s/%(playlist_index)s - %(upload_date)s - %(title|untitled)s.%(ext)s"
	config.OutputString = filepath.Join(config.Path, outputString)
	command := exec.CommandContext(ctx, "yt-dlp",
		"--audio-format", "mp3",
		"-x",
		"-N", "16",
		"-o", config.OutputString,
		"-P", "temp:"+config.TempPath,
		"--yes-playlist",
		config.Url)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	println("Starting download for playlist:", uInfo.Playlist)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.Canceled {
			log.Println("Download canceled for playlist:", uInfo.Playlist)
			return
		}
		log.Println(err)
		return
	}
}
