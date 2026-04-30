//go:build drs
// +build drs

package drs

import (
	"testing"

	"github.com/git-lfs/git-lfs/v3/config"
)

func TestEnabled_Default(t *testing.T) {
	cfg := config.NewFrom(config.Values{})
	if !Enabled(cfg) {
		t.Errorf("Expected DRS to be enabled by default (build tag or config gate)")
	}
}

func TestEnabled_ConfigGate(t *testing.T) {
	cfg := config.NewFrom(config.Values{
		Git: map[string][]string{
			"lfs.drs.enabled": {"true"},
		},
	})
	t.Logf("lfs.drs.enabled: %v", cfg.Git.Bool("lfs.drs.enabled", false))
	if !Enabled(cfg) {
		t.Errorf("Expected DRS to be enabled when lfs.drs.enabled=true in config")
	}
}
