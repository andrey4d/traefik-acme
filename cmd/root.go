/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"log/slog"

	"github.com/spf13/cobra"

	"traefik-acme/internal/logger"
)

// log is initialized in rootCmd's PersistentPreRunE.
var log logger.Logger

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "traefik-acme",
	Short: "Convert traefik acme.json to certificates",
	Long:  `Convert traefik acme.json to certificates.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

// initLogger creates the slog logger from the --log-level flag.
func initLogger(_ *cobra.Command, _ []string) error {
	level, err := rootCmd.PersistentFlags().GetString("log-level")
	if err != nil {
		return fmt.Errorf("read log level: %w", err)
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return fmt.Errorf("invalid log level %q: %w", level, err)
	}
	log = logger.Logger(slog.New(
		slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}),
	))
	return nil
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.traefik-acme.yaml)")
	rootCmd.PersistentPreRunE = initLogger
	rootCmd.PersistentFlags().StringP("input", "i", "acme/acme.json", "Input file (acme/acme.json)")
	rootCmd.PersistentFlags().StringP("log-level", "", "info", "Log level: debug, info, warn or error")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	// rootCmd.Flags().StringP("input", "i", "acme/acme.json", "Input file (acme/acme.json)")

}
