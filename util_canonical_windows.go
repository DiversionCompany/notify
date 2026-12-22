// Copyright (c) 2014-2015 The Notify Authors. All rights reserved.
// Use of this source code is governed by the MIT license that can be
// found in the LICENSE file.

//go:build windows
// +build windows

package notify

import (
	"os"
	"path/filepath"
)

// canonical returns p as a clean absolute path, and fails if p does not exist.
// It keeps links and volume mount points: Windows follows them by itself, and
// ReadDirectoryChangesW reports events under the watched path.
func canonical(p string) (string, error) {
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}
