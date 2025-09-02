package main

import (
	"encoding/json"
	"net"
	"net/http"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"tinygo.org/x/bluetooth"
)

var (
	serverAddr     = "[::]:2846"
	defaultAdapter = "hci0"
)

// gobwas/ws is thread-safe only unidirectionally so we use a channel and goroutine for write.
func writer(conn net.Conn, writer <-chan any) {
	w := wsutil.NewWriter(conn, ws.StateServerSide, ws.OpText)
	encoder := json.NewEncoder(w)
	for {
		msg, ok := <-writer
		if !ok {
			logger.Info("Intercept writer closed")
			return
		}
		logger.Debug("Sending message", "message", msg)
		if err := encoder.Encode(msg); err != nil {
			logger.Error("Failed to encode message", "message", msg, "error", err)
			return
		}
		if err := w.Flush(); err != nil {
			logger.Error("Failed to flush response", "error", err)
			return
		}
	}
}

func main() {
	post()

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
			intercept := make(chan any)
			defer close(intercept)
			go writer(conn, intercept)

			r := wsutil.NewReader(conn, ws.StateServerSide)
			decoder := json.NewDecoder(r)

			// enable bluetooth and announce
			ble := bluetooth.NewAdapter(defaultAdapter)
			if err := ble.Enable(); err != nil {
				logger.Error("Failed to enable bluetooth", "error", err)
				return
			}
			intercept <- map[string]any{
				"type":  "stateChange",
				"state": "poweredOn",
			}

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
				req := map[string]any{}
				if err := decoder.Decode(&req); err != nil {
					logger.Error("Failed to decode request", "error", err)
					return
				}
				logger.Debug("Got", "request", req)
				switch req["action"].(string) {
				case "read":
				case "write":
				case "notify":
				case "explore":
				case "initialize":
				case "clientConnection":
				case "macAddress":
				case "startScanning":
					intercept <- map[string]any{
						"type": "startScanning",
					}
					err := ble.Scan(func(adapter *bluetooth.Adapter, device bluetooth.ScanResult) {
						logger.Debug("found device:", "device", device)
						intercept <- map[string]any{
							"type":         "discover",
							"peripheralId": device.Address.String(),
							"address":      device.Address.String(),
							"rssi":         device.RSSI,
							"advertisement": map[string]any{
								"localName":        device.LocalName(),
								"serviceUuids":     device.ServiceUUIDs(),
								"manufacturerData": device.ManufacturerData(),
							},
						}
					})
					if err != nil {
						logger.Error("Failed to start scanning", "error", err)
						return
					}
					defer ble.StopScan()
				case "stopScanning":
					ble.StopScan()
					intercept <- map[string]any{
						"type": "stopScanning",
					}
				case "connect":
				case "disconnect":
				case "updateRSSI":
				case "discoverServices":
				case "discoverIncludedServices":
				case "discoverCharacteristics":
				case "broadcast":
				case "discoverDescriptors":
				case "readValue":
				case "writeValue":
				case "readHandle":
				case "writeHandle":
				}
			}
		}()
	}))
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
