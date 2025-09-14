package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
)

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
