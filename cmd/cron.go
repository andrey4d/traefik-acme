/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"time"
	"traefik-acme/internal/logger"
	"traefik-acme/internal/scheduler"

	"github.com/spf13/cobra"
)

// cronCmd represents the cron command
var cronCmd = &cobra.Command{
	Use:   "cron",
	Short: "Schedule checking for new certificates",
	Long:  `Schedule the script to run at regular intervals. For example, to run every 5 minutes, you can use the following command:`,
	RunE:  Cron,
}

func init() {
	rootCmd.AddCommand(cronCmd)
	cronCmd.Flags().StringP("dir", "d", "certs", "output certificates dir")
	cronCmd.Flags().StringP("interval", "t", "1h", "interval between checks")
}

func Cron(cmd *cobra.Command, args []string) error {
	log.Info("cron called")

	outDir, _ := cmd.Flags().GetString("dir")
	interval, _ := cmd.Flags().GetString("interval")

	log.Debug("cron", "interval", interval)
	log.Debug("cron output dir", "dir", outDir)

	ti, err := time.ParseDuration(interval)
	if err != nil {
		return fmt.Errorf("can't parse cron interval: %w", err)
	}
	sch := scheduler.New(log, checkFile, acmeFile, ti)

	sch.Start()
	return nil
}

func checkFile(log logger.Logger, filePath string) error {
	log.Info("call checkFile", "filename", filePath)
	// Здесь можно добавить
	info, err := os.Stat(filePath)
	if err != nil {
		log.Error("ошибка чтения", "filename", filePath, "error", err)
		return err
	}
	log.Info("file info", "filename", filePath, "size", info.Size())
	return nil
}
