package main

type CMDKey string

const (
	CANCEL              CMDKey = "cancel"
	DOWNLOAD_CHANNEL_YT CMDKey = "dlc"
	DOWNLOADPLAYLIST    CMDKey = "dlp"
	DOWNLOAD_VIDEO      CMDKey = "dlv"
	DOWNLOAD_VIDEO_YT   CMDKey = "dl"
	EXIT                CMDKey = "exit"
	QUIT                CMDKey = "quit"
	STATUS              CMDKey = "status"
)

func isCMD(s string) (CMDKey, bool) {
	switch CMDKey(s) {
	case DOWNLOAD_VIDEO, DOWNLOAD_VIDEO_YT, DOWNLOAD_CHANNEL_YT, QUIT, EXIT, STATUS, CANCEL, DOWNLOADPLAYLIST:
		return CMDKey(s), true
	default:
		return "", false
	}
}
func listCommands() map[CMDKey]string {
	return map[CMDKey]string{
		DOWNLOAD_VIDEO_YT:   "Download a video from YouTube",
		DOWNLOAD_CHANNEL_YT: "Download a YouTube channel",
		DOWNLOADPLAYLIST:    "Download a playlist from a supported site",
		DOWNLOAD_VIDEO:      "Download a video from a supported site",
		STATUS:              "Show active downloads",
		CANCEL:              "Cancel an active download",
		EXIT:                "Exit the application",
		QUIT:                "Quit the application",
	}
}

type ExtractorKey string

const (
	ExtractorYouTube    ExtractorKey = "Youtube"
	ExtractorYoutubeTab ExtractorKey = "YoutubeTab"
)

type URLType string

const (
	UrlVideo    URLType = "video"
	UrlPlaylist URLType = "playlist"
	UrlChannel  URLType = "playlist"
)
