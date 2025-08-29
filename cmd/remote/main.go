package main

import (
	"encoding/json"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

type Remote struct {
	conn net.Conn
	intercept, peripheral chan string
}

var (
	logger     *slog.Logger
	remotes    map[string]*Remote
	serverAddr string
)

func main() {
	logLevel := slog.LevelInfo
	flag.StringVar(&serverAddr, "server", "[::]:8080", "Server address")
	flag.BoolFunc("debug", "Enable debug logging", func(s string) error {
		logLevel = slog.LevelDebug
		return nil
	})
	flag.Parse()

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})
	logger = slog.New(handler)

	logger.Info("Starting server", "addr", serverAddr)
	err := http.ListenAndServe(serverAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Got request", "remote", r.RemoteAddr, "method", r.Method, "path", r.URL.Path)
		conn, _, _, err := ws.UpgradeHTTP(r, w)
		if err != nil {
			logger.Error("Failed to upgrade connection", "error", err)
			return
		}

		// process in background
		go func() {
			defer conn.Close()

			state := ws.StateServerSide
			r := wsutil.NewReader(conn, state)
			w := wsutil.NewWriter(conn, state, ws.OpText)
			decoder := json.NewDecoder(r)
			encoder := json.NewEncoder(w)
			for {
				hdr, err := r.NextFrame()
				if err != nil {
					logger.Error("Failed to read frame", "error", err)
					return
				}
				if hdr.OpCode == ws.OpClose {
					logger.Info("Got close frame")
					return
				}
				var req interface{}
				if err := decoder.Decode(&req); err != nil {
					logger.Error("Failed to decode request", "error", err)
					return
				}
				logger.Debug("Received", "request", req)
				if err := encoder.Encode(req); err != nil {
					logger.Error("Failed to encode response", "error", err)
					return
				}
				if err := w.Flush(); err != nil {
					logger.Error("Failed to flush response", "error", err)
					return
				}
			}
		}()
	}))
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
