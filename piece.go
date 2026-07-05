package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"
)

func DownloadPiece(conn net.Conn, idx int, pieceLength int, expectedHash []byte) []byte {
	pieceBuffer := make([]byte, pieceLength)
	blockSize := 16384
	var downloaded, requested int

	for downloaded < pieceLength {
		reqSize := blockSize
		if pieceLength-requested < reqSize {
			reqSize = pieceLength - requested
		}

		if reqSize > 0 {
			buf := make([]byte, 17)
			binary.BigEndian.PutUint32(buf[0:4], 13)
			buf[4] = 6
			binary.BigEndian.PutUint32(buf[5:9], uint32(idx))
			binary.BigEndian.PutUint32(buf[9:13], uint32(requested))
			binary.BigEndian.PutUint32(buf[13:17], uint32(reqSize))

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := conn.Write(buf); err != nil {
				fmt.Println("Error writing request:", err)
				return nil
			}
			requested += reqSize
		}

		header := make([]byte, 4)
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		if _, err := io.ReadFull(conn, header); err != nil {
			fmt.Println("Error reading response header:", err)
			return nil
		}

		msgLen := binary.BigEndian.Uint32(header)
		if msgLen == 0 {
			continue
		}

		msg := make([]byte, msgLen)
		if _, err := io.ReadFull(conn, msg); err != nil {
			fmt.Println("Error reading response body:", err)
			return nil
		}

		if msg[0] == 7 {
			begin := binary.BigEndian.Uint32(msg[5:9])
			blockData := msg[9:]
			copy(pieceBuffer[begin:], blockData)
			downloaded += len(blockData)
			fmt.Printf("Downloaded block: %d/%d bytes for piece %d\n", downloaded, pieceLength, idx)
		} else {
			fmt.Printf("Received non-piece message with ID: %d\n", msg[0])
		}
	}

	fmt.Printf("Piece %d complete, verifying hash...\n", idx)
	hash := sha1.Sum(pieceBuffer)
	if bytes.Equal(hash[:], expectedHash) {
		fmt.Println("Hash verified successfully!")
		return pieceBuffer
	} else {
		fmt.Println("Hash verification failed!")
		return nil
	}
}
