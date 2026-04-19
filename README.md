# GURPS Character Sheet

[![Go Reference](https://pkg.go.dev/badge/github.com/richardwilkes/gcs/v5.svg)](https://pkg.go.dev/github.com/richardwilkes/gcs/v5)
[![Go Report Card](https://goreportcard.com/badge/github.com/richardwilkes/gcs/v5)](https://goreportcard.com/report/github.com/richardwilkes/gcs/v5)

GURPS[^1] Character Sheet (GCS) is a stand-alone, interactive, character sheet editor that allows you to build
characters for the [GURPS Fourth Edition](http://www.sjgames.com/gurps) roleplaying game system.

GCS relies on another project of mine, [Unison](https://github.com/richardwilkes/unison),
for the UI and OS integration. The [prerequisites](https://github.com/richardwilkes/unison/blob/main/README.md) are
therefore the same as for that project. Once you have the prerequistes, you can build GCS by running the build script:
`./build.sh`. Add a `-h` to see available options.

[^1]: GURPS is a trademark of Steve Jackson Games, and its rules and art are copyrighted by Steve Jackson Games. All
rights are reserved by Steve Jackson Games. This game aid is the original creation of Richard A. Wilkes and is
released for free distribution, and not for resale, under the permissions granted in the
[Steve Jackson Games Online Policy](http://www.sjgames.com/general/online_policy.html).

## Scripting from the command line

In addition to launching the editor, the `gcs` binary supports several headless flags that perform an action
and exit. These are useful for shell scripts and CI.

The pre-existing flags `--convert`, `--sync`, and `--text <template>` are documented in `gcs --help`. Three
additional flags are described below.

### `--validate` — check that a sheet would open in the editor

```sh
gcs --validate path/to/character.gcs another.gcs
```

Prints one line per file (`<path>\tok` or `<path>\tinvalid: <reason>`) and exits non-zero if any file failed
to load. "Loads cleanly" is the same check the editor performs when opening a sheet — JSON parse plus a
data-format version range check.

### `--points` — report points spent vs. allocated as JSON

```sh
gcs --points path/to/character.gcs | jq '.[0] | {total_points, spent, unspent}'
```

Emits a JSON array, one object per file, with the total point budget, the sum of points spent (broken down
by Ancestry / Attributes / Advantages / Disadvantages / Quirks / Skills / Spells), and the unspent
remainder. A negative `unspent` means the character is over-budget. Sample output:

```json
[
  {
    "path": "path/to/character.gcs",
    "total_points": 250,
    "spent": 247.5,
    "unspent": 2.5,
    "breakdown": {
      "ancestry": 0,
      "attributes": 80,
      "advantages": 50,
      "disadvantages": -25,
      "quirks": -5,
      "skills": 100,
      "spells": 0
    }
  }
]
```

### `--pdf` — export sheets to PDF

```sh
gcs --pdf --pdf-out ./pdfs path/to/character.gcs another.gcs
```

Writes one PDF per input sheet into the directory given by `--pdf-out` (defaults to the current directory).
Output filenames are derived from the input basename.

PDF rendering reuses the editor's layout pipeline, which depends on the same
[Unison](https://github.com/richardwilkes/unison) UI toolkit used by the desktop app — so a display server
is required. On a headless Linux host, wrap the call:

```sh
xvfb-run gcs --pdf --pdf-out ./pdfs character.gcs
```
