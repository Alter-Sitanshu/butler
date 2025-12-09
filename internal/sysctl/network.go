package sysctl

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/go-ping/ping"
	sysnet "github.com/shirou/gopsutil/v3/net"
	"github.com/spf13/cobra"
)

func GetNetworkInfo(cmd *cobra.Command, param []string) {
	interfaces, err := net.Interfaces()
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	for _, iface := range interfaces {
		fmt.Printf("Interface Name: %s\n", iface.Name)
		fmt.Printf("  Hardware Address: %s\n", iface.HardwareAddr)
		fmt.Printf("  Flags: %s\n", iface.Flags)

		addrs, err := iface.Addrs()
		if err != nil {
			fmt.Println("  Error getting addresses:", err)
			continue
		}
		for _, addr := range addrs {
			fmt.Printf("    Address: %s\n", addr.String())
		}
		fmt.Println()
	}
}

func GetSpeed(cmd *cobra.Command, param []string) {
	// By default the Iface name decided is Wi-Fi
	interfaceName, _ := cmd.Flags().GetString("interface")
	IpName, _ := cmd.Flags().GetString("source")

	var localIP string

	if IpName == "" {
		// Get the IP address of the specified interface
		VPNIface, _ := net.InterfaceByName("CloudflareWARP")
		if VPNIface.Flags&(1<<5) != 0 {
			// CloudflareWARP is running so set the public IP of it
			interfaceName = "CloudflareWARP"
		}

		localIP = fetchIP(interfaceName)
	} else {
		localIP = IpName
	}

	if localIP == "" {
		fmt.Printf("Could not find a suitable IP address for interface %s\n", interfaceName)
		return
	}

	fmt.Printf("Binding speed test to interface %s with IP: %s\n", interfaceName, localIP)
	downloadSpeedTestWithSourceIP(localIP)
}

func GetPortInfo(cmd *cobra.Command, param []string) {
	// Get the type of connections to filter out
	// By default set to "inet"
	connType, _ := cmd.Flags().GetString("type")
	conns, err := sysnet.Connections(connType)
	if err != nil {
		fmt.Printf("error: %s\n", err.Error())
		return
	}
	// Format in a table like style
	fmt.Printf("%-6s %-25s %-25s %-8s %-8s\n",
		"PID", "Local Address", "Remote Address", "Proto", "State")
	proto := "TCP"
	for _, c := range conns {

		fmt.Printf("%-6d %-20s %-20s %-8s %-8s\n",
			c.Pid,
			fmt.Sprintf("%s:%d", c.Laddr.IP, c.Laddr.Port),
			fmt.Sprintf("%s:%d", c.Raddr.IP, c.Raddr.Port),
			proto,
			c.Status,
		)
	}
}

func RunPing(cmd *cobra.Command, param []string) error {
	host := param[0]

	// Create a new pinger
	pinger, err := ping.NewPinger(host)
	if err != nil {
		return fmt.Errorf("failed to create pinger: %w", err)
	}

	// Allow ping to run without root (Windows/macOS)
	pinger.SetPrivileged(true)

	// Set count
	pinger.Count = 8 // Exchanging 8 Packets with the host
	pinger.Timeout = 5 * time.Second
	pinger.Interval = 1 * time.Second

	// bind to an interface
	ifaceName, _ := cmd.Flags().GetString("interface")
	if ifaceName != "" {
		iface, err := net.InterfaceByName(ifaceName)
		if err != nil {
			return fmt.Errorf("could not find interface %s: %v", ifaceName, err)
		}

		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok {
				if ipNet.IP.To4() != nil {
					// filter the IPv4 Address of the interface of Network
					pinger.Source = ipNet.IP.String()
					fmt.Printf("Binding ping to interface %s (%s)\n", ifaceName, ipNet.IP)
					break
				}
			}
		}
	}

	fmt.Printf("PING %s (%s):\n", host, pinger.IPAddr())

	// On each received packet
	pinger.OnRecv = func(pkt *ping.Packet) {
		fmt.Printf("Reply from %s: time=%v ttl=%d\n",
			pkt.IPAddr.String(),
			pkt.Rtt,
			pkt.Ttl,
		)
	}

	// After ping completes
	pinger.OnFinish = func(stats *ping.Statistics) {
		fmt.Println("\n---- Ping statistics ----")
		fmt.Printf("%d packets transmitted, %d received, %.2f%% packet loss\n",
			stats.PacketsSent,
			stats.PacketsRecv,
			stats.PacketLoss,
		)
		fmt.Printf("---- Round Trip Time ----\n")
		fmt.Printf("Min: %v\nAvg: %v\nMax: %v\nStddev: %v\n",
			stats.MinRtt,
			stats.AvgRtt,
			stats.MaxRtt,
			stats.StdDevRtt,
		)
	}

	return pinger.Run()
}

func fetchIP(interfaceName string) string {
	Iface, err := net.InterfaceByName(interfaceName)
	if err != nil {
		fmt.Printf("Error getting interface %s: %v\n", interfaceName, err)
		return ""
	}

	addrs, _ := Iface.Addrs()

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			// if up|running and is not Loopback Pseudo Iface
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return ""
}

func downloadSpeedTestWithSourceIP(sourceIP string) {
	localAddr, err := net.ResolveIPAddr("ip", sourceIP)
	if err != nil {
		fmt.Printf("Invalid source IP: %v\n", err)
		return
	}

	dialer := &net.Dialer{
		LocalAddr: &net.TCPAddr{IP: localAddr.IP},
		Timeout:   10 * time.Second,
	}

	transport := &http.Transport{
		DialContext: dialer.DialContext,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   60 * time.Second,
	}

	testURL := "http://speedtest.tele2.net/10MB.zip"
	start := time.Now()
	resp, err := client.Get(testURL)
	if err != nil {
		fmt.Printf("Error downloading test file: %v\n", err)
		return
	}
	defer resp.Body.Close()

	n, err := io.Copy(io.Discard, resp.Body)
	if err != nil {
		fmt.Printf("Error reading test file: %v\n", err)
		return
	}

	elapsed := time.Since(start).Seconds()
	mbits := float64(n) * 8 / 1_000_000

	fmt.Printf("Downloaded %.2f MB in %.2f seconds\n", float64(n)/1_000_000, elapsed)
	fmt.Printf("Approximate Download Speed: %.2f Mbps\n", mbits/elapsed)
}
