package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	start := time.Now()
	resp, err := http.Get("https://example.com")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("status:", resp.Status)
	fmt.Println("latency:", time.Since(start).Milliseconds(), "ms")
}
