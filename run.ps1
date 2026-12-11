# Runs or builds an AoC day (PowerShell-Pendant zu run.sh). Each day is its own
# Go module in day<n>/, all modules (incl. shared/) are tied together by go.work.
#
#   .\run.ps1 7       -> go run ./day7 < day7/day7.txt
#   .\run.ps1 7 -t    -> go run ./day7 < day7/test7.txt (or inputs/test7.txt)
#   .\run.ps1 7 -b    -> GOOS=linux GOARCH=amd64 go build -o day7/day7 ./day7
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot

function Show-Usage {
	[Console]::Error.WriteLine("Usage: .\run.ps1 <day> [-bt]")
	exit 1
}

$Build = $false
$Test = $false
$Day = ''
foreach ($arg in $args) {
	switch -CaseSensitive ("$arg") {
		# 'break' nötig: switch prüft sonst auch die folgenden Fälle ('-'-Präfix)
		'-b' { $Build = $true; break }
		'-t' { $Test = $true; break }
		{ $_ -in '-bt', '-tb' } { $Build = $true; $Test = $true; break }
		{ $_.StartsWith('-') } { Show-Usage }
		default { $Day = $_ }
	}
}

if ($Day -notmatch '^[0-9]+$') { Show-Usage }

$Dir = "day$Day"
if (-not (Test-Path -LiteralPath $Dir -PathType Container)) {
	[Console]::Error.WriteLine("No directory $Dir")
	exit 1
}

if ($Build) {
	$oldGOOS = $env:GOOS
	$oldGOARCH = $env:GOARCH
	try {
		$env:GOOS = 'linux'
		$env:GOARCH = 'amd64'
		go build -o "$Dir/day$Day" "./$Dir"
		if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
	} finally {
		$env:GOOS = $oldGOOS
		$env:GOARCH = $oldGOARCH
	}
	Write-Output "built $Dir/day$Day"
	exit 0
}

$Name = if ($Test) { "test$Day.txt" } else { "day$Day.txt" }

# Input liegt im Tagesordner, alternativ in inputs/
$InputFile = $null
foreach ($f in "$Dir/$Name", "inputs/$Name") {
	if (Test-Path -LiteralPath $f -PathType Leaf) { $InputFile = $f; break }
}
if (-not $InputFile) {
	[Console]::Error.WriteLine("No input $Dir/$Name or inputs/$Name")
	exit 1
}

# Programm im Tagesordner ausführen, damit relative Pfade (z.B. Output-Dateien) dort landen.
# PowerShell kennt kein '<', daher wird stdin über Start-Process umgeleitet
# (die Datei geht unverändert, ohne Encoding-Umwandlung, an das Programm).
$InputAbs = (Resolve-Path -LiteralPath $InputFile).Path
$DirAbs = (Resolve-Path -LiteralPath $Dir).Path
$proc = Start-Process -FilePath 'go' -ArgumentList 'run', '.' `
	-WorkingDirectory $DirAbs -RedirectStandardInput $InputAbs `
	-NoNewWindow -Wait -PassThru
exit $proc.ExitCode
