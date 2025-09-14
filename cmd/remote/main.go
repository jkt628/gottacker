package main

import "net/http"

// flags
var (
	serverAddr     = "[::]:2846"
	defaultAdapter = "hci0"
)

func main() {
	post()

	logger.Info("Starting server", "addr", serverAddr)
	if err := http.ListenAndServe(serverAddr, http.HandlerFunc(gattacker)); err != nil {
		logger.Error("failed to start server", "err", err)
	}
}
