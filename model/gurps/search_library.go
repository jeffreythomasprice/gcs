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
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/richardwilkes/toolbox/v2/errs"
	"github.com/richardwilkes/toolbox/v2/xfilepath"
)

// Search type selectors accepted by ParseSearchTypes and --search-type.
const (
	SearchTypeTraits             = "traits"
	SearchTypeTraitModifiers     = "trait-modifiers"
	SearchTypeSkills             = "skills"
	SearchTypeSpells             = "spells"
	SearchTypeEquipment          = "equipment"
	SearchTypeEquipmentModifiers = "equipment-modifiers"
	SearchTypeNotes              = "notes"
	SearchTypeTemplates          = "templates"
)

var searchTypeValues = []string{
	SearchTypeTraits,
	SearchTypeTraitModifiers,
	SearchTypeSkills,
	SearchTypeSpells,
	SearchTypeEquipment,
	SearchTypeEquipmentModifiers,
	SearchTypeNotes,
	SearchTypeTemplates,
}

// SearchResult is a single matched item emitted by SearchLibraryFiles. Data holds the fully-loaded item (*Trait,
// *Skill, etc.) and is serialized via its normal JSON tags.
type SearchResult struct {
	Type       string `json:"type"`
	SourceFile string `json:"source_file"`
	Container  string `json:"container,omitzero"`
	Data       any    `json:"data"`
}

// ParseSearchTypes parses a comma-separated list of search type names into a set used by SearchLibraryFiles. An
// empty input yields an empty set, which SearchLibraryFiles treats as "include everything".
func ParseSearchTypes(csv string) (map[string]bool, error) {
	result := make(map[string]bool)
	if strings.TrimSpace(csv) == "" {
		return result, nil
	}
	valid := make(map[string]bool, len(searchTypeValues))
	for _, v := range searchTypeValues {
		valid[v] = true
	}
	for _, raw := range strings.Split(csv, ",") {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if !valid[name] {
			return nil, errs.Newf("unknown --search-type value %q (valid: %s)", name, strings.Join(searchTypeValues, ", "))
		}
		result[name] = true
	}
	return result, nil
}

// SearchLibraryFiles walks the supplied paths (or every configured library when paths is empty), loads each
// supported library file, and writes a JSON array of SearchResult values to w for every item whose name, local
// notes, user description (traits), markdown (notes), or tags contain query (case-insensitive; empty matches
// everything). typeFilter restricts which kinds of items are considered; an empty set admits all kinds.
// Per-file load errors are written to stderr; the returned error is the first load/write failure encountered.
func SearchLibraryFiles(w io.Writer, query string, typeFilter map[string]bool, paths []string) error {
	roots := paths
	if len(roots) == 0 {
		for _, lib := range GlobalSettings().Libraries().List() {
			if p := strings.TrimSpace(lib.PathOnDisk); p != "" {
				roots = append(roots, p)
			}
		}
	}
	if len(roots) == 0 {
		return errs.New("no paths to search and no configured libraries were found")
	}

	unique, err := xfilepath.UniquePaths(roots...)
	if err != nil {
		return err
	}

	searchable := map[string]bool{
		TraitsExt:             true,
		TraitModifiersExt:     true,
		SkillsExt:             true,
		SpellsExt:             true,
		EquipmentExt:          true,
		EquipmentModifiersExt: true,
		NotesExt:              true,
		TemplatesExt:          true,
	}

	seen := make(map[string]bool)
	var files []string
	for _, p := range unique {
		info, statErr := os.Stat(p)
		if statErr != nil {
			fmt.Fprintf(os.Stderr, "%s: %s\n", p, statErr)
			continue
		}
		if info.IsDir() {
			_ = filepath.WalkDir(p, func(fp string, d iofs.DirEntry, walkErr error) error { //nolint:errcheck // continue past per-entry errors
				if walkErr != nil {
					return nil
				}
				name := d.Name()
				if d.IsDir() {
					if fp != p && strings.HasPrefix(name, ".") {
						return iofs.SkipDir
					}
					return nil
				}
				if searchable[strings.ToLower(filepath.Ext(name))] {
					abs, absErr := filepath.Abs(fp)
					if absErr != nil {
						abs = fp
					}
					if !seen[abs] {
						seen[abs] = true
						files = append(files, abs)
					}
				}
				return nil
			})
		} else {
			if !searchable[strings.ToLower(filepath.Ext(p))] {
				fmt.Fprintf(os.Stderr, "%s: unsupported extension, skipped\n", p)
				continue
			}
			abs, absErr := filepath.Abs(p)
			if absErr != nil {
				abs = p
			}
			if !seen[abs] {
				seen[abs] = true
				files = append(files, abs)
			}
		}
	}
	slices.Sort(files)

	lcQuery := strings.ToLower(query)
	results := make([]SearchResult, 0)
	var firstErr error
	for _, fp := range files {
		if loadErr := loadAndMatch(&results, fp, typeFilter, lcQuery); loadErr != nil {
			fmt.Fprintf(os.Stderr, "%s: %s\n", fp, loadErr)
			if firstErr == nil {
				firstErr = loadErr
			}
		}
	}

	if err = json.MarshalWrite(w, results, jsontext.WithIndent("  ")); err != nil {
		return err
	}
	if _, err = w.Write([]byte{'\n'}); err != nil {
		return err
	}
	return firstErr
}

func typeAllowed(typeFilter map[string]bool, name string) bool {
	if len(typeFilter) == 0 {
		return true
	}
	return typeFilter[name]
}

func loadAndMatch(results *[]SearchResult, absPath string, typeFilter map[string]bool, lcQuery string) error {
	fsys := os.DirFS(filepath.Dir(absPath))
	base := filepath.Base(absPath)
	switch strings.ToLower(filepath.Ext(absPath)) {
	case TraitsExt:
		if !typeAllowed(typeFilter, SearchTypeTraits) {
			return nil
		}
		rows, err := NewTraitsFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendTraitMatches(results, absPath, rows, lcQuery)
	case TraitModifiersExt:
		if !typeAllowed(typeFilter, SearchTypeTraitModifiers) {
			return nil
		}
		rows, err := NewTraitModifiersFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendTraitModifierMatches(results, absPath, rows, lcQuery)
	case SkillsExt:
		if !typeAllowed(typeFilter, SearchTypeSkills) {
			return nil
		}
		rows, err := NewSkillsFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendSkillMatches(results, absPath, rows, lcQuery)
	case SpellsExt:
		if !typeAllowed(typeFilter, SearchTypeSpells) {
			return nil
		}
		rows, err := NewSpellsFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendSpellMatches(results, absPath, rows, lcQuery)
	case EquipmentExt:
		if !typeAllowed(typeFilter, SearchTypeEquipment) {
			return nil
		}
		rows, err := NewEquipmentFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendEquipmentMatches(results, absPath, rows, lcQuery)
	case EquipmentModifiersExt:
		if !typeAllowed(typeFilter, SearchTypeEquipmentModifiers) {
			return nil
		}
		rows, err := NewEquipmentModifiersFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendEquipmentModifierMatches(results, absPath, rows, lcQuery)
	case NotesExt:
		if !typeAllowed(typeFilter, SearchTypeNotes) {
			return nil
		}
		rows, err := NewNotesFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendNoteMatches(results, absPath, rows, lcQuery)
	case TemplatesExt:
		if !typeAllowed(typeFilter, SearchTypeTemplates) {
			return nil
		}
		tmpl, err := NewTemplateFromFile(fsys, base)
		if err != nil {
			return err
		}
		appendTraitMatches(results, absPath, tmpl.Traits, lcQuery)
		appendSkillMatches(results, absPath, tmpl.Skills, lcQuery)
		appendSpellMatches(results, absPath, tmpl.Spells, lcQuery)
		appendEquipmentMatches(results, absPath, tmpl.Equipment, lcQuery)
		appendNoteMatches(results, absPath, tmpl.Notes, lcQuery)
	}
	return nil
}

func textMatches(lcQuery string, fields, tags []string) bool {
	if lcQuery == "" {
		return true
	}
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), lcQuery) {
			return true
		}
	}
	for _, t := range tags {
		if strings.Contains(strings.ToLower(t), lcQuery) {
			return true
		}
	}
	return false
}

func appendTraitMatches(results *[]SearchResult, source string, rows []*Trait, lcQuery string) {
	Traverse(func(t *Trait) bool {
		if textMatches(lcQuery, []string{t.Name, t.LocalNotes, t.UserDesc}, t.Tags) {
			*results = append(*results, SearchResult{
				Type:       "trait",
				SourceFile: source,
				Container:  traitParentPath(t),
				Data:       t,
			})
		}
		return false
	}, false, false, rows...)
}

func appendTraitModifierMatches(results *[]SearchResult, source string, rows []*TraitModifier, lcQuery string) {
	Traverse(func(m *TraitModifier) bool {
		if textMatches(lcQuery, []string{m.Name, m.LocalNotes}, m.Tags) {
			*results = append(*results, SearchResult{
				Type:       "trait_modifier",
				SourceFile: source,
				Container:  traitModifierParentPath(m),
				Data:       m,
			})
		}
		return false
	}, false, false, rows...)
}

func appendSkillMatches(results *[]SearchResult, source string, rows []*Skill, lcQuery string) {
	Traverse(func(s *Skill) bool {
		if textMatches(lcQuery, []string{s.Name, s.LocalNotes}, s.Tags) {
			*results = append(*results, SearchResult{
				Type:       "skill",
				SourceFile: source,
				Container:  skillParentPath(s),
				Data:       s,
			})
		}
		return false
	}, false, false, rows...)
}

func appendSpellMatches(results *[]SearchResult, source string, rows []*Spell, lcQuery string) {
	Traverse(func(s *Spell) bool {
		if textMatches(lcQuery, []string{s.Name, s.LocalNotes}, s.Tags) {
			*results = append(*results, SearchResult{
				Type:       "spell",
				SourceFile: source,
				Container:  spellParentPath(s),
				Data:       s,
			})
		}
		return false
	}, false, false, rows...)
}

func appendEquipmentMatches(results *[]SearchResult, source string, rows []*Equipment, lcQuery string) {
	Traverse(func(e *Equipment) bool {
		if textMatches(lcQuery, []string{e.Name, e.LocalNotes}, e.Tags) {
			*results = append(*results, SearchResult{
				Type:       "equipment",
				SourceFile: source,
				Container:  equipmentParentPath(e),
				Data:       e,
			})
		}
		return false
	}, false, false, rows...)
}

func appendEquipmentModifierMatches(results *[]SearchResult, source string, rows []*EquipmentModifier, lcQuery string) {
	Traverse(func(m *EquipmentModifier) bool {
		if textMatches(lcQuery, []string{m.Name, m.LocalNotes}, m.Tags) {
			*results = append(*results, SearchResult{
				Type:       "equipment_modifier",
				SourceFile: source,
				Container:  equipmentModifierParentPath(m),
				Data:       m,
			})
		}
		return false
	}, false, false, rows...)
}

func appendNoteMatches(results *[]SearchResult, source string, rows []*Note, lcQuery string) {
	Traverse(func(n *Note) bool {
		// Notes have no Name/Tags; MarkDown serves as both identity and description.
		if textMatches(lcQuery, []string{n.MarkDown}, nil) {
			*results = append(*results, SearchResult{
				Type:       "note",
				SourceFile: source,
				Container:  noteParentPath(n),
				Data:       n,
			})
		}
		return false
	}, false, false, rows...)
}

func joinParents(parts []string) string {
	slices.Reverse(parts)
	return strings.Join(parts, " / ")
}

func traitParentPath(t *Trait) string {
	var parts []string
	for p := t.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func traitModifierParentPath(m *TraitModifier) string {
	var parts []string
	for p := m.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func skillParentPath(s *Skill) string {
	var parts []string
	for p := s.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func spellParentPath(s *Spell) string {
	var parts []string
	for p := s.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func equipmentParentPath(e *Equipment) string {
	var parts []string
	for p := e.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func equipmentModifierParentPath(m *EquipmentModifier) string {
	var parts []string
	for p := m.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.Name)
	}
	return joinParents(parts)
}

func noteParentPath(n *Note) string {
	var parts []string
	for p := n.Parent(); p != nil; p = p.Parent() {
		parts = append(parts, p.MarkDown)
	}
	return joinParents(parts)
}
