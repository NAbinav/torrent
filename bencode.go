package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

var InfoStart int
var InfoEnd int

var Torrent TorrentStruct

func Encode() {
}

type TorrentStruct struct {
	Announce string
	Info     Info
}
type Info struct {
	Files       []Files
	Length      int
	Name        string
	PieceLength int
	Pieces      string
}
type Files struct {
	Length int
	Path   string
}

func Decode(data []byte) {
	val, _ := DecodeDict(data, 0)
	valbytes, _ := json.Marshal(val)
	err := json.Unmarshal(valbytes, &Torrent)
	fmt.Println(Torrent.Info.Files, err)
}

func FindType(data []byte, start int) (any, int) {
	var value any
	var end int
	if data[start] == byte('l') {
		value, end = DecodeList(data, start)
	} else if data[start] == byte('d') {
		value, end = DecodeDict(data, start)
	} else if data[start] == byte('i') {
		value, end = DecodeInt(data, start)
	} else if data[start] >= byte('0') && data[start] <= byte('9') {
		value, end = DecodeString(data, start)
	}
	start += end - start
	return value, start
}

func DecodeList(data []byte, start int) ([]any, int) {
	var list []any
	start += 1
	for {
		if data[start] == 'e' {
			break
		}
		val, next := FindType(data[start:], 0)
		list = append(list, val)
		start += next
	}
	start++
	return list, start
}

func DecodeString(data []byte, start int) (string, int) {
	end := start
	for {
		if end > len(data) {
			return "", 1
		}
		if data[end] == ':' {
			break
		}
		end++
	}
	len_val, _ := (strconv.Atoi(string(data[start:end])))
	return string(data[end+1 : end+1+len_val]), len_val + end + 1
}

func DecodeInt(data []byte, start int) (int, int) {
	end := start
	for {
		if data[end] == 'e' {
			break
		}
		end += 1
	}
	val, _ := strconv.Atoi(string(data[start+1 : end]))
	return val, end + 1

}

func DecodeDict(data []byte, start int) (map[string]any, int) {
	start += 1
	dict := make(map[string]any)
	for {
		if data[start] == 'e' {
			break
		}
		key, next := FindType(data[start:], 0)
		start += next
		val, next := FindType(data[start:], 0)
		if key == "info" {
			InfoStart = start
			InfoEnd = start + next
		}
		start += next
		dict[key.(string)] = val
	}
	start++
	return dict, start
}
