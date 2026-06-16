package cli

import (
	"github.com/spf13/cobra"
)

// newListCmd builds the "list" command, which prints every currency supported
// by the provider.
func newListCmd(d *deps) *cobra.Command {
	return &cobra.Command{
		Use:           "list",
		Short:         "List currencies supported by the provider",
		SilenceUsage:  true,
		SilenceErrors: false,
		RunE: func(cmd *cobra.Command, _ []string) error {
			list, err := d.provider.ListCurrencies(cmd.Context())
			if err != nil {
				// The provider already annotates the operation; don't repeat it.
				return err
			}

			d.out.Currencies(list)

			return nil
		},
	}
}
