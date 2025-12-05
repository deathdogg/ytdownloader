package main

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func downloadChannel(ctx context.Context, config YTDLPConfig) {
	uInfo, err := GetYTInfo(ctx, config.Url)
	if err != nil {
		log.Println("Failed to get URL info:", err)
		return
	}
	if uInfo.ExtractorKey != ExtractorYoutubeTab {
		log.Println("Provided URL is not a YouTube channel:", config.Url)
		return
	}
	if !uInfo.IsChannel() {
		log.Println("Provided URL is not a channel:", config.Url)
		return
	}
	outputString := "youtube/%(uploader)s/%(upload_date)s - %(title|untitled)s.%(ext)s"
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
	println("Starting download for channel:", uInfo.Uploader)
	if err := command.Run(); err != nil {
		if ctx.Err() == context.Canceled {
			log.Println("Download canceled for channel:", uInfo.Uploader)
			return
		}
		log.Println(err)
		return
	}

}
