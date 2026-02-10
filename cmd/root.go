/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"go-manage-files/internal/service"
	cfgsvc "go-manage-files/internal/service/config"
	"go-manage-files/internal/tui"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "go-manage-files",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	var userConfigDir string
	if runtime.GOOS == "darwin" {
		userHomeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("error initializing: %v", err)
			os.Exit(1)
		}
		userConfigDir = filepath.Join(userHomeDir, ".config")
	} else {
		configDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Printf("error initializing: %v", err)
			os.Exit(1)
		}
		userConfigDir = configDir
	}

	opt, err := cfgsvc.WithConfigFileTypePrompt(tui.PromptConfigFileType)
	if err != nil {
		fmt.Printf("error initializing: %v", err)
		os.Exit(1)
	}

	configSvc, err := cfgsvc.NewConfigService(
		userConfigDir,
		".go-manage-files",
		"config",
		opt,
	)
	if err != nil {
		fmt.Printf("error initializing: %v", err)
		os.Exit(1)
	}
	service.InitConfigServiceStore(configSvc)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.go-manage-files.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
