package sysctl

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

const (
	KB uint64 = 1 << 10
	MB uint64 = KB << 10
	GB uint64 = MB << 10
)

type Data struct {
	Val   float64
	Proto string
}

func getDataRep(intBytes uint64) Data {
	proto := "GB"
	var floatByte = float64(intBytes)
	var temp float64 = floatByte / float64(GB)
	if temp < 0.1 {
		proto = "MB"
		temp = floatByte / float64(MB)
		if temp < 0.1 {
			proto = "KB"
			temp = floatByte / float64(KB)
		}
	}
	return Data{
		Val:   temp,
		Proto: proto,
	}
}

func GetFile(cmd *cobra.Command, param []string) error {
	fileName := param[0]
	file, err := os.Stat(fileName)
	if err != nil {
		return err
	}
	var NormalSize = getDataRep(uint64(file.Size()))
	fmt.Printf("Name: %s\n", file.Name())
	fmt.Printf("Size: %.2f %s\n", NormalSize.Val, NormalSize.Proto)
	fmt.Printf("Last Modified: %s\n", file.ModTime().Format(time.ANSIC))
	fmt.Printf("File Permission: %s\n", file.Mode().Type().Perm().String())
	return nil
}
