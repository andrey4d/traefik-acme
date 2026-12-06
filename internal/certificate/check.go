package certificate

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"traefik-acme/internal/logger"
)

type fileSignature struct {
	modTime time.Time
	size    int64
	inode   uint64
}

func sigFromInfo(info os.FileInfo) fileSignature {
	s := fileSignature{
		modTime: info.ModTime(),
		size:    info.Size(),
	}

	// Unix-специфично: Sys() возвращает *syscall.Stat_t
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		s.inode = st.Ino
	}
	return s
}

func (s fileSignature) Equal(o fileSignature) bool {
	return s.modTime.Equal(o.modTime) && s.size == o.size && s.inode == o.inode
}

func CheckFile(acmeFile, outDir string) func(logger.Logger) error {
	var last fileSignature
	return func(log logger.Logger) error {
		info, err := os.Stat(acmeFile)
		if err != nil {
			log.Warn("file read error", "filename", acmeFile, "error", err)
			return err
		}
		sig := sigFromInfo(info)
		if sig.Equal(last) {
			log.Info("file not modify", "filename", acmeFile, "size", info.Size())
			return nil
		}
		if err := GetCertificates(log, acmeFile, outDir); err != nil {
			return fmt.Errorf("get certificates from %q: %w", acmeFile, err)
		}
		last = sig
		return nil
	}
}
