package main

import (
	"net"
	"sort"
	"strings"
)

var virtualAdapterKeywords = []string{
	"vethernet",
	"hyper-v",
	"wsl",
	"virtualbox",
	"vmware",
	"vmnet",
	"vbox",
	"docker",
	"loopback",
	"teredo",
	"isatap",
	"bluetooth",
	"tap-",
	"tun",
	"nordlynx",
	"wireguard",
	"tailscale",
	"zerotier",
	"hamachi",
}

func isVirtualName(name string) bool {
	lower := strings.ToLower(name)
	for _, kw := range virtualAdapterKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isPrivateIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		return true
	case ip4[0] == 10:
		return true
	case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
		return true
	default:
		return false
	}
}

func primaryRouteIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || localAddr.IP == nil {
		return ""
	}
	ip4 := localAddr.IP.To4()
	if ip4 == nil || ip4.IsLoopback() {
		return ""
	}
	return ip4.String()
}

// getLANIPs returns active non-loopback IPv4 addresses sorted with the most
// likely Wi-Fi / Hotspot LAN address first.
func getLANIPs() []string {
	primary := primaryRouteIP()
	ifaces, err := net.Interfaces()
	if err != nil {
		if primary != "" {
			return []string{primary}
		}
		return []string{"127.0.0.1"}
	}

	type candidate struct {
		ip    string
		score int
	}
	seen := make(map[string]bool)
	var list []candidate

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if isVirtualName(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		nameLower := strings.ToLower(iface.Name)
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if seen[s] {
				continue
			}
			seen[s] = true

			score := 0
			if isPrivateIPv4(ip4) {
				score += 50
			}
			if ip4[0] == 192 && ip4[1] == 168 {
				score += 20
			}
			if strings.Contains(nameLower, "wi-fi") || strings.Contains(nameLower, "wifi") || strings.Contains(nameLower, "wireless") || strings.Contains(nameLower, "wlan") {
				score += 30
			}
			if s == primary {
				score += 100
			}
			list = append(list, candidate{ip: s, score: score})
		}
	}

	if len(list) == 0 {
		if primary != "" {
			return []string{primary}
		}
		return []string{"127.0.0.1"}
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].ip < list[j].ip
	})

	out := make([]string, len(list))
	for i, c := range list {
		out[i] = c.ip
	}
	return out
}
