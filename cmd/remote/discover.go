package main

import (
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/go-ble/ble"
	. "github.com/jkt628/gottacker/lib/gottacker"
)

var isPeripheralId = regexp.MustCompile("^[[:xdigit:]]{12}$")

type Advertisement struct {
	LocalName        string   `json:"localName"`
	Services         []string `json:"serviceUuids"`
	ManufacturerData string   `json:"manufacturerData"`
}

// Discover is the golang representation of securing/gattacker type "discover"
type Discover struct {
	Type          string         `json:"type"`
	Address       string         `json:"address"`
	PeripheralId  string         `json:"peripheralId"`
	RSSI          int            `json:"rssi"`
	Connectable   bool           `json:"connectable"`
	Advertisement *Advertisement `json:"advertisement"`
}

func NewDiscover(a ble.Advertisement) *Discover {
	services := []string{}
	for _, s := range a.Services() {
		services = append(services, PrettyUUID(s))
	}
	address := a.Addr().String()
	return &Discover{
		Type:         "discover",
		Address:      address,
		PeripheralId: PeripheralId(address),
		RSSI:         a.RSSI(),
		Connectable:  a.Connectable(),
		Advertisement: &Advertisement{
			LocalName:        LocalName(a),
			Services:         services,
			ManufacturerData: hex.EncodeToString(a.ManufacturerData()),
		},
	}
}

func (d *Discover) Update(a ble.Advertisement) {
	d.RSSI = a.RSSI()
	// trend toward connectable
	if !d.Connectable {
		d.Connectable = a.Connectable()
	}
	// trend toward best local name
	localName := strings.TrimSpace(a.LocalName())
	if len(localName) > 0 && (len(d.Advertisement.LocalName) == 0 || isPeripheralId.MatchString(d.Advertisement.LocalName)) {
		d.Advertisement.LocalName = localName
	}
}
