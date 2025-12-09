package system

import (
	"github.com/Alter-Sitanshu/butler/internal/sysctl"
	"github.com/spf13/cobra"
)

// command specific local flags
var (
	watch    bool
	interval uint8
)

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Current CPU statistics",
	Long: `
		The command fetches the current CPU utilisation
		It can also watch the utilisation in intervals. use the
		--interval flag to set the interval in seconds to watch

		example:- 'butler sys cpu --watch --interval 1s'
		# this watches the usage continuously fafter every second
		you need to set the watch flag to use the interval flag

		example:- 'butler sys cpu'
		# this returns the current cpu statistics
	`,
	SuggestFor: []string{"sys"},
	RunE:       sysctl.GetCPUStats,
}

func init() {
	cpuCmd.Flags().BoolVarP(&watch, "watch", "w", false, "Continuous CPU monitoring in intervals")
	cpuCmd.Flags().Uint8VarP(&interval, "interval", "i", 5, "interval in seconds default 5s")
}
