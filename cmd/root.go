package cmd

import (
	"github.com/spf13/cobra"
	"uytools/pkg/logger"
)

var rootCmd = &cobra.Command{
	Use: "uytools",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		logger.Log.Fatal(err)
	}
}
