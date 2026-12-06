/*
 *   Copyright (c) 2026 Andrey andrey4d.dev@gmail.com
 *   All rights reserved.
 */
package certificate

import (
	"fmt"
	"traefik-acme/internal/logger"
	"traefik-acme/internal/resolver"
)

func GetCertificates(lg logger.Logger, filename string, outDir string) error {
	lg.Debug("Read file", "name", filename)
	// Load the ACME configuration from a JSON file
	certResolvers, err := resolver.Load(filename)
	if err != nil {
		return fmt.Errorf("load acme file: %w", err)
	}

	for resolverName, r := range certResolvers {
		lg.Info("Found resolver", "name", resolverName, "email", r.Account.Email)
		for _, crt := range r.GetCerts() {
			lg.Info("Certificate found", "domain", crt.Domain)

			if err := resolver.Save(crt, outDir); err != nil {
				return fmt.Errorf("save certificate for %q: %w", crt.Domain, err)
			}
		}
	}

	return nil
}
