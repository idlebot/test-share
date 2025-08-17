# Windows MSI Extraction Test - PowerShell Version
# Save this as `test-msi.ps1` and run on your Windows machine

param(
    [Parameter(Mandatory=$true)]
    [string]$MsiPath,
    
    [Parameter(Mandatory=$true)]
    [string]$ExtractDir
)

Write-Host "🔧 Windows MSI Extraction Test" -ForegroundColor Green
Write-Host "================================" -ForegroundColor Green

# Check if msiexec is available
try {
    $null = Get-Command msiexec -ErrorAction Stop
    Write-Host "✅ msiexec command found" -ForegroundColor Green
} catch {
    Write-Host "❌ msiexec command not found. This is required for MSI extraction." -ForegroundColor Red
    exit 1
}

# Check if MSI file exists
if (-not (Test-Path $MsiPath)) {
    Write-Host "❌ MSI file not found: $MsiPath" -ForegroundColor Red
    exit 1
}
Write-Host "✅ MSI file found: $MsiPath" -ForegroundColor Green

# Create extraction directory
if (-not (Test-Path $ExtractDir)) {
    New-Item -ItemType Directory -Path $ExtractDir -Force | Out-Null
    Write-Host "✅ Created extraction directory: $ExtractDir" -ForegroundColor Green
}

# Extract the MSI
Write-Host "🔄 Extracting MSI to: $ExtractDir" -ForegroundColor Yellow
try {
    $process = Start-Process -FilePath "msiexec" -ArgumentList "/a", $MsiPath, "/qn", "TARGETDIR=$ExtractDir" -Wait -PassThru -NoNewWindow
    if ($process.ExitCode -eq 0) {
        Write-Host "✅ MSI extraction completed successfully!" -ForegroundColor Green
    } else {
        Write-Host "❌ MSI extraction failed with exit code: $($process.ExitCode)" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "❌ MSI extraction failed: $_" -ForegroundColor Red
    exit 1
}

# List extracted contents
Write-Host "`n📁 Extracted contents:" -ForegroundColor Cyan
try {
    Get-ChildItem -Path $ExtractDir -Recurse -Depth 2 | ForEach-Object {
        $indent = "  " * ($_.FullName.Split('\').Count - $ExtractDir.Split('\').Count)
        $icon = if ($_.PSIsContainer) { "📁" } else { "📄" }
        Write-Host "$indent$icon $($_.Name)" -ForegroundColor White
    }
} catch {
    Write-Host "⚠️  Warning: Could not list directory contents: $_" -ForegroundColor Yellow
}

# Look for AWS CLI executables
Write-Host "`n🔍 Looking for AWS CLI executables..." -ForegroundColor Cyan
$possiblePaths = @(
    Join-Path $ExtractDir "Amazon\AWSCLIV2\aws.exe",
    Join-Path $ExtractDir "AWSCLIV2\aws.exe",
    Join-Path $ExtractDir "aws.exe"
)

$found = $false
foreach ($path in $possiblePaths) {
    if (Test-Path $path) {
        Write-Host "✅ Found AWS CLI executable: $path" -ForegroundColor Green
        
        # Try to get version
        try {
            $output = & $path --version 2>$null
            if ($output) {
                Write-Host "📋 Version: $output" -ForegroundColor Cyan
            } else {
                Write-Host "⚠️  Could not get version" -ForegroundColor Yellow
            }
        } catch {
            Write-Host "⚠️  Could not get version: $_" -ForegroundColor Yellow
        }
        
        $found = $true
        break
    }
}

if (-not $found) {
    Write-Host "❌ AWS CLI executable not found in expected locations" -ForegroundColor Red
}

Write-Host "`n🎉 MSI extraction test completed!" -ForegroundColor Green
