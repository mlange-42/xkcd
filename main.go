package main

import (
	"fmt"
	_ "image/jpeg"
	"os"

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

	file, err := download(cli, comic.Img)
	if err != nil {
		fmt.Printf("Unable to download comic: %v\n", err)
		return
	}

	if cli.Show {
		if err = openImage(file); err != nil {
			fmt.Printf("Error opening image (ID: %d): %v\n", comicID, err)
		}
	}
	if cli.Wallpaper {
		if err = wallpaper.SetMode(wallpaper.Center); err != nil {
			fmt.Printf("Error setting wallpaper mode (ID: %d): %v\n", comicID, err)
			return
		}
		if err = wallpaper.SetFromFile(file); err != nil {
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

func download(cli *cli, url string) (string, error) {
	tmpFile, err := os.CreateTemp("", "*.png")
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	downloader := downloader{
		URL:       url,
		Scale:     cli.Scale,
		MaxWidth:  cli.MaxWidth,
		MaxHeight: cli.MaxHeight,
		Invert:    cli.Invert,
		Target:    tmpFile,
	}

	if err = downloader.Download(); err != nil {
		return "", err
	}

	return tmpFile.Name(), nil
}
