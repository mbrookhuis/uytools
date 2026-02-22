package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"uytools/internal/api"
	"uytools/pkg/logger"
)

var (
	pkgName string
	pkgFunc string
)

// createPkgCmd represents the createPackage command
var createPkgCmd = &cobra.Command{
	Use:   "createPackage",
	Short: "Creates a new package via API",
	Long:  `uytools createPackage sends a request to the content management API to initialize a new package.`,
	// The Run function is the actual execution logic
	Run: func(cmd *cobra.Command, args []string) {
		logger.Log.Infof("Creating package with Name: %s and Function: %s", pkgName, pkgFunc)

		// Here you would call your api.ExecuteRequest() logic
	},
}

func init() {
	// Add the command to the root
	rootCmd.AddCommand(createPkgCmd)

	// Define flags: (variable pointer, long name, short name, default value, description)
	createPkgCmd.Flags().StringVarP(&pkgName, "name", "n", "", "Name of the package (required)")
	createPkgCmd.Flags().StringVarP(&pkgFunc, "function", "f", "", "Function of the package (required)")

	// Mark flags as required to ensure user provides them
	createPkgCmd.MarkFlagRequired("name")
	createPkgCmd.MarkFlagRequired("function")
}

func init() {
	createPkgCmd.Flags().StringVarP(&pkgName, "name", "n", "", "Name of the package")
	createPkgCmd.Flags().StringVarP(&pkgFunc, "function", "f", "", "Function of the package")
	createPkgCmd.MarkFlagRequired("name")
	rootCmd.AddCommand(createPkgCmd)
}

func lookupProject(label string) {
	client := api.Client{BaseURL: viper.GetString("api_url"), Token: sessionToken}

	var response api.ProjectLookupResponse
	endpoint := fmt.Sprintf("/contentmanagement/lookupProject?projectLabel=%s", label)

	err := client.ExecuteRequest("GET", endpoint, nil, &response)
	if err != nil {
		log.Errorf("Lookup failed: %v", err)
		return
	}

	if response.Success {
		log.Infof("Found Project: %s (ID: %d)", response.Result.Name, response.Result.ID)
	} else {
		log.Warnf("API returned success: false. Msg: %s", response.Error)
	}
}
