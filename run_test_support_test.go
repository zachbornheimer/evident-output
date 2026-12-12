package evo

// initRun builds a Run
// It lives in a test file because every caller is a package evo test: production never compiles it.
func initRun(cfg Config, t ...tuning) *Run {
	var tune tuning
	if len(t) > 0 {
		tune = t[0]
	}
	return openRun(cfg, tune)
}

// swapLookupEnv replaces the process-environment facade. The test that races it injects a map instead of
// os.Setenv and restores through the returned function.
func swapLookupEnv(fn func(string) string) func() {
	lookupEnvMu.Lock()
	prev := lookupEnvFn
	lookupEnvFn = fn
	lookupEnvMu.Unlock()
	return func() {
		lookupEnvMu.Lock()
		lookupEnvFn = prev
		lookupEnvMu.Unlock()
	}
}
