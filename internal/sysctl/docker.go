package sysctl

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

func StartDocker(cmd *cobra.Command, args []string) error {
	switch runtime.GOOS {
	case "windows":
		return startDockerWindows()
	case "linux":
		return startDockerLinux()
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

func StopDockerContainers(cmd *cobra.Command, args []string) error {
	all, _ := cmd.Flags().GetBool("all")
	image, _ := cmd.Flags().GetString("image")

	switch {
	case all:
		fmt.Println("Cleaning up all docker containers...")
		ids, err := getRunningContainers()
		if err != nil {
			return err
		}
		return execDocker(append([]string{"stop"}, ids...)...)

	case image != "":
		fmt.Printf("Cleaning containers of image:(%s)...\n", image)
		return exec.Command(
			"sh", "-c",
			fmt.Sprintf("docker ps -q --filter ancestor=%s | xargs docker stop", image),
		).Run()

	case len(args) == 1:
		return execDocker("stop", args[0])

	default:
		return fmt.Errorf("please specify a container, --all, or --image")
	}
}

func getRunningContainers(filters ...string) ([]string, error) {
	args := []string{"ps", "-q"}
	args = append(args, filters...)

	cmd := exec.Command("docker", args...)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	ids := strings.Fields(string(out))
	return ids, nil
}

func execDocker(args ...string) error {
	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func startDockerWindows() error {
	dockerDesktopPath := `C:\Program Files\Docker\Docker\Docker Desktop.exe`

	cmd := exec.Command(dockerDesktopPath)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Starting Docker Desktop backend...")
	return cmd.Start()
}

func startDockerLinux() error {
	cmd := exec.Command("sudo", "systemctl", "start", "docker")

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin // needed for sudo password

	fmt.Println("Starting Docker daemon...")
	return cmd.Start()
}
