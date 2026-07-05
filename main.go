package main

import (
	"crypto/sha1"
	"os"
)

func main() {
	go InitListen(8080)
	data, _ := os.ReadFile("./example.torrent")
	Torrent = Decode(data)
	hashBytes := sha1.Sum(data[InfoStart:InfoEnd])
	SendReq(string(hashBytes[:]), Torrent.Announce, 8080)

}
