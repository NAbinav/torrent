package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
)

func Handshake(ip, port string, infoHash, peerID []byte) net.Conn {
	pstr := "BitTorrent protocol"
	msg := append([]byte{byte(len(pstr))}, append([]byte(pstr), append(make([]byte, 8), append(infoHash, peerID...)...)...)...)

	conn, err := net.Dial("tcp", net.JoinHostPort(ip, port))
	if err != nil {
		return nil
	}
	conn.Write(msg)
	resp := make([]byte, 68)
	io.ReadFull(conn, resp)
	if !bytes.Equal(resp[28:48], infoHash) {
		conn.Close()
		return nil
	}
	conn.Write([]byte{0, 0, 0, 1, 2})
	header := make([]byte, 4)
	for i := 0; i < 100; i++ {
		io.ReadFull(conn, header)
		msgLen := binary.BigEndian.Uint32(header)
		if msgLen == 0 {
			continue
		}
		msg := make([]byte, msgLen)
		io.ReadFull(conn, msg)
		if len(msg) > 0 && msg[0] == 1 {
			return conn
		}
	}
	conn.Close()
	return nil
}
