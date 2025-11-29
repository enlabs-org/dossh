package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/enlabs-org/dossh/internal/config"
)

var addContextCmd = &cobra.Command{
	Use:   "add-context <name> <api_token>",
	Short: "Přidá nový context s vlastním DigitalOcean API tokenem",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		token := args[1]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("nepodařilo se načíst config: %w", err)
		}

		if cfg.Contexts == nil {
			cfg.Contexts = make(map[string]config.Context)
		}

		if _, exists := cfg.Contexts[name]; exists {
			return fmt.Errorf("context '%s' už existuje", name)
		}

		cfg.Contexts[name] = config.Context{
			APIToken: token,
			Droplets: []config.Droplet{},
		}
		cfg.CurrentContext = name

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("nepodařilo se uložit config: %w", err)
		}

		fmt.Printf("Context '%s' přidán a nastaven jako aktivní.\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addContextCmd)
}
