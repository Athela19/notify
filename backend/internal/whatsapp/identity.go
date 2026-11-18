package whatsapp

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	waStore "go.mau.fi/whatsmeow/store"
)

func configureCompanion(appName string) {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "notify"
	}
	waStore.SetOSInfo(name, waStore.GetWAVersion())
	waStore.DeviceProps.PlatformType = waCompanionReg.DeviceProps_DESKTOP.Enum()
}
