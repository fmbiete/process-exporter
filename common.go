package common

import (
	"fmt"
	"time"
)

type (
	ProcAttributes struct {
		Name      string
		Cmdline   []string
		Cgroups   []string
		Username  string
		PID       int
		StartTime time.Time
	}

	MatchNamer interface {
		// MatchAndName returns false if the match failed, otherwise
		// true and the resulting name.
		MatchAndName(ProcAttributes) (bool, string)
		fmt.Stringer
	}

	// MatchNamerWithSMaps extends MatchNamer with per-match smaps collection
	// behavior.
	MatchNamerWithSMaps interface {
		MatchNamer
		MatchAndNameAndSMaps(ProcAttributes) (bool, string, bool)
	}
)
