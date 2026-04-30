//go:build !drs
// +build !drs

package drs

import (
	"testing"

	"github.com/git-lfs/git-lfs/v3/config"
)

func TestEnabledStub_Disabled(t *testing.T) {
	cfg := config.NewFrom(config.Values{
		Git: map[string][]string{
			"lfs.drs.enabled": {"false"},
		},
	})
	t.Logf("lfs.drs.enabled: %v", cfg.Git.Bool("lfs.drs.enabled", false))
	if Enabled(cfg) {
		t.Errorf("Expected DRS to be disabled when lfs.drs.enabled=false in config")
	}
}
