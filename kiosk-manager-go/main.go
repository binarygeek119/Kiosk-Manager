package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/binarygeek119/Kiosk-Manager/internal/auth"
	"github.com/binarygeek119/Kiosk-Manager/internal/db"
	"github.com/binarygeek119/Kiosk-Manager/internal/web"
)

func main() {
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "Kiosk Manager must be run as root.")
		os.Exit(1)
	}

	dbPath := "/var/lib/kiosk-manager/data.db"
	if v := os.Getenv("KIOSK_DB_PATH"); v != "" {
		dbPath = v
	}
	if err := db.Init(dbPath); err != nil {
		fmt.Fprintln(os.Stderr, "db init failed:", err)
		os.Exit(1)
	}

	auth.InitSessionKey()
	web.LoadTemplates()

	mux := http.NewServeMux()
	web.Routes(mux)

	host := "0.0.0.0"
	port := "8780"
	if v := os.Getenv("KIOSK_BIND"); v != "" {
		host = v
	}
	if v := os.Getenv("KIOSK_PORT"); v != "" {
		port = v
	}

	addr := host + ":" + port
	fmt.Printf("Kiosk Manager listening on http://%s/\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintln(os.Stderr, "server failed:", err)
		os.Exit(1)
	}
}
