package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/enlabs-org/dossh/internal/config"
	"github.com/enlabs-org/dossh/internal/sshclient"
)

var rootCmd = &cobra.Command{
	Use:   "dossh",
	Short: "Rychlé SSH připojení na DigitalOcean droplety podle jména",
	Long: `dossh je malý nástroj, který:
- umí přepínat "contexty" (každý s vlastním DO API tokenem)
- umí stáhnout seznam dropletů a uložit je do configu
- umí tě jedním příkazem připojit na droplet: dossh <name> (root@IP)`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Bez argumentů → zobrazit help
		if len(args) == 0 {
			return cmd.Help()
		}

		// Pokud je první argument jméno dropletu → ssh
		dropletName := args[0]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("nepodařilo se načíst config: %w", err)
		}

		if cfg.CurrentContext == "" {
			return fmt.Errorf("není nastavený žádný current_context, použij dossh add-context nebo set-context")
		}

		ctxCfg, ok := cfg.Contexts[cfg.CurrentContext]
		if !ok {
			return fmt.Errorf("current_context '%s' neexistuje v configu", cfg.CurrentContext)
		}

		return sshclient.ConnectDroplet(ctxCfg, dropletName)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Chyba:", err)
		os.Exit(1)
	}
}

func init() {
	// Tady můžeš později přidat globální flagy
}
