package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/update"
)

func newUpdateCmd(version, userAgent string) *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update wthr to the latest release",
		Long: "Downloads the latest release from GitHub, checks its SHA-256 checksum and replaces this binary.\n" +
			"If a package manager installed wthr, prints the command to update it with instead.",
		Example: `wthr update
wthr update --check`,
		Args: cobra.NoArgs,
		// Doesn't need settings or a config file.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			c := update.New(userAgent)

			latest, err := c.Latest(cmd.Context())
			if err != nil {
				return err
			}
			if !update.Newer(version, latest) {
				if version == "dev" {
					fmt.Fprintf(out, "This is a development build; the latest release is %s.\n", latest)
				} else {
					fmt.Fprintf(out, "wthr %s is up to date.\n", version)
				}
				return nil
			}
			if check {
				fmt.Fprintf(out, "wthr %s is available (you have %s). Run `wthr update` to install it.\n", latest, version)
				return nil
			}

			exe, err := os.Executable()
			if err != nil {
				return fmt.Errorf("find this binary: %w", err)
			}
			if resolved, err := filepath.EvalSymlinks(exe); err == nil {
				exe = resolved
			}
			if manager, how := update.ManagedBy(exe); manager != "" {
				fmt.Fprintf(out, "wthr %s is available, but this copy is managed by %s.\nTo update: %s\n", latest, manager, how)
				return nil
			}

			fmt.Fprintf(out, "Downloading wthr %s…\n", latest)
			bin, err := c.Download(cmd.Context(), latest)
			if err != nil {
				return err
			}
			if err := update.Replace(exe, bin); err != nil {
				return err
			}
			fmt.Fprintf(out, "Updated wthr %s → %s (%s).\n", version, latest, exe)
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "only report whether an update is available")
	return cmd
}
