package cmd

import (
	"github.com/spf13/cobra"
)

var (
	delName string
	force   bool
)

var deletePkgCmd = &cobra.Command{
	Use:   "deletePackage",
	Short: "Deletes a package",
	Run: func(cmd *cobra.Command, args []string) {
		// This goes to the file as DEBUG and screen as INFO (based on config)
		logger.Infof("Attempting to delete package: %s", delName)

		if force {
			logger.Warn("Force flag detected. Proceeding with caution.")
		}

		// Logic to call api.DoRequest with DELETE method here...
	},
}

func init() {
	deletePkgCmd.Flags().StringVarP(&delName, "name", "n", "", "Package to delete")
	deletePkgCmd.Flags().BoolVar(&force, "force", false, "Force deletion")
	deletePkgCmd.MarkFlagRequired("name")

	rootCmd.AddCommand(deletePkgCmd)
}
