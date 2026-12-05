# Golden files

Each folder holds the input files of one case and the outputs of the original Python tool
`l5x-diff` (Python 3.14, standard library) for the same inputs. The tests in `main_test.go`
run the port with the same arguments and compare its output with these files (text compare,
CR LF read as LF). The expected values were not written by hand.

| Case | Inputs | What it covers |
|---|---|---|
| `clean` | `line_v1.L5X`, `line_v1_reformatted.L5X` | Same content with reversed attributes, mixed CDATA, extra whitespace: no record, exit 0 |
| `planted` | `line_v1.L5X`, `line_v2.L5X` | The 19 planted changes of the original samples, in text, Markdown, JSON, and summary form, exit 1 |
| `filtered` | `line_v1.L5X`, `line_v2.L5X` | `--only`, `--ignore-comments`, and `--ignore-descriptions` |
| `edge` | `edge_old.L5X`, `edge_new.L5X` | Synthetic edge case written for this port: FBD hash change (D028), SFC with only layout changes (no record), routine type change (D015), rung moves with comment changes, a rung over 200 characters, ST moves and changes, alarm limits and messages, program-scope tags, letter-case matches, a non-ASCII character in JSON, a `\|` in Markdown cells |
| `codes` | none | The code table |

Commands used to make the outputs (run in the folder of the original, with `G` set to this folder):

```
python -m l5x_diff diff    $G/clean/line_v1.L5X $G/clean/line_v1_reformatted.L5X --format json > clean/diff.json
python -m l5x_diff diff    $G/clean/line_v1.L5X $G/clean/line_v1_reformatted.L5X              > clean/diff.txt
python -m l5x_diff summary $G/clean/line_v1.L5X $G/clean/line_v1_reformatted.L5X              > clean/summary.txt
python -m l5x_diff diff    $G/planted/line_v1.L5X $G/planted/line_v2.L5X [--format json|md]   > planted/diff.{txt,json,md}
python -m l5x_diff summary $G/planted/line_v1.L5X $G/planted/line_v2.L5X [--format json]      > planted/summary.{txt,json}
python -m l5x_diff diff --only rung,line --ignore-comments --format json $G/filtered/line_v1.L5X $G/filtered/line_v2.L5X > filtered/diff.json
python -m l5x_diff diff --ignore-descriptions $G/filtered/line_v1.L5X $G/filtered/line_v2.L5X --only tag,program,routine > filtered/diff.txt
python -m l5x_diff diff    $G/edge/edge_old.L5X $G/edge/edge_new.L5X [--format json|md]       > edge/diff.{txt,json,md}
python -m l5x_diff summary $G/edge/edge_old.L5X $G/edge/edge_new.L5X [--format json]          > edge/summary.{txt,json}
python -m l5x_diff codes > codes/codes.txt
```

All data is synthetic.
