package cli

import (
	"errors"
	"testing"
)

// TestIsTaskFailurePinsPresetContinuation pins which outcomes
// --continue-on-error is allowed to skip in `run preset`: only a task that ran
// and failed. An interrupt is the user asking for the whole run to stop, a
// timeout is the run's own limit expiring, and the rest describe a problem the
// next preset entry would hit as well, so none of them may be treated as "run
// the next task anyway".
func TestIsTaskFailurePinsPresetContinuation(t *testing.T) {
	plain := errors.New("boom")
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"task failure", exitErrorf(ExitTask, "task %q finished with failure", "t"), true},
		{"interrupt", exitErrorf(ExitInterrupted, "interrupted"), false},
		{"timeout", exitErrorf(ExitTimeout, "task timed out"), false},
		{"usage", exitErrorf(ExitUsage, "task %q not found", "t"), false},
		{"resource", exitErrorf(ExitResource, "load resource"), false},
		{"controller", exitErrorf(ExitController, "connect controller"), false},
		{"pretask", exitErrorf(ExitPretask, "pretask failed"), false},
		{"internal", withExitCode(ExitInternal, plain), false},
		{"unwrapped", plain, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isTaskFailure(tc.err); got != tc.want {
				t.Errorf("isTaskFailure(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
