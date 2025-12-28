# Diesel Tracking - Download Script for Windows
# Copy and paste this entire script into PowerShell on Windows

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Downloading Diesel Tracking Files" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

# Create directory
$DestDir = "$env:USERPROFILE\Desktop\DieselDeploy"
New-Item -ItemType Directory -Path $DestDir -Force | Out-Null
Set-Location $DestDir

Write-Host "Destination: $DestDir" -ForegroundColor Yellow
Write-Host ""

# Download files from your S3 bucket or server
# Replace these URLs with your actual download URLs

Write-Host "[1/4] Downloading worker.exe (11 MB)..." -ForegroundColor Yellow
# Invoke-WebRequest -Uri "YOUR_S3_URL/worker.exe" -OutFile "worker.exe"
Write-Host "TODO: Add your S3 presigned URL here" -ForegroundColor Red

Write-Host "[2/4] Downloading setup-windows.ps1..." -ForegroundColor Yellow
# Invoke-WebRequest -Uri "YOUR_S3_URL/setup-windows.ps1" -OutFile "setup-windows.ps1"
Write-Host "TODO: Add your S3 presigned URL here" -ForegroundColor Red

Write-Host "[3/4] Downloading TALLY_INSTALLATION_GUIDE.md..." -ForegroundColor Yellow
# Invoke-WebRequest -Uri "YOUR_S3_URL/TALLY_INSTALLATION_GUIDE.md" -OutFile "TALLY_INSTALLATION_GUIDE.md"
Write-Host "TODO: Add your S3 presigned URL here" -ForegroundColor Red

Write-Host "[4/4] Downloading README.md..." -ForegroundColor Yellow
# Invoke-WebRequest -Uri "YOUR_S3_URL/README.md" -OutFile "README.md"
Write-Host "TODO: Add your S3 presigned URL here" -ForegroundColor Red

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Download Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "All files downloaded to: $DestDir" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next step: Run setup script" -ForegroundColor Yellow
Write-Host "  Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope Process" -ForegroundColor White
Write-Host "  .\setup-windows.ps1" -ForegroundColor White
Write-Host ""
