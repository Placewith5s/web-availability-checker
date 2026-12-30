package main

// import (
// 	"fmt"
// 	"net/http"
// 	"os"
// 	"time"
// )

func main() {
	// client := &http.Client{Timeout: 10}
	// var now = time.Now()
	// client.Get("")
	// fmt.Printf(
	// 	"%s Took: %d\n", "", time.Since(now))

	// const file_name = "results.txt"
	// file, _ := os.Create(file_name)

	// file.WriteString("")
	// file.Close()

	var URLs = []string{"https://github.com/", "https://google.com/", "https://example.com/"}
	call(URLs)
}
