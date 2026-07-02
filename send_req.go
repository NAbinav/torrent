package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

func SendReq(infoHash string, announceURL string, port int) {
	base, err := url.Parse(announceURL)
	if err != nil {
		panic(err)
	}
	params := url.Values{}
	params.Set("info_hash", infoHash)
	rand.Read(make([]byte, 20))
	params.Set("peer_id", "cce27f61f98396d5d8fa")
	params.Set("port", strconv.Itoa(port))
	params.Set("uploaded", "0")
	params.Set("downloaded", "0")
	params.Set("left", "123456")
	params.Set("compact", "1")
	params.Set("event", "started")
	// http.Get()
	base.RawQuery = params.Encode()
	req, _ := http.NewRequest("GET", base.String(), nil)
	req.Header.Set("User-Agent", "torrent-client/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Request error:", err)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Raw Response (Bencoded): %s\n", string(body))
}
