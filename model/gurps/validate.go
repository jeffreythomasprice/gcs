// Copyright (c) 1998-2025 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package gurps

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ValidateSheets attempts to load each of the given character sheet files (extension SheetExt) and reports
// per-file status to w. A non-nil error is returned if any file failed to load; the returned error is the
// first failure encountered. Files whose extension is not SheetExt are skipped and noted in the report.
func ValidateSheets(w io.Writer, paths ...string) error {
	var firstErr error
	for _, p := range paths {
		if !strings.EqualFold(filepath.Ext(p), SheetExt) {
			fmt.Fprintf(w, "%s\tskipped (not a %s file)\n", p, SheetExt)
			continue
		}
		if _, err := NewEntityFromFile(os.DirFS(filepath.Dir(p)), filepath.Base(p)); err != nil {
			fmt.Fprintf(w, "%s\tinvalid: %s\n", p, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		fmt.Fprintf(w, "%s\tok\n", p)
	}
	return firstErr
}
