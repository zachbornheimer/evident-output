package main

import (
	"regexp"
	"strings"
	"time"
)

const (
	defaultToolDeadline = 30 * time.Second
	toolNameMaxLen      = 64
	maxFrameBytes       = 8 << 20
)

var toolNameRE = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)

var faultHook func(toolName string)

func isRemotePath(p string) bool {
	lower := strings.ToLower(p)
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "git+") ||
		strings.HasPrefix(lower, "ssh://") ||
		(strings.Contains(lower, "://") && !strings.HasPrefix(lower, "file://"))
}
