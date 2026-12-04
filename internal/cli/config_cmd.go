package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/config"
)

func newConfigCmd() *cobra.Command {
	keys := strings.Join(config.Keys(), ", ")
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Read and change saved preferences",
		Long:  "Saved preferences are used when a flag or WTHR_* environment variable doesn't override them.\nKeys: " + keys,
		Example: `wthr config set city "Lagos, Nigeria"
wthr config set unit f
wthr config set experimental true
wthr config get unit
wthr config path`,
		// Skip the root's settings loading so a broken config file can still be fixed.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:       "get <key>",
			Short:     "Print a saved value",
			Args:      cobra.ExactArgs(1),
			ValidArgs: config.Keys(),
			RunE: func(cmd *cobra.Command, args []string) error {
				_, cfg, err := loadConfig()
				if err != nil {
					return err
				}
				v, err := cfg.Get(args[0])
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), v)
				return err
			},
		},
		&cobra.Command{
			Use:       "set <key> <value>",
			Short:     "Save a value",
			Args:      cobra.ExactArgs(2),
			ValidArgs: config.Keys(),
			RunE: func(cmd *cobra.Command, args []string) error {
				path, cfg, err := loadConfig()
				if err != nil {
					return err
				}
				if err := cfg.Set(args[0], args[1]); err != nil {
					return err
				}
				return config.Save(path, cfg)
			},
		},
		&cobra.Command{
			Use:   "path",
			Short: "Print the config file location",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				path, err := config.Path(os.Getenv)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
				return err
			},
		},
	)
	return cmd
}

// loadConfig loads the config for editing. If the file is unreadable the error
// is returned; `wthr config path` shows where to fix it by hand.
func loadConfig() (string, config.Config, error) {
	path, err := config.Path(os.Getenv)
	if err != nil {
		return "", config.Config{}, err
	}
	cfg, err := config.Load(path)
	return path, cfg, err
}
