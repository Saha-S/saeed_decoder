# art-decoder (Go)

This file contains two versions:

1. **Version 1 (Summary)**: quick orientation.
2. **Version 2 (Complete Manual)**: full setup and manual testing guide.

---

## Version 1 — Summary

### What it is

`art-decoder` is a Go CLI that decodes and encodes compact text-art patterns.

### Core behavior

- Default mode: decode
- Optional mode: encode (`--encode`)
- Optional multiline mode: (`--multiline`) using literal `\n`
- Invalid input prints `Error`

### Structure

- `app/` production code
- `learning/` personal learning materials
- `review/` reviewer-facing docs
- `docs/` internal cheat sheet / flow notes
- `examples/` small usage examples

### Fast run

```bash
cd app
go run ./cmd "[5 #][5 -_]-[5 #]"
```

Expected:

```text
#####-_-_-_-_-_-#####
```

---

## Version 2 — Complete Manual (including full manual testing)

### 1) Prerequisites

1. Install Go `1.22` or newer.
2. Verify:

```bash
go version
```

### 2) Clone, build, run

```bash
git clone https://gitea.kood.tech/saeedsalehi/decoder.git
cd decoder/app
go build ./cmd
go run ./cmd "[5 #][5 -_]-[5 #]"
```

### 3) Normal usage

#### Decode (default)

```bash
cd app
go run ./cmd "[3 A][2 B]"
```

Expected:

```text
AAABB
```

#### Encode

```bash
cd app
go run ./cmd --encode "AAABB"
```

Expected:

```text
[3 A][2 B]
```

#### Multiline decode

```bash
cd app
go run ./cmd --multiline "[3 A]\\n[2 B]"
```

Expected:

```text
AAA
BB
```

### 4) Automated checks available in project

```bash
cd app
go test ./...
```

Or from root:

```bash
make run
make test
```

### 5) Team testing workflow (manual)

1. Clone and run locally.
2. Split mandatory checks among reviewers.
3. Execute functional checks and compare outputs.
4. Report findings in group chat.
5. Mark each issue as mandatory or optional.
6. Re-test after fixes until all mandatory checks pass.

### 6) Resources required for manual tests

Put files here:

```bash
mkdir -p /tmp/resources
```

Required files:

- `cats.encoded` and `cats.art`
- `kood.encoded` and `kood.art`
- `lion.encoded` and `lion.art`
- `plane.encoded` and `plane.art`

### 7) Universal manual test command for any `*.encoded`

Run from project root:

```bash
encoded="$(sed ':a;N;$!ba;s/\n/\\n/g' /tmp/resources/<name>.encoded)"
cd app
go run ./cmd --multiline "$encoded" > /tmp/<name>.art.out
diff -u /tmp/resources/<name>.art /tmp/<name>.art.out
```

Interpretation:

- `diff` exit code `0` => **Accept**
- Non-zero exit code => **Decline**

### 8) Manual tests required by rubric

#### Mandatory — resource rendering

- `cats.encoded` renders exactly like `cats.art`
- `kood.encoded` renders exactly like `kood.art`
- `lion.encoded` renders exactly like `lion.art`
- `plane.encoded` renders exactly like `plane.art`
- New resource #1 renders correctly
- New resource #2 renders correctly

For each item, run the universal command in section 7.

#### Mandatory — error handling

Run from `app/`:

```bash
go run ./cmd "[x #]"   # first arg not a number -> Error
go run ./cmd "[5#]"    # missing separator space -> Error
go run ./cmd "[5 ]"    # empty second argument -> Error
go run ./cmd "[5 #"    # unbalanced brackets -> Error
```

Expected output for all above:

```text
Error
```

#### Extra checks

```bash
go run ./cmd --multiline "[3 A]\\n[2 B]"      # multiline decode
go run ./cmd --encode "AAABB"                  # single-line encode
go run ./cmd --encode --multiline "AAA\\nBB"   # multiline encode
```

### 9) Optional local fixtures (copy-paste)

If you need quick local files without downloading from platform, create these:

```bash
cat > /tmp/resources/cats.encoded <<'EOF'
[22  ]/^--^\     /^--^\     /^--^\
[22  ]\[4 _]/     \[4 _]/     \[4 _]/
[21  ]/[6  ]\   /[6  ]\   /[6  ]\
[20  ]|[8  ]| |[8  ]| |[8  ]|
[21  ]\__  __/   \__  __/   \__  __/
[12 |^]\ \[3 ^|]^/ /[4 ^|]^\ \[12 ^|]
[12 | ]|\ \[2 | ]|/ /[5 | ]|\ \[11 | ]|
[12 | ]|/ /[2 | ]|\ \[5 | ]|/ /[11 | ]|
[12 | ]|\/[3  |] \/[5 | ]|\/[12  |]
[73 #]
[36 | ]|
[36 | ]|
EOF
```

```bash
cat > /tmp/resources/kood.encoded <<'EOF'
[51 _]/[3 \][2 _]
 [2 _]/[3 \][44 _]\/[3 \][2 _]
  _\/[3 \][44 _]\/[3 \][2 _]
[3  ]_\/[8 \][8 _]/[5 \][8 _]/[5 \][11 _]\/[3 \][2 _]
[4  ]_\/[3 \][4 /][3 \][4 _]/[3 \][3 /][3 \][4 _]/[3 \][3 /][3 \][4 _]/[9 \][2 _]
[5  ]_\/[8 \]/[4 _]/[3 \][2 _]\[2 /][3 \][2 _]/[3 \][2 _]\[2 /][3 \][2 _]/[3 \][4 /][3 \][2 _]
[6  ]_\/[3 \][3 /][3 \][3 _]\[2 /][3 \][2 _]/[3 \][2 _]\[2 /][3 \][2 _]/[3 \][2 _]\/[3 \][2 _]\/[3 \][2 _]
[7  ]_\/[3 \]_\[3 /][3 \][2 _]\[3 /][5 \]/[4 _]\[3 /][5 \]/[3 _]\[2 /][7 \]/[2 \]_
[8  ]_\[3 /][4 _]\[3 /][5 _]\[5 /][8 _]\[5 /][6 _]\[7 /]\[2 /][2 _]
EOF
```

```bash
cat > /tmp/resources/lion.encoded <<'EOF'
[8  ]@|\[2 @]
[7  ]-[2  ][4 @]
[6  ]/7[3  ][4 @]
[5  ]/[4  ][6 @]
[5  ]\-' [8 @]`-[15 _]
[6  ]-[9 @][13  ]/[4  ]\
 [7 _]/[4  ]/_[7  ][6 _]/[6  ]|[10 _]-
/,[10 _]/  `-.[3 _]/,[13 _][10 -]_)
EOF
```

```bash
cat > /tmp/resources/plane.encoded <<'EOF'
[22  ]___
[22  ]\\ \
[23  ]\\ `\
    ____[16  ]\\  \
   |[4 _]\[16  ]\\  `\
   |[5 _]\[16  ]\[4  ]\
   |[6 _]\[16  ]\[4  ]`\
   |[7  ]\[16  ]\[5  ]\
   |[6  ]__\__[33 -]._.
 __|---~~~__[18 o_]()(__
|___[25  ]/~[6  ])[16  ]\__
[4  ]~~~---...[15 _]/[6  ],/[17 _]/
[27  ]/[6  ]/
[26  ]/[5  ],/
[25  ]/[5  ]/
[24  ]/    ,/
[23  ]/    /
[22  ]//  ,/
[21  ]//  /
[20  ]// ,/
[19  ]//_/
EOF
```

### 10) Accept / decline reporting template

- Requirement: `<name>`
- Result: `Accept` or `Decline`
- Evidence: command + output or `diff` result
- Severity: `Mandatory` or `Optional`
- Requested fix: concise action

### 11) Troubleshooting

- `Error` on valid-looking input: verify bracket format is `[count value]` with a space.
- Multiline mismatch: ensure `\n` literal conversion is used via `sed` command.
- Command fails from root: run execution commands from `app/`.
- Lint fails: install `golangci-lint`.

### 12) Further documentation

- `REVIEW.md`
- `ARCHITECTURE.md`
- `FEATURES.md`
- `TESTING.md`
- `review/`
