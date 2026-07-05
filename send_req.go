package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

type FileEntry struct {
	File   *os.File
	Offset int64
	Length int64
}

func WritePiece(idx int, pieceData []byte, pieceLength int, files []FileEntry) error {
	globalOffset := int64(idx * pieceLength)

	for _, f := range files {
		fileEnd := f.Offset + f.Length

		if globalOffset < fileEnd && globalOffset+int64(len(pieceData)) > f.Offset {
			startInFile := globalOffset - f.Offset
			if startInFile < 0 {
				startInFile = 0
			}

			startInPiece := f.Offset - globalOffset
			if startInPiece < 0 {
				startInPiece = 0
			}

			writeLen := int64(len(pieceData)) - startInPiece
			if f.Length-startInFile < writeLen {
				writeLen = f.Length - startInFile
			}

			_, err := f.File.WriteAt(pieceData[startInPiece:startInPiece+writeLen], startInFile)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func SendReq(infoHash string, announceURL string, port int) {
	base, err := url.Parse(announceURL)
	if err != nil {
		panic(err)
	}
	params := url.Values{}
	params.Set("info_hash", infoHash)
	peerID := make([]byte, 20)
	rand.Read(peerID)
	params.Set("peer_id", string(peerID))
	params.Set("port", strconv.Itoa(port))
	params.Set("uploaded", "0")
	params.Set("downloaded", "0")
	params.Set("left", "0")
	params.Set("compact", "0")
	params.Set("event", "started")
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
	val, _ := DecodeDict(body, 0)
	fmt.Println(val)
	peers := val["peers"].([]interface{})
	totalPieces := len(Torrent.Info.Pieces) / 20
	workQueue := make(chan int, totalPieces)
	for i := 0; i < totalPieces; i++ {
		workQueue <- i
	}
	close(workQueue)

	var files []FileEntry
	var totalLength int64

	if len(Torrent.Info.Files) > 0 {
		if err := os.MkdirAll(Torrent.Info.Name, 0777); err != nil {
			panic(fmt.Errorf("failed to create base directory: %v", err))
		}
		for _, f := range Torrent.Info.Files {

			paths := append([]string{Torrent.Info.Name}, f.Path...)
			fullPath := filepath.Join(paths...)

			if err := os.MkdirAll(filepath.Dir(fullPath), 0777); err != nil {
				panic(fmt.Errorf("failed to create subdirectory: %v", err))
			}

			file, err := os.OpenFile(fullPath, os.O_CREATE|os.O_RDWR, 0666)
			if err != nil {
				panic(fmt.Errorf("failed to open file %s: %v", fullPath, err))
			}
			files = append(files, FileEntry{File: file, Offset: totalLength, Length: int64(f.Length)})
			totalLength += int64(f.Length)
		}
	} else {
		file, err := os.OpenFile(Torrent.Info.Name, os.O_CREATE|os.O_RDWR, 0666)
		if err != nil {
			panic(err)
		}
		files = append(files, FileEntry{File: file, Offset: 0, Length: int64(Torrent.Info.Length)})
		totalLength = int64(Torrent.Info.Length)
	}

	defer func() {
		for _, f := range files {
			f.File.Close()
		}
	}()

	var wg sync.WaitGroup
	for _, peer := range peers {
		p := peer.(map[string]interface{})
		ip := p["ip"].(string)
		port := p["port"].(int)

		wg.Add(1)
		go func(ip string, port int) {
			defer wg.Done()
			conn := Handshake(ip, strconv.Itoa(port), []byte(infoHash), peerID)
			if conn == nil {
				return
			}
			defer conn.Close()

			for idx := range workQueue {
				expectedHash := []byte(Torrent.Info.Pieces[idx*20 : (idx+1)*20])
				pieceSize := Torrent.Info.PieceLength
				if idx == totalPieces-1 && totalLength%int64(Torrent.Info.PieceLength) != 0 {
					pieceSize = int(totalLength % int64(Torrent.Info.PieceLength))
				}

				fmt.Printf("Starting piece %d from %s\n", idx, ip)
				pieceData := DownloadPiece(conn, idx, pieceSize, expectedHash)

				if pieceData != nil {
					err := WritePiece(idx, pieceData, Torrent.Info.PieceLength, files)
					if err != nil {
						fmt.Printf("Error writing piece %d to disk: %v\n", idx, err)
					} else {
						fmt.Printf("Saved piece %d to disk!\n", idx)
					}
				} else {
					break
				}
			}
		}(ip, port)
	}
	wg.Wait()
}
