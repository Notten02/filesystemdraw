# Filesystem Draw

A Go application that creates a visual tree map of a file structure based on PowerShell's `Get-ChildItem -Recurse -Force` output or GitHub Actions logs.

## Usage

### From PowerShell

```powershell
Get-ChildItem -Recurse -Force | go run main.go
```

### From a saved file

```powershell
Get-Content example.txt | go run main.go
```

### From GitHub Actions logs

The tool automatically detects and strips GitHub Actions timestamps. You can specify a starting line number to skip irrelevant content:

```powershell
# Process entire log
Get-Content github-actions-log.txt | go run main.go

# Start reading from line 370
Get-Content github-actions-log.txt | go run main.go -start 370
```

The program will automatically stop reading when it detects the directory blocks have ended (after 10 consecutive non-matching lines).

## Build

```powershell
go build -o filesystemdraw.exe main.go
```

Then use:

```powershell
Get-ChildItem -Recurse -Force | .\filesystemdraw.exe

# Or with GitHub Actions log starting from a specific line
Get-Content log.txt | .\filesystemdraw.exe -start 370
```

## Features

- Parses standard PowerShell `Get-ChildItem -Recurse -Force` output
- Automatically handles GitHub Actions log format (strips timestamps)
- Start reading from a specific line with `-start` flag
- Auto-detects end of directory listings
- Creates visual tree structure with box-drawing characters
- Handles both files and directories

## Example Output

```
D:\a\program
├── .sonarqube
│   ├── bin
│   │   ├── targets
│   │   │   └── SonarQube.Integration.targets
│   │   ├── Newtonsoft.Json.dll
│   │   ├── SonarScanner.MSBuild.Common.dll
│   │   └── SonarScanner.MSBuild.Tasks.dll
│   ├── conf
│   └── out
├── coverage-reports
├── merged-coverage
├── trx-reports
└── src
```
