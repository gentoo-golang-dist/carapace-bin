package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-spec/pkg/macro"
	"github.com/spf13/cobra"
)

var macrosCmd = &cobra.Command{
	Use:   "macros",
	Short: "",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		macros, err := macro.Scan(args[0])
		if err != nil {
			return err
		}

		m, err := json.Marshal(macros)
		if err != nil {
			return err
		}

		fmt.Println(string(m))
		return nil
	},
}

func init() {
	carapace.Gen(macrosCmd).Standalone()

	rootCmd.AddCommand(macrosCmd)
}
