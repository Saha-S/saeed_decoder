# How to Run

## 1. Requirements
- Go 1.22+

## 2. How to build
```bash
cd app
go build ./cmd
```

## 3. How to run
```bash
cd app
go run ./cmd "[5 #][5 -_]-[5 #]"
```

Expected output:
```text
#####-_-_-_-_-_-#####
```

## 4. Example executions

Decode:
```bash
go run ./cmd "AB[3 C]"
```
Expected output:
```text
ABCCC
```

Encode:
```bash
go run ./cmd --encode "AAABB"
```
Expected output:
```text
[3 A][2 B]
```

Multi-line decode (using literal `\\n`):
```bash
go run ./cmd --multiline "[3 A]\\n[2 B]"
```
Expected output:
```text
AAA
BB
```

Invalid input example:
```bash
go run ./cmd "[x #]"
```
Expected output:
```text
Error
```
