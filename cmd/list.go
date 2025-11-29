package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/enlabs-org/dossh/internal/config"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Vypíše droplety v aktuálním contextu",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("nepodařilo se načíst config: %w", err)
		}

		if cfg.CurrentContext == "" {
			return fmt.Errorf("není nastavený current_context")
		}

		ctxCfg, ok := cfg.Contexts[cfg.CurrentContext]
		if !ok {
			return fmt.Errorf("context '%s' neexistuje", cfg.CurrentContext)
		}

		fmt.Printf("Context: %s\n", cfg.CurrentContext)
		if len(ctxCfg.Droplets) == 0 {
			fmt.Println("Žádné droplety.")
			return nil
		}

		for _, d := range ctxCfg.Droplets {
			user := d.User
			if user == "" {
				user = "root"
			}
			fmt.Printf("- %s\t%s\t(%s)\n", d.Name, d.IP, user)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
