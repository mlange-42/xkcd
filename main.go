package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"runtime"

	"github.com/alecthomas/kong"
	"github.com/sarumaj/go-wallpaper"
	"golang.org/x/image/draw"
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

	filePath, err := downloadImage(comic.Img, cli)
	if err != nil {
		fmt.Printf("Error downloading image (ID: %d): %v\n", comicID, err)
		return
	}

	if cli.Show {
		if err = openImage(filePath); err != nil {
			fmt.Printf("Error opening image (ID: %d): %v\n", comicID, err)
		}
	}
	if cli.Wallpaper {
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

func downloadImage(url string, cli *cli) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download image: status code %d", resp.StatusCode)
	}

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		panic(err)
	}

	scale := cli.Scale
	newHeight := img.Bounds().Dy() * scale / 100
	if newHeight > cli.MaxHeight && cli.MaxHeight > 0 {
		scale = cli.MaxHeight * 100 / img.Bounds().Dy()
	}
	newWidth := img.Bounds().Dx() * scale / 100
	if newWidth > cli.MaxWidth && cli.MaxWidth > 0 {
		scale = cli.MaxWidth * 100 / img.Bounds().Dx()
	}

	if scale != 100 {
		newWidth := img.Bounds().Dx() * scale / 100
		newHeight := img.Bounds().Dy() * scale / 100
		newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
		draw.CatmullRom.Scale(newImg, newImg.Bounds(), img, img.Bounds(), draw.Over, nil)
		img = newImg
	}

	if cli.Invert {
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
