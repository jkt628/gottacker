//go:build tinygo

package main

import "strings"
import "tinygo.org/x/drivers/netlink"
import "tinygo.org/x/drivers/netlink/probe"

var (
	WiFiSSID     string
	WiFiPassword string
)

func init() {
	// load network driver for target
	link, _ := probe.Probe()

	// Connect target to IP network
	link.NetConnect(&netlink.ConnectParams{
		Ssid:       WiFiSSID,
		Passphrase: WiFiPassword,
	})
}

func post() {
}

type Logger struct{}

var logger Logger

func log(msg string, args ...any) {
	s := make([]string, len(args))
	for i, arg := range args {
		s[i] = arg.(string)
	}
	println(msg + ": " + strings.Join(s, ", "))
}

func (l *Logger) Debug(msg string, args ...any) {
	log(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	log(msg, args...)
}

func (l *Logger) Info(msg string, args ...any) {
	log(msg, args...)
}
