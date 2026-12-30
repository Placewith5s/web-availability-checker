package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func call(urls_to_input int) {
	if urls_to_input > 5 {
		fmt.Println(errors.New("Max URLs to input supported: 5"))
		return
	}

	//client := &http.Client{}
	var URLs = []string{}

	for i := 0; i < urls_to_input; i++ {
		var url string
		fmt.Println("Type a valid url (omit https://): ")
		url = strings.ToLower(url)
		fmt.Scanln(&url)

		if url == "" {
			fmt.Println("Skipped a URL input")
			continue
		}

		URLs = append(
			URLs, fmt.Sprintf("https://%s", url))
	}

	var file_name string
	fmt.Println("Type file name (Default: results.txt): ")
	fmt.Scanln(&file_name)

	if file_name == "" {
		file_name = "results.txt"
	}

	file, file_err := os.Create(file_name)
	if file_err != nil {
		fmt.Printf(
			"Cannot create %s file! Please try again later!", file_name)
		fmt.Print(file_err)
		return
	}

	var bound_count = len(URLs)

	for i := 0; i < len(URLs); i++ {
		if bound_count >= 1000 {
			fmt.Println(
				errors.New("Max bounds!"))
			return
		}

		var url = URLs[i]
		client := &http.Client{Timeout: 10 * time.Second}
		var now = time.Now()

		res, res_err := client.Get(url)
		if res_err != nil {
			fmt.Printf(
				"Invalid response for %s! Please try again later!", url)
			fmt.Print(res_err)
			continue
		}

		write_line := fmt.Sprintf(
			"[%s]: took: %d status code: %d\n", url, time.Since(now), res.StatusCode)
		_, write_err := file.WriteString(write_line)
		if write_err != nil {
			fmt.Printf(
				"Cannot write to %s file! Please try again later!", file_name)
			fmt.Print(write_err)
			continue
		}
	}

	file.Close()
	fmt.Printf("Output saved to: %s\n", file_name)
}
