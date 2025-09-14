package main

import (
	"encoding/json"
	"fmt"
	_ "image/jpeg"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/alecthomas/kong"
	"github.com/sarumaj/go-wallpaper"
)

var apiRequestID = "https://xkcd.com/%d/info.0.json"
var apiRequestToday = "https://xkcd.com/info.0.json"

type cli struct {
	Today     bool `help:"Fetch today's comic." short:"t" xor:"source"`
	Yesterday bool `help:"Fetch yesterday's comic." short:"y" xor:"source"`
	Random    bool `help:"Fetch a random comic (default if -t, -y and -c are not set)." short:"r" xor:"source"`
	Comic     int  `help:"Fetch a specific comic by ID." short:"c" xor:"source"`
	Show      bool `help:"Show with the default viewer (default if -w is not set)." short:"s"`
	Wallpaper bool `help:"Set the comic as the desktop wallpaper." short:"w"`
	Invert    bool `help:"Invert the colors of the comic image." short:"i"`
	Scale     int  `help:"Scale factor for the image in percent." short:"S" default:"100"`
	MaxWidth  int  `help:"Maximum width of the image in pixels." short:"W" default:"0"`
	MaxHeight int  `help:"Maximum height of the image in pixels." short:"H" default:"0"`
}

// apiResponse represents the structure of the JSON response from the XKCD API.
type apiResponse struct {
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
	cli := parseArgs()

	var comic *apiResponse
	var comicID int
	var err error

	if cli.Comic != 0 {
		comic, comicID, err = fetchComic(cli.Comic)
	} else if cli.Today {
		comic, comicID, err = fetchToday()
	} else if cli.Yesterday {
		comic, comicID, err = fetchYesterday()
	} else {
		comic, comicID, err = fetchRandom()
	}
	if err != nil {
		fmt.Printf("Error fetching comic (ID: %d): %v\n", comicID, err)
		return
	}
	fmt.Printf("Fetched comic #%d: %s\n", comicID, comic.Title)

	tmpFile, err := os.CreateTemp("", "*.png")
	if err != nil {
		fmt.Printf("Unable to create tempfile: %v\n", err)
		return
	}
	defer tmpFile.Close()

	downloader := downloader{
		URL:       comic.Img,
		Scale:     cli.Scale,
		MaxWidth:  cli.MaxWidth,
		MaxHeight: cli.MaxHeight,
		Invert:    cli.Invert,
		Target:    tmpFile,
	}

	if err = downloader.Download(); err != nil {
		fmt.Printf("Error downloading image (ID: %d): %v\n", comicID, err)
		return
	}

	if cli.Show {
		if err = openImage(tmpFile.Name()); err != nil {
			fmt.Printf("Error opening image (ID: %d): %v\n", comicID, err)
		}
	}
	if cli.Wallpaper {
		if err = wallpaper.SetMode(wallpaper.Center); err != nil {
			fmt.Printf("Error setting wallpaper mode (ID: %d): %v\n", comicID, err)
			return
		}
		if err = wallpaper.SetFromFile(tmpFile.Name()); err != nil {
			fmt.Printf("Error setting wallpaper (ID: %d): %v\n", comicID, err)
			return
		}
	}
}

func parseArgs() *cli {
	var cli cli
	_ = kong.Parse(&cli,
		kong.Name("xkcd"),
		kong.Description(`xkcd viewer and wallpaper changer.
Fetches comics from the xkcd webcomic series and either opens them with the default image viewer or sets them as the desktop wallpaper.

Recommended command to add to system startup:

xkcd --wallpaper --today --invert -s 150 -W 1600 -H 900`),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
			Summary: true,
		}))

	if !cli.Show && !cli.Wallpaper {
		cli.Show = true
	}
	if !cli.Today && !cli.Random && cli.Comic == 0 {
		cli.Random = true
	}

	return &cli
}

func fetchToday() (*apiResponse, int, error) {
	return fetchComic()
}

func fetchYesterday() (*apiResponse, int, error) {
	today, _, err := fetchToday()
	if err != nil {
		log.Fatal(err)
	}

	return fetchComic(today.Num - 1)
}

func fetchRandom() (*apiResponse, int, error) {
	today, _, err := fetchToday()
	if err != nil {
		log.Fatal(err)
	}
	randID := rand.IntN(today.Num) + 1

	return fetchComic(randID)
}

func fetchComic(num ...int) (*apiResponse, int, error) {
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

	if resp.StatusCode == http.StatusNotFound {
		return nil, num[0], fmt.Errorf("error 404: resource not found")
	} else if resp.StatusCode != http.StatusOK {
		return nil, num[0], fmt.Errorf("HTTP request failed with status code %d", resp.StatusCode)
	}

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, num[0], err
	}

	return &data, data.Num, nil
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
