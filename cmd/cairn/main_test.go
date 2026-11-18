package main

import (
	"bytes"
	"strings"
	"testing"

	version "github.com/Macthoir/cairn-durable-agent-execution/pkg/version"
)

var flagtests = []struct {
	name         string
	args         []string
	wantExitCode int
	wantStdout   string
	wantStderr   string
}{
	{
		name:         "success with version flag",
		args:         []string{"version"},
		wantExitCode: 0,
		wantStdout:   version.Version + "\n",
		wantStderr:   "",
	},
	{
		name:         "fail with blank flag",
		args:         []string{""},
		wantExitCode: 2,
		wantStdout:   "",
		wantStderr:   "Usage:",
	},
	{
		name:         "fail with composite flag",
		args:         []string{"version", "unknown"},
		wantExitCode: 2,
		wantStdout:   "",
		wantStderr:   "Usage:",
	},
	{
		name:         "fail with unknown flag",
		args:         []string{"unknown"},
		wantExitCode: 2,
		wantStdout:   "",
		wantStderr:   "Usage:",
	},
	{
		name:         "fail with no args",
		args:         []string{},
		wantExitCode: 2,
		wantStdout:   "",
		wantStderr:   "Usage:",
	},
}

func TestRun(t *testing.T) {
	for _, tt := range flagtests {
		t.Run(tt.name, func(t *testing.T) {
			var outBuf, errBuf bytes.Buffer
			exitCode := run(tt.args, &outBuf, &errBuf)
			if exitCode != tt.wantExitCode {
				t.Errorf("exit code = %d, want %d", exitCode, tt.wantExitCode)
			}
			if outBuf.String() != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", outBuf.String(), tt.wantStdout)
			}
			if strings.Contains(errBuf.String(), tt.wantStderr) == false {
				t.Errorf("stderr = %q, want %q", errBuf.String(), tt.wantStderr)
			}
			if tt.wantStderr == "" && errBuf.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errBuf.String())
			}
		})
	}
}
