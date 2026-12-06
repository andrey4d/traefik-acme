/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"
	"traefik-acme/internal/certificate"
	"traefik-acme/internal/scheduler"

	"github.com/spf13/cobra"
)

// cronCmd represents the cron command
var cronCmd = &cobra.Command{
	Use:   "cron",
	Short: "Schedule checking for new certificates",
	Long:  `Schedule get certificates from acme.json file and save them to the specified directory.`,
	RunE:  Cron,
}

func init() {
	rootCmd.AddCommand(cronCmd)
	cronCmd.Flags().StringP("dir", "d", "certs", "output certificates dir")
	cronCmd.Flags().StringP("interval", "t", "1h", "interval between checks")
}

func Cron(cmd *cobra.Command, args []string) error {
	log.Info("cron called")

	outDir, err := cmd.Flags().GetString("dir")
	if err != nil {
		return fmt.Errorf("can't parse output dir: %w", err)
	}
	interval, err := cmd.Flags().GetString("interval")
	if err != nil {
		return fmt.Errorf("can't parse interval: %w", err)
	}
	log.Debug("cron", "interval", interval)
	log.Debug("cron output dir", "dir", outDir)

	ti, err := time.ParseDuration(interval)
	if err != nil {
		return fmt.Errorf("can't parse cron interval: %w", err)
	}
	sch := scheduler.New(log, certificate.CheckFile(acmeFile, outDir), ti)

	sch.Start()
	return nil
}
