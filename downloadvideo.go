package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func dv(ctx context.Context, config YTDLPConfig) {
	uInfo, err := GetYTInfo(ctx, config.Url)
	if err != nil {
		log.Println("Failed to get URL info:", err)
		return
	}
	if !uInfo.IsVideo() {
		log.Println("Provided URL is not a video:", config.Url)
		return
	}
	outputString := "%(extractor_key|unknown site)s/%(title|untitled)s.%(ext)s"
	config.OutputString = filepath.Join(config.Path, outputString)
	command := exec.CommandContext(ctx, "yt-dlp",
		"--audio-format", "mp3",
		"-x",
		"-N", "16",
		"-o", config.OutputString,
		"-P", "temp:"+config.TempPath,
		config.Url,
	)
	command.Stdout = nil
	command.Stderr = os.Stderr
	println("Starting download for url :", config.Url)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.Canceled {
			log.Println("Download canceled: ", uInfo.Title)
			return
		}
		log.Println(err)
		return
	}
}
