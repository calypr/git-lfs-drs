//go:build drs
// +build drs

package drs

import (
	"github.com/git-lfs/git-lfs/v3/config"
)

// Enabled returns true if the DRS feature is enabled (build tag or config gate).
func Enabled(cfg *config.Configuration) bool {
	if cfg != nil && cfg.Git != nil {
		if cfg.Git.Bool("lfs.drs.enabled", false) {
			return true
		}
	}
	return true
}
