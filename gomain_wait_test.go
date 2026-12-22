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
	"syscall"
	"testing"
	"time"
)

func TestRunInteractiveInternalWaitsForMainFuncAfterSignal(t *testing.T) {
	errStop := errors.New("cannot stop")
	stopping := make(chan struct{})
	release := make(chan struct{})
	sigCh := make(chan os.Signal, 1)
	done := make(chan error, 1)
	go func() {
		done <- runInteractiveInternal(func(wait func()) error {
			wait()
			close(stopping)
			<-release
			return errStop
		}, sigCh, Config{})
	}()

	sigCh <- syscall.SIGTERM
	<-stopping
	select {
	case err := <-done:
		t.Fatalf("runInteractiveInternal() returned %v while the MainFunc was still stopping", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	if err := <-done; !errors.Is(err, errStop) {
		t.Errorf("runInteractiveInternal() = %v, want %v", err, errStop)
	}
}
