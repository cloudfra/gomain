// Copyright 2022 Jeremy Edwards
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gomain

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

const runResultEnv = "GOMAIN_TEST_RUN_RESULT"

// TestRunExitCode runs itself in a child process, since Run ends the process
// when the MainFunc fails.
func TestRunExitCode(t *testing.T) {
	if result := os.Getenv(runResultEnv); result != "" {
		Run(func(func()) error {
			if result == "fail" {
				return errors.New("failed")
			}
			return nil
		}, Config{})
		return
	}
	for result, want := range map[string]int{"succeed": 0, "fail": 1} {
		t.Run(result, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestRunExitCode$") //nolint:gosec // Runs this test binary.
			cmd.Env = append(os.Environ(), runResultEnv+"="+result)
			output, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil {
				t.Fatalf("cannot start the child process, %s", err)
			}
			if got := cmd.ProcessState.ExitCode(); got != want {
				t.Errorf("exit code = %d, want %d, output:\n%s", got, want, output)
			}
		})
	}
}
