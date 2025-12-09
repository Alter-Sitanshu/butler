package system

import (
	"github.com/Alter-Sitanshu/butler/internal/sysctl"
	"github.com/spf13/cobra"
)

var NetCmd = &cobra.Command{
	Use:   "net",
	Short: "Displays the network configurations",
	Long: `
		The net command displays certain network configurations
		of the device like ports, IP, MAC, MTU etc....

		Type --help to get the related commands
	`,
	Example: `
		"butler net" -> displays the network information
		"butler net speed" -> does a speedtest over the connected network
		"butler net ping <host>" -> pings the host over the shared network host being a IPv4 address
		"butler net ports" -> displays the PID, port number, protocol for current listening ports
	`,
	Run: sysctl.GetNetworkInfo,
}

var source string
var iface string
var speedCmd = &cobra.Command{
	Use:   "speed",
	Short: "Performs a speed test over the connected network",
	Long: `
		"butler net speed -S <IP>" or "butler net speed --source <IP>"
		Performs the speedtest over a specific IP Addr mentioned

		"butler net speed"
		Performs the speedtest over the current/active NetworkIP
		i.e the default WIFI Interface
	`,
	Run: sysctl.GetSpeed,
}

var connType string
var portCmd = &cobra.Command{
	Use:   "ports",
	Short: "Displays the system ports information",
	Run:   sysctl.GetPortInfo,
	Example: `
		"butler net ports --type='tcp'" -> filters only tcpv4/v6 connections
		"butler net ports" -> outputs every connection on the system
		"butler net ports --type='udp'" -> filters only UDPv4/v6 connections
	`,
}

var pingCmd = &cobra.Command{
	Use:   "ping [host]",
	Short: "Pings a host and reports latency",
	Long: `
		The ping command sends ICMP echo requests to a host
		and reports the latency statistics.

		Examples:
		"butler net ping 8.8.8.8"
		"butler net ping google.com"
	`,
	Args: cobra.ExactArgs(1),
	RunE: sysctl.RunPing,
}

func init() {
	NetCmd.AddCommand(speedCmd)
	NetCmd.AddCommand(portCmd)
	NetCmd.AddCommand(pingCmd)

	pingCmd.Flags().StringP("interface", "I", "", "Bind ping to a specific network interface")

	portCmd.Flags().StringVar(&connType, "type", "inet", "Specifies Connection type to filter out")

	speedCmd.Flags().StringVarP(&source, "source", "S", "", "Specifies a specific IP to perform the speedtest over")
	speedCmd.Flags().StringVarP(&iface, "interface", "I", "Wi-Fi", "Specifies a specific IfaceName to perform the speedtest over")
}
