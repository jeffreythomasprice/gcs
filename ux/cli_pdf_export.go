// Copyright (c) 1998-2025 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package ux

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/richardwilkes/gcs/v5/model/gurps"
	"github.com/richardwilkes/toolbox/v2/xfilepath"
	"github.com/richardwilkes/toolbox/v2/xos"
	"github.com/richardwilkes/unison"
)

// ExportSheetsToPDF renders each of the given .gcs files to a PDF in outDir (default: current directory).
// PDF output filenames are derived from the input basename. This function does not return: it spins up the
// unison runtime (required by the PDF rendering pipeline) and exits the process when done. The exit code
// is 0 on full success or 1 if any file failed to load or export.
func ExportSheetsToPDF(paths []string, outDir string) {
	if outDir == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		xos.ExitWithMsg(err.Error())
	}
	unison.Start(
		unison.StartupFinishedCallback(func() {
			// A hidden 1x1 unison window is created so the canvas/font pipeline is initialized;
			// see cmd/genpkg/main.go for the same pattern. The window is never made visible.
			if _, err := unison.NewWindow(""); err != nil {
				xos.ExitWithMsg(err.Error())
			}
			unison.InvokeTask(func() {
				code := 0
				for _, p := range paths {
					entity, loadErr := gurps.NewEntityFromFile(os.DirFS(filepath.Dir(p)), filepath.Base(p))
					if loadErr != nil {
						fmt.Fprintf(os.Stderr, "%s: %s\n", p, loadErr)
						code = 1
						continue
					}
					outPath := filepath.Join(outDir, xfilepath.SanitizeName(xfilepath.BaseName(p))+".pdf")
					if exportErr := newPageExporter(entity).exportAsPDFFile(outPath); exportErr != nil {
						fmt.Fprintf(os.Stderr, "%s: %s\n", p, exportErr)
						code = 1
						continue
					}
					fmt.Printf("wrote %s\n", outPath)
				}
				xos.Exit(code)
			})
		}),
	)
}
