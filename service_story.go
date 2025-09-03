package main

import (
	"fmt"
	"net/http"
)

func storyHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is a mock story microservice!")
}

func main() {
	http.HandleFunc("/story", storyHandler)
	fmt.Println("Story service running on port 8081")
	http.ListenAndServe(":8081", nil)
}
