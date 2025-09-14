package gottacker

import (
	"strings"

	"github.com/go-ble/ble"
)

func PeripheralId(addr string) string {
	return strings.ToLower(strings.ReplaceAll(addr, ":", ""))
}

func LocalName(a ble.Advertisement) string {
	localName := strings.TrimSpace(a.LocalName())
	if len(localName) > 0 {
		return localName
	}
	return PeripheralId(a.Addr().String())
}

func PrettyUUID(uuid ble.UUID) string {
	u := uuid.String()
	if len(u) == 32 {
		u = u[0:8] + "-" + u[8:12] + "-" + u[12:16] + "-" + u[16:20] + "-" + u[20:32]
	}
	return u
}
