package cmd

import (
	"flag"
	"uytools/pkg/logger"

	"github.com/spf13/cobra"
)

var (
	Server       string
	NoReboot     bool
	NoDryRun     bool
	ForceReboot  bool
	ApplyConfig  bool
	UpdateScript bool
	PostScript   string
	ConfigFile   string
)

var updateSystem = &cobra.Command{
	Use:   "systemUpdate",
	Short: "Update the given system",
	Long:  `uytools systemupdate Update the given system.`,
	// The Run function is the actual execution logic
	Run: func(cmd *cobra.Command, args []string) {
		logger.Log.Infof("Update system: %s and Function: %s", pkgName, pkgFunc)

		// Here you would call your api.ExecuteRequest() logic
	},
}

func init() {
	flag.StringVar(&Server, "s", "not_set", "name of the server to receive config update. Required")
	flag.BoolVar(&NoReboot, "n", false, "Do not reboot server after patching or supportpack upgrade. Default: reboot when needed")
	flag.BoolVar(&NoDryRun, "d", false, "Do not run a dry run before performing a SP migration. Default: perform dryrun")
	flag.BoolVar(&ForceReboot, "f", false, "Force a reboot server after patching or supportpack upgrade. Default: reboot when needed")
	flag.BoolVar(&ApplyConfig, "c", false, "Apply configuration after and before patching. Default: no config update")
	flag.BoolVar(&UpdateScript, "u", false, "Execute the server specific _begin and _end scripts. Default: no scripts are being executed")
	flag.StringVar(&PostScript, "p", "no_script_given", "Execute given script on the SUSE Manger Server when system_update has finished")
	flag.StringVar(&ConfigFile, "i", "not_set", "Configuration file containing the needed configuration. Default: configsm.yaml in the directory where updateServer has been started.")
	flag.Parse()
}
