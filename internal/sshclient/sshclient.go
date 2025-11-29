package sshclient

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/enlabs-org/dossh/internal/config"
)

// ConnectDroplet vyhledá droplet podle jména a spustí ssh user@ip.
// Ignoruje exit code 130 (normální přerušení).
func ConnectDroplet(ctxCfg config.Context, dropletName string) error {
	var droplet *config.Droplet

	for i := range ctxCfg.Droplets {
		if ctxCfg.Droplets[i].Name == dropletName {
			droplet = &ctxCfg.Droplets[i]
			break
		}
	}

	if droplet == nil {
		return fmt.Errorf("droplet '%s' nenalezen v aktuálním contextu", dropletName)
	}

	user := droplet.User
	if user == "" {
		user = "root"
	}

	target := fmt.Sprintf("%s@%s", user, droplet.IP)
	cmd := exec.Command("ssh", target)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// 130 = SIGINT / normální přerušení
			if exitErr.ExitCode() == 130 {
				return nil
			}
		}
		return fmt.Errorf("ssh selhalo: %w", err)
	}

	return nil
}
