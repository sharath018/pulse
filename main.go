package main

import "fmt"

func main() {
	url := "https://example.com"
	latencyMs := 42
	statusCode := 200
	up := true
	var errText string

	fmt.Println(url, statusCode, up, errText, latencyMs)
}
