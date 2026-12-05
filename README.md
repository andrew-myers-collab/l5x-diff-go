# l5x-diff-go

[![ci](https://github.com/andrew-myers-collab/l5x-diff-go/actions/workflows/ci.yml/badge.svg)](https://github.com/andrew-myers-collab/l5x-diff-go/actions/workflows/ci.yml)

A PLC change request needs a clear list of what changed in the logic. A plain text diff of two L5X (XML) exports is noisy: rung numbers shift when one rung is inserted, attribute order moves between exports, and CDATA wraps every comment. `l5x-diff-go` reads two full controller L5X exports, matches tags, programs, routines, rungs, ST lines, and alarms by name and by content, and prints one record per real change. It is a Go port of the Python tool `l5x-diff`, with the same rule codes, the same report formats, and the same exit codes. The report lists differences only. It does not replace a review and does not prove that a change is safe.

## Quick start

Go 1.22 or newer. Standard library only, so there is nothing to install.

```
go run . demo
go run . diff samples/line_v1.L5X samples/line_v2.L5X
```

Other commands:

```
go run . diff OLD.L5X NEW.L5X --format md --out CHANGES.md
go run . diff OLD.L5X NEW.L5X --format json --only rung,line
go run . summary OLD.L5X NEW.L5X --format json
go run . codes
go test ./...
```

Options of `diff`: `--format text|md|json`, `--out FILE`, `--ignore-comments` (drops D023), `--ignore-descriptions` (drops D004, D012, D016), `--only KINDS` (comma list of `controller,tag,program,routine,rung,line,alarm,datatype,aoi`).

Exit codes (`diff` and `summary`): `0` no change record, `1` at least one change record, `2` usage error or a file that is not readable as L5X (D090). `codes` always exits 0. `demo` exits 0 when the two sample compares give the expected result.

## Sample output

`go run . diff samples/line_v1.L5X samples/line_v2.L5X` (exit code 1):

```
old: line_v1.L5X  sha256 b28e04259706  rev 33.01  controller DEMO_PLC1
new: line_v2.L5X  sha256 861e794a14f0  rev 34.01  controller DEMO_PLC1
old sha256: b28e0425970623de9be08364f516a6714eb3ae1f828861f8d6cfd35bc2c5b44b
new sha256: 861e794a14f099e79626f139c07294f301dd5aba51695bfd563e4f4c0f5cb3d1

[controller]
D001 tag      Aux_Run   added  BOOL
D002 tag      Old_Spare   removed  BOOL
D003 tag      Line_Speed   DataType changed  INT -> DINT
D004 tag      HMI_Setpoint   description changed  "Line speed setpoint from HMI" -> "Line speed setpoint from operator panel"
D005 tag      Motor_Run   name changed  motor_run -> Motor_Run
D030 alarm    Tank_Level_Alm   H changed  "Tank level high" -> "Tank level high - check inlet valve"
D031 alarm    Tank_Level_Alm   LLEnabled changed  false -> true
D040 datatype Recipe_Data   added
D050 controller DEMO_PLC1   SoftwareRevision changed  33.01 -> 34.01

[MainProgram/Calc]
D025 line     MainProgram/Calc line - -> 4   added  Calc_Done := 1;
D027 line     MainProgram/Calc line 0 -> 0   text changed  "Line_Rate := Line_Speed * 2;" -> "Line_Rate := Line_Speed * 3;"

[MainProgram/Diag]
D013 routine  MainProgram/Diag   added  RLL

[MainProgram/MainRoutine]
D020 rung     MainProgram/MainRoutine rung - -> 2   added  XIC(Line_Enable)ONS(Start_Storage)OTE(Start_Pulse);
D021 rung     MainProgram/MainRoutine rung 5 -> -   removed  XIC(Old_Spare)OTE(Spare_Out);
D022 rung     MainProgram/MainRoutine rung 4 -> 5   text changed  +Aux_Run -Motor_Run
D023 rung     MainProgram/MainRoutine rung 3 -> 4   comment changed  "Guard check" -> "Guard door check before start"
D024 rung     MainProgram/MainRoutine rung 6 -> 8   moved

[MainProgram/OldTest]
D014 routine  MainProgram/OldTest   removed  RLL

[Packaging]
D012 program  Packaging   description changed  "Case packer" -> "Case packer and labeler"

changes: 19 (added 5, removed 3, changed 10, moved 1)
```

This output is byte-for-byte the same as the output of the original (see `golden/planted/diff.txt`). `samples/line_v1_reformatted.L5X` has the same content as `line_v1.L5X` with reversed attribute order, mixed CDATA and plain text, and extra whitespace; the diff of the two files gives `changes: 0` and exit 0. `go run . demo` prints both compares.

## What the tool reads

All other elements are ignored.

- Root `RSLogix5000Content`: `SchemaRevision`, `SoftwareRevision`, `TargetType` (must be `Controller`).
- `Controller@Name`, `ProcessorType`, `MajorRev`, `MinorRev`.
- `DataTypes/DataType@Name` and `AddOnInstructionDefinitions/AddOnInstructionDefinition@Name` (names only).
- `Tags/Tag` in controller scope and program scope: `Name`, `TagType`, `DataType`, `AliasFor`, `ExternalAccess`, child `Description`.
- Alarm tags (`ALARM_DIGITAL`, `ALARM_ANALOG`): `Data[@Format="Alarm"]`, `AlarmAnalogParameters` attributes `HHEnabled`, `HEnabled`, `LEnabled`, `LLEnabled`, and `AlarmConfig/Messages/Message@Type` with child `Text`.
- `Programs/Program@Name` with `Description`, and `Routines/Routine@Name@Type`.
- `RLLContent/Rung@Number` with `Comment` and `Text`; `STContent/Line@Number`.
- `FBD` and `SFC` routines: the SHA-256 of the canonical XML (C14N 2.0, text stripped) of the content element.

Safety: a file with `<!DOCTYPE` or `<!ENTITY`, a file over 50 MB, a file that is not UTF-8, bad XML, a wrong root, or a `TargetType` other than `Controller` gives D090 and exit 2. The tool never resolves DTDs or entities and never writes an L5X file.

## Code table

| Code | Kind | Meaning |
|---|---|---|
| D001 | tag | tag added |
| D002 | tag | tag removed |
| D003 | tag | tag attribute changed (one record per field: `TagType`, `DataType`, `AliasFor`, `ExternalAccess`) |
| D004 | tag | tag description changed |
| D005 | tag | tag name changed only in letter case |
| D010 | program | program added |
| D011 | program | program removed |
| D012 | program | program description changed |
| D013 | routine | routine added |
| D014 | routine | routine removed |
| D015 | routine | routine type changed (no rung compare then) |
| D016 | routine | routine description changed |
| D020 | rung | rung added |
| D021 | rung | rung removed |
| D022 | rung | rung text changed; detail lists `+operand` (only in new) and `-operand` (only in old) |
| D023 | rung | rung comment changed |
| D024 | rung | rung moved (same text, new position); an ST line move also uses D024 with kind `line` |
| D025 | line | ST line added |
| D026 | line | ST line removed |
| D027 | line | ST line changed |
| D028 | routine | FBD or SFC content changed (hash compare) |
| D030 | alarm | alarm message text changed (one record per message type) |
| D031 | alarm | alarm limit enable changed (one record per limit) |
| D040 | datatype | data type added or removed (`field` is `added` or `removed`) |
| D041 | aoi | add-on instruction added or removed (`field` is `added` or `removed`) |
| D050 | controller | controller attribute changed (`SoftwareRevision`, `ProcessorType`, `MajorRev`, `MinorRev`) |
| D090 | file | file not readable as L5X; exit 2, no report |

## Design notes

- Layout: `main.go` is the command line and the demo (the samples are embedded with `go:embed`, so the demo runs from any folder). `internal/l5x` holds the reader (`reader.go`, `xmltree.go`), the canonical XML hash (`canon.go`), the sequence matcher (`seqmatch.go`), rung alignment (`align.go`), operands (`operands.go`), the compare (`compare.go`), and the reports (`report.go`).
- Alignment: rungs and ST lines are matched by normalized text with a port of the longest-match algorithm of Python `difflib.SequenceMatcher` (no junk function; for the character ratio, the "popular item" rule for 200 or more characters is kept). A replaced pair with a character ratio of 0.5 or more is D022 or D027; below 0.5 it is a remove plus an add. A remove and an add with equal text in one routine become one D024, matched in old-number order.
- XML: `encoding/xml` reads tokens into a small element tree with text and tail, in the style of ElementTree. Literal whitespace in attribute values becomes a space before the parse, as an XML 1.0 parser does.
- Canonical hash: the writer sorts attributes, writes empty elements as start and end tags, strips text outside `xml:space="preserve"`, drops comments, and uses the C14N escapes. The edge golden case checks that the hash prefix is the same as in the original.
- JSON: keys are sorted (struct field order and sorted map keys), indent is 2 spaces, and each non-ASCII character is written as a `\u` escape, so the bytes are the same as the original report.
- Normalization, case rules, and operand detail are as in the original: text is stripped and each run of whitespace becomes one space; names match without letter case; identifiers that are not directly followed by `(` are operands.

## Differences from the original

- Not ported: `tools/gen_samples.py` (the sample generator). The samples are copied from the original into `samples/`, so its determinism test is not ported either.
- Added: the `demo` command (required for each port). The original has no `demo` command; its CI runs `diff` on the samples.
- Command-line parsing is hand-written: long options can come before or after the file names, and `--opt=value` works, but the prefix abbreviations of Python `argparse` (for example `--form`) are not accepted, and the help text is different.
- D090 messages for XML syntax errors and file read errors come from the Go library, so the text after the file name can differ. The code, the exit code, and the empty report are the same.
- An XML declaration with an encoding other than UTF-8 (for example ISO-8859-1) gives D090 here. The original reads it.
- A failed `--out` write gives a message and exit 2. The original stops with a Python traceback and exit 1.
- Namespaced elements or attributes inside FBD or SFC content can give a different hash than the original. L5X exports do not use XML namespaces there.
- Letter-case folding uses Go `strings.ToLower`; for a few special Unicode letters it can differ from Python `str.lower`.
- No rule was left out: all codes D001 to D090 are ported.

## Limits

- L5K text exports are not read.
- Partial exports (program, routine, or rung exports) are refused; only `TargetType="Controller"` is read.
- No rename detection: a rename shows as a remove plus an add.
- No user-defined data type (UDT) member diff and no AOI internals; only names added or removed.
- FBD and SFC: whole-routine hash compare only, no detail.
- Tag initial values (`Data` other than the alarm configuration) are not compared.
- No three-way merge, no HTML report, no writing or merging of L5X files.
- No connection to a controller or to vendor software.
- Rungs in added or removed routines are not listed one by one.

## Tests

`go test ./...` runs the golden tests (16 outputs of the original in `golden/`, see `golden/README.md`), one or more rule tests per code, input and option tests for exit code 2, the `--out` file, and the demo.

## References

- Logix 5000 Controllers Import/Export Reference Manual, publication 1756-RM014 (element and attribute names only).
- W3C Extensible Markup Language (XML) 1.0, Fifth Edition (2008); W3C Canonical XML 2.0 (2013).
- Python `difflib` documentation (SequenceMatcher), for the alignment rules that the port keeps.

All data is synthetic. L5X is a vendor export format; this project is not affiliated with any vendor.

## License

MIT. See `LICENSE`.
