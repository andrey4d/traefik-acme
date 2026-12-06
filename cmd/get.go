/*
 *   Copyright (c) 2026 Andrey andrey4d.dev@gmail.com
 *   All rights reserved.
 */
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"traefik-acme/internal/certificate"
)

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get certificates from acme.json file and save them to the specified directory",
	RunE:  Get,
}

func init() {
	rootCmd.AddCommand(getCmd)
	getCmd.Flags().StringP("dir", "d", "certs", "output certificates dir")
}

func Get(cmd *cobra.Command, args []string) error {
	outDir, err := cmd.Flags().GetString("dir")
	if err != nil {
		return fmt.Errorf("can't parse output dir: %w", err)
	}
	if err := certificate.GetCertificates(log, acmeFile, outDir); err != nil {
		return fmt.Errorf("get certificate error: %w", err)
	}
	return nil
}
