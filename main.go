package main

import (
	"fmt"
	// 	"net/http"
	// 	"os"
	// 	"time"
)

func main() {
	// client := &http.Client{Timeout: 10}
	// var now = time.Now()
	// client.Get("")
	// fmt.Printf(
	// 	"%s Took: %d\n", "", time.Since(now))

	// var file_name string
	// fmt.Scan(&file_name)
	// file, _ := os.Create(file_name)

	// file.WriteString("")
	// file.Close()
	const urls_to_input = 3
	fmt.Printf(
		"URLs to input: %d\n", urls_to_input)
	call(urls_to_input)
}
