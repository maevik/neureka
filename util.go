package neureka

import (
	"log"
	"net"
	"time"
)

// GetInnerIp gets the internal IP address.
func GetInnerIp() string {
	ips, err := net.InterfaceAddrs()
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range ips {
		if ipnet, ok := item.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return ""
}

// GetMs gets the timestamp in milliseconds.
func GetMs() int64 {
	return time.Now().UnixNano() / 1e6
}
