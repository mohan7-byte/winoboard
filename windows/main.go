package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"
)

const (
	appName       = "Winoboard"
	appVersion    = "1.0.0"
	httpPort      = 45821
	discoveryPort = 45822
	discoverMagic = "WINOBOARD_DISCOVER"
)

type typeRequest struct {
	Text  string `json:"text"`
	Enter bool   `json:"enter"`
}

type keyRequest struct {
	Key string `json:"key"`
}

type textPaster interface {
	PasteText(text string, pressEnter bool) error
	PressKey(key string) error
}

func isSupportedKey(key string) bool {
	switch key {
	case "enter", "backspace", "undo", "select_all", "tab", "escape":
		return true
	default:
		return false
	}
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func getHostname() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "Windows-PC"
	}
	return h
}

func startDiscoveryResponder(hostname string, port int) {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: discoveryPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return
	}
	go func() {
		defer conn.Close()
		reply, _ := json.Marshal(map[string]any{
			"app":     "winoboard",
			"name":    hostname,
			"port":    port,
			"version": appVersion,
		})
		buf := make([]byte, 256)
		for {
			n, remote, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			msg := strings.TrimSpace(string(buf[:n]))
			if msg == discoverMagic {
				_, _ = conn.WriteToUDP(reply, remote)
			}
		}
	}()
}

func main() {
	// Keep background RAM footprint ultra-small.
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(16 * 1024 * 1024)

	release, ok := acquireSingleInstance()
	if !ok {
		showAlreadyRunningNotice()
		return
	}
	defer release()

	hostname := getHostname()
	paster := newPlatformPaster()
	mux := buildWebMux(hostname, httpPort, paster)

	ln, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", httpPort))
	if err != nil {
		showErrorNotice(fmt.Sprintf("Could not open port %d.\nAnother app may be using it.\n\n%v", httpPort, err))
		return
	}

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    8192,
	}

	go func() {
		_ = server.Serve(ln)
	}()

	startDiscoveryResponder(hostname, httpPort)

	runTrayLoop(hostname, httpPort, paster, func() {
		_ = server.Close()
	})
}
