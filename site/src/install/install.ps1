& {
    $ErrorActionPreference = "Stop"
    $ProgressPreference = "SilentlyContinue"
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = "__REPO__"
    $bin = "wowhead-tui"
    $arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64" -or $env:PROCESSOR_ARCHITEW6432 -eq "ARM64") { "arm64" } else { "amd64" }
    $asset = "${bin}_windows_${arch}.zip"
    $base = "https://github.com/$repo/releases/latest/download"
    $dir = if ($env:WOWHEAD_TUI_INSTALL_DIR) { $env:WOWHEAD_TUI_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\$bin" }
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString())
    New-Item -ItemType Directory -Path $tmp | Out-Null

    try {
        Write-Host "Downloading $asset..."
        Invoke-WebRequest -Uri "$base/$asset" -OutFile (Join-Path $tmp $asset) -UseBasicParsing
        Invoke-WebRequest -Uri "$base/checksums.txt" -OutFile (Join-Path $tmp "checksums.txt") -UseBasicParsing

        $line = Get-Content (Join-Path $tmp "checksums.txt") | Where-Object { ($_ -split "\s+")[1] -eq $asset } | Select-Object -First 1
        if (-not $line) { throw "No checksum listed for $asset" }
        $expected = ($line -split "\s+")[0].ToLower()
        $actual = (Get-FileHash -Path (Join-Path $tmp $asset) -Algorithm SHA256).Hash.ToLower()
        if ($expected -ne $actual) { throw "Checksum mismatch for $asset" }

        Expand-Archive -Path (Join-Path $tmp $asset) -DestinationPath (Join-Path $tmp "x") -Force
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
        Copy-Item -Path (Join-Path $tmp "x\$bin.exe") -Destination (Join-Path $dir "$bin.exe") -Force
        Write-Host "Installed $bin to $(Join-Path $dir "$bin.exe")"

        $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
        $parts = @($userPath -split ";" | Where-Object { $_ })
        if ($parts -notcontains $dir) {
            [Environment]::SetEnvironmentVariable("Path", (($parts + $dir) -join ";"), "User")
            $env:Path = "$env:Path;$dir"
            Write-Host "Added $dir to your user PATH. Open a new terminal, then run: $bin"
        } else {
            Write-Host "Run it with: $bin"
        }
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }
}
