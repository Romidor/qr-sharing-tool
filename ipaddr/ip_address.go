package ipaddr

import (
	"fmt"
	"net"
)

func GetMachineIPAddress() (net.IP, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		fmt.Printf("failed to get network interfaces: %v\n", err)
		return nil, err
	}
	var resultAddress net.IP = nil
	for _, iface := range ifaces {
		fmt.Printf("iface name: %s\n", iface.Name)
		if iface.Flags&(net.FlagUp|net.FlagRunning) == 0 {
			fmt.Printf("interface in not up or not running")
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			fmt.Printf("failed to get network interface addresses: %v\n", err)
			return nil, err
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			} else {
				ip = ip.To4()
				if ip == nil {
					fmt.Println("found ipv6 address, skipped")
					continue
				}
				fmt.Printf("found ip address %s\n", ip.String())
				if resultAddress == nil {
					resultAddress = ip
				}
			}
		}
	}
	if resultAddress == nil {
		resultAddress = net.ParseIP("127.0.0.1")
	}
	return resultAddress, nil
}
