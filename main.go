package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 3 || os.Args[1] != "check" {
		fmt.Println("usage: pulse check <url>")
		return
	}
	url := os.Args[2]
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("status:", resp.Status)
	fmt.Println("latency:", time.Since(start).Milliseconds(), "ms")
}
