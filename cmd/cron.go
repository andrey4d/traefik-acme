/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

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
	cronCmd.Flags().StringP("interval", "i", "1h", "interval between checks")
}

func Cron(cmd *cobra.Command, args []string) error {
	fmt.Println("cron called")
	return nil
}
