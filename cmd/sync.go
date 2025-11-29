package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/enlabs-org/dossh/internal/config"
	"github.com/enlabs-org/dossh/internal/digitalocean"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Stáhne z DigitalOcean seznam dropletů pro aktuální context",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("nepodařilo se načíst config: %w", err)
		}

		if cfg.CurrentContext == "" {
			return fmt.Errorf("není nastavený current_context, použij add-context nebo set-context")
		}

		ctxCfg, ok := cfg.Contexts[cfg.CurrentContext]
		if !ok {
			return fmt.Errorf("context '%s' neexistuje", cfg.CurrentContext)
		}

		if ctxCfg.APIToken == "" {
			return fmt.Errorf("context '%s' nemá nastavený api_token", cfg.CurrentContext)
		}

		newCtx, err := digitalocean.SyncDroplets(ctxCfg)
		if err != nil {
			return fmt.Errorf("sync selhal: %w", err)
		}

		// zachovat token
		newCtx.APIToken = ctxCfg.APIToken
		cfg.Contexts[cfg.CurrentContext] = newCtx

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("nepodařilo se uložit config: %w", err)
		}

		fmt.Printf("Droplety pro context '%s' byly synchronizovány.\n", cfg.CurrentContext)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
