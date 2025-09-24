# xkcd

xkcd viewer and wallpaper changer.

Fetches comics from the [xkcd](https://xkcd.com) webcomic series and either opens them
with the default image viewer or sets them as the desktop wallpaper.

## Installation

Pre-compiled binaries for Linux, Windows and MacOS are available in the
[Releases](https://github.com/mlange-42/xkcd/releases).

Alternatively, install using [Go](https://go.dev):

```
go install github.com/mlange-42/xkcd
```

## Usage

Get full CLI help:

```
xkcd --help
```

### Examples

Set your desktop background to today's comic, with inverted colors:

```
xkcd --wallpaper --today --invert
```

Same as above, with slightly scaled up image and limits for the maximum size:

```
xkcd --wallpaper --today --invert -S 150 -W 1600 -H 900
```
