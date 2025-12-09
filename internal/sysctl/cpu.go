package sysctl

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/spf13/cobra"
)

var (
	ErrFlagNotSet  = errors.New("flag not set. type --help")
	ErrInvalidFlag = errors.New("flag value invalid. type --help")
)

func GetCPUStats(cmd *cobra.Command, args []string) error {
	// Check if the verbose flag is set
	verbose, err := cmd.Root().PersistentFlags().GetBool("verbose")
	if err != nil {
		return ErrFlagNotSet
	}

	// check watch and interval
	watch, err := cmd.Flags().GetBool("watch")
	intervalFlag := cmd.Flags().Lookup("interval")

	if err != nil || intervalFlag == nil {
		return ErrFlagNotSet
	}

	var interval uint8
	if watch {
		temp, err := strconv.Atoi(intervalFlag.Value.String())
		if err != nil {
			return ErrInvalidFlag
		}
		interval = uint8(temp)
	}

	numCPU := runtime.NumCPU()
	arch := runtime.GOARCH
	os := runtime.GOOS

	// Get CPU utilization percentage over 1 second

	if !verbose {
		if !watch {
			cpuPercent, err := getUtilization()
			if err != nil {
				return err
			}
			fmt.Printf("CPU Count: %d, Utilization: %.2f%%\n", numCPU, cpuPercent)
			return nil
		} else {
			ticker := time.NewTicker(time.Second * time.Duration(interval))
			defer ticker.Stop()
			for {
				<-ticker.C
				cpuPercent, err := getUtilization()
				if err != nil {
					return err
				}
				fmt.Printf("CPU Count: %d, Utilization: %.2f%%\n", numCPU, cpuPercent)
			}
		}
	} else {
		if !watch {
			cpuPercent, err := getUtilization()
			if err != nil {
				return err
			}
			fmt.Println("------------ CPU Stats -----------")
			fmt.Printf("CPU Count: %d, Utilization: %.2f%%\n", numCPU, cpuPercent)
			fmt.Printf("Architecture: %s\n", arch)
			fmt.Printf("Operating System: %s\n", os)
			return nil
		} else {
			ticker := time.NewTicker(time.Second * time.Duration(interval))
			defer ticker.Stop()

			for {
				<-ticker.C
				cpuPercent, err := getUtilization()
				if err != nil {
					return err
				}
				fmt.Println("------------ CPU Stats -----------")
				fmt.Printf("CPU Count: %d, Utilization: %.2f%%\n", numCPU, cpuPercent)
				fmt.Printf("Architecture: %s\n", arch)
				fmt.Printf("Operating System: %s\n", os)
			}
		}
	}
}

func getUtilization() (float64, error) {
	percentages, err := cpu.Percent(time.Second, false)
	var cpuPercent float64
	if err == nil && len(percentages) > 0 {
		cpuPercent = percentages[0]
	} else {
		return 0.0, err
	}

	return cpuPercent, nil
}
