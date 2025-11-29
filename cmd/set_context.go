package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/enlabs-org/dossh/internal/config"
)

var setContextCmd = &cobra.Command{
	Use:   "set-context <name>",
	Short: "Nastaví aktivní context",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("nepodařilo se načíst config: %w", err)
		}

		if _, ok := cfg.Contexts[name]; !ok {
			return fmt.Errorf("context '%s' neexistuje", name)
		}

		cfg.CurrentContext = name

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("nepodařilo se uložit config: %w", err)
		}

		fmt.Printf("Aktivní context nastaven na '%s'.\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(setContextCmd)
}
