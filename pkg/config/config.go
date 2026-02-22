package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Config matches the structure of your yaml file
type SumanInfo struct {
	Server   string `mapstructure:"server"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Timeout  int    `mapstructure:"timeout"`
}

type SMTPInfo struct {
	Sendmail  bool     `mapstructure:"sendmail"`
	Receivers []string `mapstructure:"receivers"`
	Sender    string   `mapstructure:"sender"`
	Server    string   `mapstructure:"server"`
}

type DirsInfo struct {
	LogDir          string `mapstructure:"log_dir"`
	ScriptsDir      string `mapstructure:"scripts_dir"`
	UpdateScriptDir string `mapstructure:"update_script_dir"`
}

type LoglevelInfo struct {
	File   string `mapstructure:"file"`
	Screen string `mapstructure:"screen"`
}

type ErrorHandlingInfo struct {
	Script        string `mapstructure:"script"`
	Update        string `mapstructure:"update"`
	Spmig         string `mapstructure:"spmig"`
	Configupdate  string `mapstructure:"configupdate"`
	Reboot        string `mapstructure:"reboot"`
	TimeoutPassed string `mapstructure:"timeout_passed"`
}

type SpMigrationProjectInfo struct {
	SpMigrationProjectTarget map[string]interface{} `mapstructure:",inline"`
}

type SpMigrationInfo struct {
	SpMigrationTarget string `mapstructure:"link,omitempty"`
}

type ExceptionSpInfo struct {
	ExceptionSpTarget []string `mapstructure:"link,omitempty"`
}

type MaintenanceInfo struct {
	WaitBetweenSystems int                    `mapstructure:"wait_between_systems"`
	ExcludeForPatch    []string               `mapstructure:"exclude_for_patch"`
	SpMigrationProject map[string]interface{} `mapstructure:"sp_migration_project"`
	SpMigration        map[string]interface{} `mapstructure:"sp_migration"`
	ExceptionSp        map[string]interface{} `mapstructure:"exception_sp"`
}

type Config struct {
	Suman         SumanInfo         `mapstructure:"suman"`
	SMTP          SMTPInfo          `mapstructure:"smtp"`
	Dirs          DirsInfo          `mapstructure:"dirs"`
	Loglevel      LoglevelInfo      `mapstructure:"loglevel"`
	ErrorHandling ErrorHandlingInfo `mapstructure:"error_handling"`
	Maintenance   MaintenanceInfo   `mapstructure:"maintenance"`
}

// UpdateScript
type UpdateScript struct {
	BeginScript BeginScript `mapstructure:"begin,omitempty"`
	EndScript   EndScript   `mapstructure:"end,omitempty"`
}

type BeginScript struct {
	TimeOut  int      `mapstructure:"timeout"`
	Commands []string `mapstructure:"commands,omitempty"`
	State    []string `mapstructure:"state,omitempty"`
}

type EndScript struct {
	TimeOut  int      `mapstructure:"timeout"`
	Commands []string `mapstructure:"commands,omitempty"`
	State    []string `mapstructure:"state,omitempty"`
}

// Global instance to be accessed by other packages
var AppConfig Config

// LoadConfig reads the file and unmarshals it into the AppConfig struct
func LoadConfig(path string) error {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("error reading config file: %w", err)
	}

	if err := viper.Unmarshal(&AppConfig); err != nil {
		return fmt.Errorf("unable to decode into struct: %w", err)
	}

	return nil
}
