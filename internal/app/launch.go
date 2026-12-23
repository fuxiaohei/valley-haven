package app

import (
	"strconv"
	"strings"
)

// launchMode is the entry point chosen on the command line. The default is the
// title screen; --sandbox and --game skip it for development, screenshots and
// direct session launches.
type launchMode uint8

const (
	launchTitle launchMode = iota
	launchSandbox
	launchGame
)

// launchOptions are the command-line switches Valleyhaven understands. Unknown
// arguments are ignored so engine/test flags can sit beside them.
type launchOptions struct {
	Mode    launchMode
	Seed    uint64
	SeedSet bool
	Save    string
}

// parseLaunchArgs parses the supported command-line launch switches:
//
//	--sandbox[=SEED]   enter sandbox directly (ephemeral unless --save is given)
//	--game[=SEED]      start a new game directly (autosaves to "autosave")
//	--seed=SEED        seed for a new sandbox/game session
//	--save=SLOT        load SLOT directly, or create it when combined with a mode
//
// Both --flag=value and "--flag value" forms are accepted.
func parseLaunchArgs(args []string) launchOptions {
	var opts launchOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			continue
		}
		name, value, hasValue := strings.Cut(arg[2:], "=")
		takeValue := func() (string, bool) {
			if hasValue {
				return strings.TrimSpace(value), true
			}
			if i+1 < len(args) {
				next := strings.TrimSpace(args[i+1])
				if next != "" && !strings.HasPrefix(next, "-") {
					i++
					return next, true
				}
			}
			return "", false
		}
		setSeed := func(v string) {
			if n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64); err == nil && n != 0 {
				opts.Seed = n
				opts.SeedSet = true
			}
		}
		switch name {
		case "sandbox":
			opts.Mode = launchSandbox
			if hasValue {
				setSeed(value)
			} else if i+1 < len(args) {
				if n, err := strconv.ParseUint(strings.TrimSpace(args[i+1]), 10, 64); err == nil && n != 0 {
					opts.Seed = n
					opts.SeedSet = true
					i++
				}
			}
		case "game":
			opts.Mode = launchGame
			if hasValue {
				setSeed(value)
			} else if i+1 < len(args) {
				if n, err := strconv.ParseUint(strings.TrimSpace(args[i+1]), 10, 64); err == nil && n != 0 {
					opts.Seed = n
					opts.SeedSet = true
					i++
				}
			}
		case "seed":
			if v, ok := takeValue(); ok {
				setSeed(v)
			}
		case "save":
			if v, ok := takeValue(); ok {
				opts.Save = strings.TrimSpace(v)
			}
		}
	}
	return opts
}
