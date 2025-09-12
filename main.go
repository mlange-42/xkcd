package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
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
	Help      bool
	Random    bool
	Invert    bool
	Wallpaper bool
	Open      bool
}

// APIResponse represents the structure of the JSON response from the XKCD API.
type APIResponse struct {
	Num        int    `json:"num"`
	Year       string `json:"year"`
	Month      string `json:"month"`
	Day        string `json:"day"`
	Img        string `json:"img"`
	Title      string `json:"title"`
	SafeTitle  string `json:"safe_title"`
	Alt        string `json:"alt"`
	Transcript string `json:"transcript"`
	Link       string `json:"link"`
	News       string `json:"news"`
}

func main() {
	conf := parseArgs()

	if conf.Help {
		printHelp()
		return
	}

	var comic *APIResponse
	var comicID int
	var err error

	if conf.Random {
		comic, comicID, err = fetchRandom()
	} else {
		comic, comicID, err = fetchToday()
	}
	if err != nil {
		fmt.Printf("Error fetching comic (ID: %d): %v\n", comicID, err)
		return
	}

	filePath, err := downloadImage(comic.Img, conf.Invert)
	if err != nil {
		fmt.Printf("Error downloading image (ID: %d): %v\n", comicID, err)
		return
	}

	if conf.Open {
		if err = openImage(filePath); err != nil {
			fmt.Printf("Error opening image (ID: %d): %v\n", comicID, err)
		}
	}
	if conf.Wallpaper {
		if err = wallpaper.SetMode(wallpaper.Center); err != nil {
			fmt.Printf("Error setting wallpaper mode (ID: %d): %v\n", comicID, err)
			return
		}
		if err = wallpaper.SetFromFile(filePath); err != nil {
			fmt.Printf("Error setting wallpaper (ID: %d): %v\n", comicID, err)
			return
		}
	}
}

func parseArgs() *Config {
	args := os.Args[1:]
	conf := Config{}

	if sliceContains(args, "h", "help") {
		conf.Help = true
	}

	if sliceContains(args, "-h", "--help") {
		conf.Help = true
	}

	if sliceContains(args, "r", "random") {
		conf.Random = true
	}

	if sliceContains(args, "t", "today") {
		conf.Random = false
	} else {
		conf.Random = true
	}

	if sliceContains(args, "i", "invert") {
		conf.Invert = true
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

func printHelp() {
	helpText := `Usage: xkcd [options]

Leading hyphen (-) or double hyphen (--) of options can be omitted.

Options:
  -h, --help       Show this help message and exit
  -r, --random     Fetch a random comic (default)
  -t, --today      Fetch today's comic
  -i, --invert     Invert the colors of the comic image
  -w, --wallpaper  Set the comic as the desktop wallpaper
  -o, --open       Open the comic image with the default image viewer (default if -w is not set)
	`
	fmt.Print(helpText)
}

func sliceContains(sl []string, short string, long string) bool {
	return slices.ContainsFunc(sl, func(s string) bool {
		lower := strings.ToLower(s)
		return lower == short || lower == long || lower == "-"+short || lower == "--"+long
	})
}

func fetchToday() (*APIResponse, int, error) {
	return fetchComic()
}

func fetchRandom() (*APIResponse, int, error) {
	today, _, err := fetchToday()
	if err != nil {
		log.Fatal(err)
	}
	randID := rand.IntN(today.Num) + 1

	return fetchComic(randID)
}

func fetchComic(num ...int) (*APIResponse, int, error) {
	var url string
	if len(num) == 0 {
		url = apiRequestToday
		num = []int{-1}
	} else {
		url = fmt.Sprintf(apiRequestID, num[0])
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, num[0], err
	}
	defer resp.Body.Close()

	// Step 2: Check for HTTP status code
	if resp.StatusCode == http.StatusNotFound {
		return nil, num[0], fmt.Errorf("Error 404: resource not found")
	} else if resp.StatusCode != http.StatusOK {
		return nil, num[0], fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	var data APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, num[0], err
	}

	return &data, num[0], nil
}

func downloadImage(url string, invert bool) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download image: status code %d", resp.StatusCode)
	}

	img, err := png.Decode(resp.Body)
	if err != nil {
		panic(err)
	}

	if invert {
		img = invertImage(img)
	}

	tmpFile, err := os.CreateTemp("", "*.png")
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	err = png.Encode(tmpFile, img)
	if err != nil {
		return "", err
	}

	return tmpFile.Name(), nil
}

func invertImage(img image.Image) *image.RGBA {
	bounds := img.Bounds()
	inverted := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			inverted.Set(x, y, color.RGBA{
				R: uint8(255 - r>>8),
				G: uint8(255 - g>>8),
				B: uint8(255 - b>>8),
				A: uint8(a >> 8),
			})
		}
	}
	return inverted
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
