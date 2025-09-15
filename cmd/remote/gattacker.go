package main

import (
	"context"
	"encoding/hex"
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

func Scan(g *Gattacker, r map[string]any) error {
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

func Explore(g *Gattacker, r map[string]any) error {
	peripheralId := r["peripheralId"].(string)
	w := map[string]any{
		"type":         "explore",
		"peripheralId": peripheralId,
		"state":        "start",
	}
	if err := g.send(w); err != nil {
		return err
	}
	w["state"] = "failed"
	defer g.send(w)

	filter := func(a ble.Advertisement) bool {
		return PeripheralId(a.Addr().String()) == peripheralId
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cn, err := ble.Connect(ctx, filter)
	if err != nil {
		logger.Error("Connect", "err", err)
		return err
	}
	defer cn.CancelConnection()
	p, err := cn.DiscoverProfile(true)
	if err != nil {
		logger.Error("DiscoverProfile", "err", err)
		return err
	}

	// depth-first reformat profile for gattacker
	services := []map[string]any{}
	for _, s := range p.Services {
		characteristics := []map[string]any{}
		for _, c := range s.Characteristics {
			descriptors := []map[string]any{}
			for _, d := range c.Descriptors {
				descriptor := map[string]any{
					"uuid":   d.UUID.String(),
					"handle": d.Handle,
				}
				if b, err := cn.ReadDescriptor(d); err == nil {
					value := hex.EncodeToString(b)
					descriptor["value"] = value
					descriptor["asciiValue"] = PrintableValue(value)
				}
				descriptors = append(descriptors, descriptor)
			}
			characteristic := map[string]any{
				"uuid":        c.UUID.String(),
				"name":        ble.Name(c.UUID),
				"properties":  CharacteristicProperties(c.Property),
				"value":       "",
				"descriptors": descriptors,
				"startHandle": c.Handle,
				"valueHandle": c.ValueHandle,
			}
			if b, err := cn.ReadCharacteristic(c); err == nil {
				value := hex.EncodeToString(b)
				characteristic["value"] = value
				characteristic["asciiValue"] = PrintableValue(value)
			}
			characteristics = append(characteristics, characteristic)
		}
		services = append(services, map[string]any{
			"uuid":            PrettyUUID(s.UUID),
			"name":            ble.Name(s.UUID),
			"type":            ble.Type(s.UUID),
			"startHandle":     s.Handle,
			"endHandle":       s.EndHandle,
			"characteristics": characteristics,
		})
	}
	w["servicesJsonData"] = services
	w["state"] = "finished"
	// sent by defer above
	return nil
}

var handlers = map[string]func(g *Gattacker, r map[string]any) error{
	"startScanning": Scan,
	"explore":       Explore,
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
		err := handler(g, req)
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
