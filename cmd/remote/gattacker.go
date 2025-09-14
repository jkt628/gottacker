package main

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/go-ble/ble"
	"github.com/go-ble/ble/examples/lib/dev"
	. "github.com/jkt628/gottacker/lib/gottacker"
	sync "github.com/zolstein/sync-map"
)

var peripherals = sync.Map[string, *Discover]{}

type Gattacker struct {
	ctx context.Context
	c   *websocket.Conn
	dev ble.Device
}

func newGattacker(ctx context.Context, c *websocket.Conn, dev ble.Device) *Gattacker {
	return &Gattacker{
		ctx: ctx,
		c:   c,
		dev: dev,
	}
}

func (g *Gattacker) send(w any) error {
	logger.Debug("Send", "w", w)
	return wsjson.Write(g.ctx, g.c, w)
}

type Handler interface {
	Handle(g *Gattacker, request map[string]any) error
}

type Scanner struct{}

func (s *Scanner) Handle(g *Gattacker, r map[string]any) error {
	if err := g.send(map[string]any{
		"type": "startScanning",
	}); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := ble.Scan(ctx, false, func(a ble.Advertisement) {
		peripheralId := PeripheralId(a.Addr().String())
		discovery, ok := peripherals.Load(peripheralId)
		if !ok {
			discovery, ok = peripherals.LoadOrStore(peripheralId, NewDiscover(a))
		}
		if ok {
			discovery.Update(a)
		}
		if err := g.send(discovery); err != nil {
			logger.Error("Send", "err", err)
			cancel()
		}
	}, nil); err != nil && err != context.DeadlineExceeded {
		logger.Error("Scan", "err", err)
	}
	g.send(map[string]any{
		"type": "stopScanning",
	})
	g.c.CloseNow()
	return nil
}

var handlers = map[string]Handler{
	"startScanning": &Scanner{},
}

func gattacker(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		logger.Error("failed to accept connection", "err", err)
		return
	}
	defer c.CloseNow()
	logger.Info("Connection from", "addr", r.RemoteAddr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// open device and report
	dev, err := dev.NewDevice(defaultAdapter)
	if err != nil {
		logger.Error("can't new device", "err", err)
		return
	}
	defer dev.Stop()
	ble.SetDefaultDevice(dev)
	g := newGattacker(ctx, c, dev)
	if err := g.send(map[string]any{
		"type":  "stateChange",
		"state": "poweredOn",
	}); err != nil {
		logger.Error("Write", "err", err)
		return
	}

	for {
		var req map[string]any
		if err := wsjson.Read(ctx, c, &req); err != nil {
			logger.Error("Read", "err", err)
			return
		}
		logger.Debug("Read", "req", req)

		handler, ok := handlers[req["action"].(string)]
		if !ok {
			logger.Error("Unknown action", "action", req["action"])
			g.send(map[string]any{
				"type":  "error",
				"error": "unknown action",
			})
		}
		err := handler.Handle(g, req)
		if err != nil {
			logger.Error("Handle", "err", err)
			g.send(map[string]any{
				"type":  "error",
				"error": err.Error(),
			})
			return
		}
	}
}
