package system

import (
	"github.com/spf13/cobra"
)

var SysCmd = &cobra.Command{
	Use:   "sys",
	Short: "System related information",
	Long:  "Commands to fetch system resource information like cpu, memory, disk etc.",
}

func init() {
	SysCmd.AddCommand(
		cpuCmd,
		fileCmd,
		dockerRunCmd,
		dockerStopCmd,
	)
}
