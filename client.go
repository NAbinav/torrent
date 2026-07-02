package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func InitListen(port int) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello, you have connected!")
	})
	err := http.ListenAndServe(":"+strconv.Itoa(port), nil)
	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
