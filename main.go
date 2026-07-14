package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	application := setupApp()
	addr := listenAddress(os.Getenv("PORT"))
	fmt.Printf("Portfolio v2 review listening on http://localhost%s\n", addr)
	if err := application.Start(addr); err != nil {
		fmt.Fprintf(os.Stderr, "server: %v\n", err)
		os.Exit(1)
	}
}

func listenAddress(port string) string {
	port = strings.TrimSpace(port)
	if port == "" {
		return ":8080"
	}
	if strings.HasPrefix(port, ":") {
		return port
	}
	return ":" + port
}
