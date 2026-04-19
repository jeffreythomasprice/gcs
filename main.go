// Copyright (c) 1998-2025 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/richardwilkes/gcs/v5/early"
	"github.com/richardwilkes/gcs/v5/model/gurps"
	"github.com/richardwilkes/gcs/v5/ux"
	"github.com/richardwilkes/toolbox/v2/i18n"
	"github.com/richardwilkes/toolbox/v2/xflag"
	"github.com/richardwilkes/toolbox/v2/xos"
	"github.com/richardwilkes/toolbox/v2/xslog"
	"github.com/richardwilkes/toolbox/v2/xterm"
	"github.com/richardwilkes/unison"
)

func main() {
	early.Configure()
	ux.LoadLanguageSetting()
	unison.AttachConsole()
	xflag.SetUsage(nil, ux.AppDescription(), i18n.Text("[file]..."))
	savedUsage := flag.CommandLine.Usage
	flag.CommandLine.Usage = func() {
		savedUsage()
		var w *xterm.AnsiWriter
		switch out := flag.CommandLine.Output().(type) {
		case *xterm.AnsiWriter:
			w = out
		default:
			w = xterm.NewAnsiWriter(out)
		}
		w.WriteString(i18n.Text("Translations dir: "))
		w.Blue()
		w.WriteString(i18n.Dir)
		w.Reset()
		w.WriteByte('\n')
	}

	// Look for a settings file co-located with the executable and prefer that over the one in the app data dir.
	settingsName := xos.AppCmdName + "_prefs.json"
	gurps.SettingsPath = filepath.Join(xos.AppDataDir(true), settingsName)
	if dir, err := xos.AppDir(); err == nil {
		settingsPath := filepath.Join(dir, settingsName)
		if xos.FileExists(settingsPath) {
			gurps.SettingsPath = settingsPath
		}
	}
	flag.StringVar(&gurps.SettingsPath, "settings", gurps.SettingsPath, i18n.Text("The `file` to load settings from and store them into"))

	textTmplPath := flag.String("text", "", i18n.Text("Export sheets using the specified text template `file`"))

	convertFiles := flag.Bool("convert", false, i18n.Text("Convert all files specified on the command line to the current data format. If a directory is specified, it will be traversed recursively and all files found will be converted. After all files have been processed, GCS will exit"))

	syncSheetsAndTemplates := flag.Bool("sync", false, fmt.Sprintf(i18n.Text("Syncs all character sheet (%s) and template (%s) files specified on the command line with their library sources. If a directory is specified, it will be traversed recursively and all files found will be converted. After all files have been processed, GCS will exit"), gurps.SheetExt, gurps.TemplatesExt))

	validateSheets := flag.Bool("validate", false, fmt.Sprintf(i18n.Text("Validate the specified %s files (load them as the editor would) and exit. Exits non-zero if any file fails to load."), gurps.SheetExt))

	pointsReport := flag.Bool("points", false, fmt.Sprintf(i18n.Text("Print a JSON points report (total / spent / unspent, with per-category breakdown) for the specified %s files and exit."), gurps.SheetExt))

	pdfExport := flag.Bool("pdf", false, fmt.Sprintf(i18n.Text("Export the specified %s files to PDF and exit. Pair with --pdf-out to choose the output directory. Requires a display server; on a headless host, run via xvfb-run."), gurps.SheetExt))

	pdfOutDir := flag.String("pdf-out", "", i18n.Text("`Directory` to write PDFs into when --pdf is set. Defaults to the current directory."))

	searchQuery := flag.String("search", "", i18n.Text("Search library files for items whose name, local notes, user description, markdown, or tags contain the given `substring` (case-insensitive). Emits matched records as JSON. When no paths are supplied, searches all configured libraries."))

	searchTypes := flag.String("search-type", "", i18n.Text("Comma-separated `types` to include when --search is active (traits, trait-modifiers, skills, spells, equipment, equipment-modifiers, notes, templates). Defaults to all."))

	searchOut := flag.String("search-out", "", i18n.Text("Write --search JSON results to this `file` instead of stdout."))

	var logCfg xslog.Config
	logCfg.AddFlags()

	xflag.AddVersionFlags()

	xflag.Parse()
	fileList := flag.Args()

	ux.PathToLog = logCfg.RotatorCfg.Path

	ux.RegisterKnownFileTypes()
	gurps.GlobalSettings() // Here to force early initialization

	modes := map[string]bool{
		"--convert":  *convertFiles,
		"--sync":     *syncSheetsAndTemplates,
		"--text":     *textTmplPath != "",
		"--validate": *validateSheets,
		"--points":   *pointsReport,
		"--pdf":      *pdfExport,
		"--search":   *searchQuery != "",
	}
	var active []string
	for name, on := range modes {
		if on {
			active = append(active, name)
		}
	}
	if len(active) > 1 {
		xos.ExitWithMsg(fmt.Sprintf(i18n.Text("Cannot specify more than one of these flags at a time: %v"), active))
	}

	switch {
	case *convertFiles:
		if err := gurps.Convert(fileList...); err != nil {
			xos.ExitWithMsg(err.Error())
		}
	case *syncSheetsAndTemplates:
		if err := gurps.SyncSheetsAndTemplates(fileList...); err != nil {
			xos.ExitWithMsg(err.Error())
		}
	case *textTmplPath != "":
		if len(fileList) == 0 {
			xos.ExitWithMsg(i18n.Text("No files to process."))
		}
		if err := gurps.ExportSheets(*textTmplPath, fileList); err != nil {
			xos.ExitWithMsg(err.Error())
		}
	case *validateSheets:
		if len(fileList) == 0 {
			xos.ExitWithMsg(i18n.Text("No files to process."))
		}
		if err := gurps.ValidateSheets(os.Stdout, fileList...); err != nil {
			xos.Exit(1)
		}
	case *pointsReport:
		if len(fileList) == 0 {
			xos.ExitWithMsg(i18n.Text("No files to process."))
		}
		if err := gurps.PrintPointsJSON(os.Stdout, fileList...); err != nil {
			xos.Exit(1)
		}
	case *pdfExport:
		if len(fileList) == 0 {
			xos.ExitWithMsg(i18n.Text("No files to process."))
		}
		ux.ExportSheetsToPDF(fileList, *pdfOutDir) // Never returns
	case *searchQuery != "":
		types, err := gurps.ParseSearchTypes(*searchTypes)
		if err != nil {
			xos.ExitWithMsg(err.Error())
		}
		out := io.Writer(os.Stdout)
		if *searchOut != "" {
			f, createErr := os.Create(*searchOut)
			if createErr != nil {
				xos.ExitWithMsg(createErr.Error())
			}
			defer func() {
				if closeErr := f.Close(); closeErr != nil {
					xos.ExitWithMsg(closeErr.Error())
				}
			}()
			out = f
		}
		if err = gurps.SearchLibraryFiles(out, *searchQuery, types, fileList); err != nil {
			xos.Exit(1)
		}
	default:
		ux.Start(fileList) // Never returns
	}
	xos.Exit(0)
}
