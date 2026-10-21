package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	const url = "https://boards-api.greenhouse.io/v1/boards/stripe/jobs"

	resp, err := http.Get(url)
	if err != nil {
		log.Fatalf("get %s: %v", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("get %s: unexpected status %s", url, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("read body: %v", err)
	}

	fmt.Printf("trawl: fetched %d bytes from %s\n", len(body), url)
}
