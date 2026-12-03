package types

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/base"
)

// A class definition may say when saved copies of the type go stale:
//
//	stale_before = "6.8.0:dencun"
//
// means copies written by a version before 6.8.0, for blocks at or after the dencun fork, are
// thrown away and fetched again (older blocks keep their copies). The generated StaleBefore
// method hands the rule to the cache.

// HasStaleRule returns true if the class definition has a stale_before setting.
func (s *Structure) HasStaleRule() bool {
	return s.StaleBefore != ""
}

// StaleVersion is the version part of stale_before (X.Y.Z).
func (s *Structure) StaleVersion() string {
	version, _, _ := strings.Cut(s.StaleBefore, ":")
	return version
}

// StaleFork is the fork part of stale_before (a name from chifra's known blocks).
func (s *Structure) StaleFork() string {
	_, fork, _ := strings.Cut(s.StaleBefore, ":")
	return fork
}

var staleVersionRegex = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// validateStaleRule reports a stale_before setting that can't work, so a mistake stops goMaker
// instead of quietly turning the check off.
func (s *Structure) validateStaleRule() error {
	if !s.HasStaleRule() {
		return nil
	}
	version, fork, found := strings.Cut(s.StaleBefore, ":")
	if !found || !staleVersionRegex.MatchString(version) || fork == "" {
		return fmt.Errorf("stale_before in %s must look like \"6.8.0:dencun\", got %q", s.Class, s.StaleBefore)
	}
	if !base.IsKnownBlockName(fork) {
		return fmt.Errorf("stale_before in %s names an unknown fork %q (see chifra's pkg/base/known_blocks.go)", s.Class, fork)
	}
	if !s.IsCachable() || s.IsMarshalOnly() || s.IsFilenameCache() {
		return fmt.Errorf("stale_before in %s needs a type that is cached by block (cache_type = \"cacheable\")", s.Class)
	}
	if !s.IsCacheAsGroup() && !s.hasMember("blockNumber") {
		return fmt.Errorf("stale_before in %s needs a blockNumber field", s.Class)
	}
	return nil
}

func (s *Structure) hasMember(name string) bool {
	for _, m := range s.Members {
		if m.Name == name {
			return true
		}
	}
	return false
}
