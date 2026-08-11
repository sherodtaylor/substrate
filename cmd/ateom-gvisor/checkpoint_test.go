//go:build linux

// Copyright 2026 Google LLC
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

package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestCaptureCompleteSentinel_RoundTrip pins the retry marker for #818:
// gVisor's checkpoint destroys the sandbox, so a retried CheckpointWorkload
// must be able to tell "the images on disk are a completed capture" from "no
// capture happened yet".
func TestCaptureCompleteSentinel_RoundTrip(t *testing.T) {
	dir := t.TempDir()

	if captureComplete(dir) {
		t.Fatal("captureComplete = true on a fresh dir, want false")
	}
	if err := markCaptureComplete(dir); err != nil {
		t.Fatalf("markCaptureComplete: %v", err)
	}
	if !captureComplete(dir) {
		t.Fatal("captureComplete = false after markCaptureComplete, want true")
	}
}

// TestListSnapshotFiles_ExcludesSentinel verifies the capture-complete
// sentinel never leaks into the snapshot file set atelet ships to object
// storage: a restore must see exactly the runsc images.
func TestListSnapshotFiles_ExcludesSentinel(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"checkpoint.img", "pages.img", "pages_meta.img"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	if err := markCaptureComplete(dir); err != nil {
		t.Fatalf("markCaptureComplete: %v", err)
	}

	files, err := listSnapshotFiles(dir)
	if err != nil {
		t.Fatalf("listSnapshotFiles: %v", err)
	}
	want := []string{"checkpoint.img", "pages.img", "pages_meta.img"}
	if !slices.Equal(files, want) {
		t.Errorf("listSnapshotFiles = %v, want %v", files, want)
	}
}
