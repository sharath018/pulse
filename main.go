package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	LatencyMs  int64
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "check" {
		fmt.Println("usage: pulse check <url>")
		return
	}
	url := os.Args[2]

	result, err := checkURL(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("status:", result.StatusCode)
	fmt.Println("latency:", result.LatencyMs, "ms")
}

func checkURL(url string) (Result, error) {
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		return Result{}, fmt.Errorf("check %s: %w", url, err)
	}
	defer resp.Body.Close()
	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		LatencyMs:  time.Since(start).Milliseconds(),
	}, nil
}
