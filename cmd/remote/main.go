package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"reflect"
	"strings"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"tinygo.org/x/bluetooth"
)

var (
	serverAddr     = "[::]:2846"
	defaultAdapter = "hci0"
	peripherals    = make(map[string]bluetooth.ScanResult)
)

type background struct {
	Conn              net.Conn
	Response, Request chan map[string]any
	Ctx               context.Context
	Cancel            context.CancelFunc
}

func deepCopy(src any) any {
	if src == nil {
		return nil
	}
	t := reflect.TypeOf(src)
	v := reflect.ValueOf(src)
	switch t.Kind() {
	case reflect.Map:
		dst := reflect.MakeMap(t)
		for _, k := range v.MapKeys() {
			dst.SetMapIndex(k, reflect.ValueOf(deepCopy(v.MapIndex(k).Interface())))
		}
		return dst.Interface()
	case reflect.Slice:
		dst := reflect.MakeSlice(t, 0, v.Len())
		for i := 0; i < v.Len(); i++ {
			dst = reflect.Append(dst, reflect.ValueOf(deepCopy(v.Index(i).Interface())))
		}
		return dst.Interface()
	case reflect.Struct:
		dst := reflect.New(t).Elem()
		for i := 0; i < t.NumField(); i++ {
			dst.Field(i).Set(reflect.ValueOf(deepCopy(v.Field(i).Interface())))
		}
		return dst.Interface()
	case reflect.Ptr:
		dst := reflect.New(t.Elem())
		dst.Elem().Set(reflect.ValueOf(deepCopy(v.Elem().Interface())))
		return dst.Interface()
	}
	return src
}

// gobwas/ws is thread-safe only unidirectionally and does not promote conn.Close() faithfully so
// create channels for each direction and a context for Done.
func (b *background) Reader() {
	defer b.Cancel()
	defer close(b.Request)
	r := wsutil.NewReader(b.Conn, ws.StateServerSide)
	decoder := json.NewDecoder(r)
	for {
		select {
		case <-b.Ctx.Done():
			return
		default:
			//b.Conn.SetReadDeadline(time.Now().Add(10 * time.Millisecond))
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
			logger.Debug("Received message", "message", req)
			b.Request <- req
		}
	}
}

// unfortunately we're most likely to find the connection closed on the writer side.
func (b *background) Writer() {
	defer b.Cancel()
	defer close(b.Response)
	w := wsutil.NewWriter(b.Conn, ws.StateServerSide, ws.OpText)
	encoder := json.NewEncoder(w)
	for {
		select {
		case <-b.Ctx.Done():
			return
		case msg, ok := <-b.Response:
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
}

func (b *background) Write(msg map[string]any) error {
	defer func() {
		if err := recover(); err != nil {
			logger.Error("Failed to write message", "message", msg, "error", err)
		}
	}()
	select {
	case <-b.Ctx.Done():
		return b.Ctx.Err()
	case b.Response <- deepCopy(msg).(map[string]any):
		return nil
	}
}

func (b *background) Explore(ble *bluetooth.Adapter, peripheralId string) {
	rsp := map[string]any{
		"type":         "explore",
		"peripheralId": peripheralId,
		"state":        "missing",
	}
	scan, ok := peripherals[peripheralId]
	if !ok {
		b.Write(rsp)
		return
	}
	rsp["state"] = "start"
	b.Write(rsp)
	rsp["state"] = "failed"
	defer b.Write(rsp)
	device, err := ble.Connect(scan.Address, bluetooth.ConnectionParams{})
	if err != nil {
		rsp["error"] = err.Error()
		return
	}
	defer device.Disconnect()
	services, err := device.DiscoverServices(nil)
	if err != nil {
		rsp["error"] = err.Error()
		return
	}
	xServices := make([]map[string]any, 0, len(services))
	for _, service := range services {
		xService := map[string]any{
			"uuid": service.UUID().String(),
		}
		characteristics, err := service.DiscoverCharacteristics(nil)
		if err != nil {
			rsp["error"] = err.Error()
			return
		}
		xCharacteristics := make([]map[string]any, 0, len(characteristics))
		for _, characteristic := range characteristics {
			xCharacteristic := map[string]any{
				"uuid": characteristic.UUID().String(),
				"name": characteristic.String(),
			}
			xCharacteristics = append(xCharacteristics, xCharacteristic)
		}
		xService["characteristics"] = xCharacteristics
		xServices = append(xServices, xService)
	}
	rsp["servicesJsonData"] = xServices
	rsp["state"] = "finished"
}

func main() {
	post()

	logger.Info("Starting server", "addr", serverAddr)
	err := http.ListenAndServe(serverAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Got request", "remote", r.RemoteAddr, "method", r.Method, "path", r.URL.Path)
		b := &background{
			Response: make(chan map[string]any),
			Request:  make(chan map[string]any),
		}
		var err error
		b.Conn, _, _, err = ws.UpgradeHTTP(r, w)
		if err != nil {
			logger.Error("Failed to upgrade connection", "error", err)
			return
		}

		// process in background
		go func() {
			defer b.Conn.Close()
			b.Ctx, b.Cancel = context.WithCancel(context.Background())
			defer b.Cancel()
			go b.Writer()
			go b.Reader()

			// enable bluetooth and announce
			ble := bluetooth.NewAdapter(defaultAdapter)
			if err := ble.Enable(); err != nil {
				logger.Error("Failed to enable bluetooth", "error", err)
				return
			}
			if err := b.Write(map[string]any{
				"type":  "stateChange",
				"state": "poweredOn",
			}); err != nil {
				logger.Error("Failed to send state change", "error", err)
				return
			}

			for {
				select {
				case <-b.Ctx.Done():
					return
				case req, ok := <-b.Request:
					if !ok {
						logger.Info("Intercept request closed")
						return
					}
					switch req["action"].(string) {
					case "read":
					case "write":
					case "notify":
					case "explore":
						peripheralId, ok := req["peripheralId"].(string)
						if !ok {
							b.Write(map[string]any{
								"type":    "error",
								"message": "invalid peripheralId",
							})
							break
						}
						b.Explore(ble, peripheralId)
					case "initialize":
					case "clientConnection":
					case "macAddress":
					case "startScanning":
						if err := b.Write(map[string]any{
							"type": "startScanning",
						}); err != nil {
							logger.Error("Failed to send startScanning", "error", err)
							return
						}
						err := ble.Scan(func(adapter *bluetooth.Adapter, scan bluetooth.ScanResult) {
							logger.Debug("found device:", "device", scan)
							address := scan.Address.String()
							peripheralId := strings.ToLower(strings.ReplaceAll(address, ":", ""))
							peripherals[peripheralId] = scan
							localName := scan.LocalName()
							if localName == "" {
								localName = peripheralId
							}
							if err := b.Write(map[string]any{
								"type":         "discover",
								"peripheralId": peripheralId,
								"address":      address,
								"rssi":         scan.RSSI,
								"advertisement": map[string]any{
									"localName":        localName,
									"serviceUuids":     scan.ServiceUUIDs(),
									"manufacturerData": scan.ManufacturerData(),
								},
							}); err != nil {
								logger.Error("Failed to send discover", "error", err)
								ble.StopScan()
								b.Cancel()
							}
						})
						if err != nil {
							logger.Error("Failed to start scanning", "error", err)
							return
						}
					case "stopScanning":
						ble.StopScan()
						if err := b.Write(map[string]any{
							"type": "stopScanning",
						}); err != nil {
							logger.Error("Failed to send stopScanning", "error", err)
							return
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
			}
		}()
	}))
	if err != nil {
		logger.Error("Failed to start server", "error", err)
	}
}
