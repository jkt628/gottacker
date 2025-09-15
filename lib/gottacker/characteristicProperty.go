package gottacker

import (
	"github.com/go-ble/ble"
)

var characteristicProperties = map[ble.Property]string{
	ble.CharBroadcast:   "broadcast",
	ble.CharRead:        "read",
	ble.CharWriteNR:     "writeWithoutResponse",
	ble.CharWrite:       "write",
	ble.CharNotify:      "notify",
	ble.CharIndicate:    "indicate",
	ble.CharSignedWrite: "signedWrite",
	ble.CharExtended:    "extendedProperties",
}

func lowest_set_bit(n uint) (uint, uint) {
	if n == 0 {
		return 0, 0
	}
	i := n & -n
	return n & ^i, i
}

func CharacteristicProperties(p ble.Property) []string {
	s := []string{}
	n := uint(p)
	for {
		var i uint
		n, i = lowest_set_bit(n)
		if i == 0 {
			break
		}
		s = append(s, characteristicProperties[ble.Property(i)])
	}
	return s
}
