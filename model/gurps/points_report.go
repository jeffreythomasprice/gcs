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
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/richardwilkes/gcs/v5/model/fxp"
)

// PointsBreakdownReport mirrors PointsBreakdown with explicit JSON tags so the CLI output is stable.
type PointsBreakdownReport struct {
	Ancestry      fxp.Int `json:"ancestry"`
	Attributes    fxp.Int `json:"attributes"`
	Advantages    fxp.Int `json:"advantages"`
	Disadvantages fxp.Int `json:"disadvantages"`
	Quirks        fxp.Int `json:"quirks"`
	Skills        fxp.Int `json:"skills"`
	Spells        fxp.Int `json:"spells"`
}

// PointsReport is the per-file payload emitted by PrintPointsJSON.
type PointsReport struct {
	Path        string                `json:"path"`
	TotalPoints fxp.Int               `json:"total_points"`
	Spent       fxp.Int               `json:"spent"`
	Unspent     fxp.Int               `json:"unspent"`
	Breakdown   PointsBreakdownReport `json:"breakdown"`
}

// PrintPointsJSON loads each of the given character sheet files and writes a JSON array of PointsReport
// values to w (one entry per successfully-loaded sheet). Per-file load errors are written to stderr; the
// returned error is the first load failure encountered (or any error from writing JSON to w).
func PrintPointsJSON(w io.Writer, paths ...string) error {
	reports := make([]PointsReport, 0, len(paths))
	var firstErr error
	for _, p := range paths {
		entity, err := NewEntityFromFile(os.DirFS(filepath.Dir(p)), filepath.Base(p))
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %s\n", p, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		pb := entity.PointsBreakdown()
		reports = append(reports, PointsReport{
			Path:        p,
			TotalPoints: entity.TotalPoints,
			Spent:       pb.Total(),
			Unspent:     entity.UnspentPoints(),
			Breakdown: PointsBreakdownReport{
				Ancestry:      pb.Ancestry,
				Attributes:    pb.Attributes,
				Advantages:    pb.Advantages,
				Disadvantages: pb.Disadvantages,
				Quirks:        pb.Quirks,
				Skills:        pb.Skills,
				Spells:        pb.Spells,
			},
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(reports); err != nil {
		return err
	}
	return firstErr
}
