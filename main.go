package main

import (
	"bufio"
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func main() {
	jobMu := sync.RWMutex{}
	var activeDownloads int
	const maxDownloads = 3
	downloadLimiter := make(chan struct{}, maxDownloads)
	ctx, cancelFunc := context.WithCancel(context.Background())
	defer cancelFunc()
	activeJobs := sync.Map{}
	wg := sync.WaitGroup{}
	scanner := bufio.NewScanner(os.Stdin)
	functions := map[CMDKey]func(ctx context.Context, config YTDLPConfig){
		DOWNLOAD_CHANNEL_YT: downloadChannel,
		DOWNLOADPLAYLIST:    downloadPlaylist,
		DOWNLOAD_VIDEO:      dv,
		DOWNLOAD_VIDEO_YT:   dvyt,
		STATUS: func(_ context.Context, _ YTDLPConfig) {
			var jobs []Job
			activeJobs.Range(func(key, value any) bool {
				job := value.(Job)
				jobs = append(jobs, job)
				return true
			})
			slices.SortStableFunc(jobs, func(a, b Job) int {
				return a.id - b.id
			})
			if len(jobs) == 0 {
				println("No active downloads")
				return
			}
			println("Active downloads:")
			for _, job := range jobs {
				println("ID: ", job.id, ",\nURL: ", job.url)
			}
		},
		CANCEL: func(ctx context.Context, _ YTDLPConfig) {
			jobMu.RLock()
			if activeDownloads == 0 {
				println("No active downloads to cancel")
				jobMu.RUnlock()
				return
			}
			jobMu.RUnlock()
			println("Enter job ID to cancel:")
			if !scanner.Scan() {
				println("Failed to read job ID")
				return
			}
			jobIdString := scanner.Text()
			jobIdString = strings.TrimSpace(jobIdString)
			jobId, err := strconv.Atoi(jobIdString)
			if err != nil {
				println("Invalid job ID:", err.Error())
				return
			}
			if f, found := activeJobs.Load(jobId); found {
				job := f.(Job)
				job.cancel()
				println("Canceled job ID:", jobId)
			} else {
				println("Job ID not found:", jobId)
			}
		},
	}
	for {
		println("Enter command:")
		if !scanner.Scan() {
			break
		}
		commandString := scanner.Text()
		command, ok := isCMD(commandString)
		if !ok {
			println("Invalid command")
			println("Valid commands are:")
			for k, v := range listCommands() {
				println(" -", k, ":", v)
			}
			continue
		}
		{
			if command == QUIT || command == EXIT {
				if activeDownloads > 0 {
					println("There are active downloads. Continue? (yes/no)")
					if !scanner.Scan() {
						break
					}
					response := scanner.Text()
					if response != "yes" && response != "YES" {
						println("Quit canceled.")
						continue
					} else {
						println("Canceling all active downloads...")
						break
					}
				}
				println("Exiting application.")
				break
			}
			if command == STATUS {
				functions[command](ctx, YTDLPConfig{})
				continue
			}
			if command == CANCEL {
				functions[command](ctx, YTDLPConfig{})
				continue
			}
		}
		println("Enter url:")
		if !scanner.Scan() {
			break
		}
		url := scanner.Text()
		if url == "" {
			println("URL cannot be empty")
			continue
		}
		println("Enter path (Optional):")
		if !scanner.Scan() {
			break
		}
		path := scanner.Text()
		config, err := NewConfig(path, url)
		if err != nil {
			println("Unable to open home directory", err.Error())
			continue
		}
		_, err = os.Stat(config.Path)
		if err != nil {
			println("Path does not exist:", config.Path)
			println("Would you like to create? (y/n):")
			if !scanner.Scan() {
				break
			}
			response := scanner.Text()
			if response != "y" && response != "Y" {
				println("Path creation declined. Skipping command.")
				continue
			}
			err = os.MkdirAll(config.Path, os.ModePerm)
			if err != nil {
				println("Failed to create path:", err.Error())
				continue
			}
			println("Path created:", config.Path)
		}
		println("Path set to ", config.Path)
		wg.Add(1)
		go func(ctx context.Context, cmd CMDKey, config YTDLPConfig) {
			println("Waiting for download slot...")
			downloadLimiter <- struct{}{}
			var job Job
			job.ctx, job.cancel = context.WithCancel(ctx)
			job.id = 0
			for {
				if _, exists := activeJobs.Load(job.id); !exists {
					break
				}
				job.id = job.id + 1
			}
			jobMu.Lock()
			activeDownloads++
			jobMu.Unlock()
			job.url = config.Url
			activeJobs.Store(job.id, job)
			defer wg.Done()
			defer func() {
				<-downloadLimiter
				jobMu.Lock()
				activeDownloads--
				jobMu.Unlock()
				activeJobs.Delete(job.id)
				job.cancel()
			}()
			println("starting download for job id :", job.id, " url :", job.url)
			functions[cmd](job.ctx, config)
			println("Download finished for job id", job.id, "-", job.url)
		}(ctx, command, config)
	}
	wg.Wait()
	if err := scanner.Err(); err != nil {
		println("Error reading input:", err.Error())
		os.Exit(1)
	}
}
