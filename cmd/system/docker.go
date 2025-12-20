package system

import (
	"github.com/Alter-Sitanshu/butler/internal/sysctl"
	"github.com/spf13/cobra"
)

var dockerRunCmd = &cobra.Command{
	Use:   "docker-start",
	Short: "Starts the Docker daemon in the background",
	Long:  "Runs the systems/OS specific command to start the docker service from the cli",
	RunE:  sysctl.StartDocker,
}

var dockerStopCmd = &cobra.Command{
	Use:   "docker-cleanup [container-id|container-name]",
	Short: "Stops all/particular container",
	Long: `
		Stop a specific container by specifying the container ID or the name.
		You can also stop all containers by using the --all tag
		or the containers using a specific image by using the --image tag

		example -> [
			butler sys docker-cleanup --all
			butler sys docker-cleanup <container-name/id>
			butler sys docker-cleanup --image=postgres:12-alpine	
		]
	`,
	RunE: sysctl.StopDockerContainers,
}

func init() {
	dockerStopCmd.Flags().Bool("all", false, "Stop all running containers")
	dockerStopCmd.Flags().String("image", "", "Stop containers using a specific image")
}
