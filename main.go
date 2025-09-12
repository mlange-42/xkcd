package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"

	wallpaper "github.com/sarumaj/go-wallpaper"
)

var apiRequestID = "https://xkcd.com/%d/info.0.json"
var apiRequestToday = "https://xkcd.com/info.0.json"

// Config holds the command-line configuration options.
type Config struct {
	Random    bool
	Wallpaper bool
	Open      bool
}

func main() {
	conf := parseArgs()

	var comic *APIResponse
	var err error

	if conf.Random {
		comic, err = fetchRandom()
	} else {
		comic, err = fetchToday()
	}
	if err != nil {
		fmt.Println("Error fetching comic:", err)
		return
	}

	filePath, err := downloadImage(comic.Img)
	if err != nil {
		fmt.Println("Error downloading image:", err)
		return
	}

	if conf.Open {
		if err = openImage(filePath); err != nil {
			fmt.Println("Error opening image:", err)
		}
	}
	if conf.Wallpaper {
		if err = wallpaper.SetMode(wallpaper.Center); err != nil {
			fmt.Println("Error setting wallpaper mode:", err)
			return
		}
		if err = wallpaper.SetFromFile(filePath); err != nil {
			fmt.Println("Error setting wallpaper:", err)
			return
		}
	}
}

func parseArgs() *Config {
	args := os.Args[1:]
	conf := Config{}

	if sliceContains(args, "r", "random") {
		conf.Random = true
	}

	if sliceContains(args, "t", "today") {
		conf.Random = false
	} else {
		conf.Random = true
	}

	if sliceContains(args, "w", "wallpaper") {
		conf.Wallpaper = true
	}

	if sliceContains(args, "o", "open") {
		conf.Open = true
	}

	if !conf.Wallpaper {
		conf.Open = true
	}

	return &conf
}

func sliceContains(sl []string, short string, long string) bool {
	return slices.ContainsFunc(sl, func(s string) bool {
		lower := strings.ToLower(s)
		return lower == short || lower == long
	})
}

func fetchToday() (*APIResponse, error) {
	return fetchComic()
}

func fetchRandom() (*APIResponse, error) {
	today, err := fetchToday()
	if err != nil {
		log.Fatal(err)
	}
	randID := rand.IntN(today.Num) + 1

	return fetchComic(randID)
}

func fetchComic(num ...int) (*APIResponse, error) {
	var url string
	if len(num) == 0 {
		url = apiRequestToday
	} else {
		url = fmt.Sprintf(apiRequestID, num[0])
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Step 2: Check for HTTP status code
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("Error 404: resource not found")
	} else if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	var data APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

func downloadImage(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download image: status code %d", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp("", "*.png")
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		return "", err
	}

	return tmpFile.Name(), nil
}

func openImage(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	case "linux":
		cmd = exec.Command("xdg-open", path)
	default:
		return fmt.Errorf("unsupported platform")
	}

	return cmd.Start()
}
