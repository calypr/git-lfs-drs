//go:build !drs
// +build !drs

package drs

import (
	"github.com/git-lfs/git-lfs/v3/config"
)

// Enabled returns true if the DRS feature is enabled via config gate only.
func Enabled(cfg *config.Configuration) bool {
	if cfg != nil && cfg.Git != nil {
		val := cfg.Git.Bool("lfs.drs.enabled", false)
		return val
	}
	return false
}
