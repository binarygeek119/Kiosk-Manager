package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><html><head><title>Kiosk Manager</title></head><body><h1>Kiosk Manager</h1><p>Go binary running.</p></body></html>")
	})
	fmt.Println("Kiosk Manager listening on :8780")
	http.ListenAndServe(":8780", nil)
}
