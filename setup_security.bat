@echo off
REM ProjectX DAO - Security Setup Script (Windows)
REM This script helps set up secure environment variables and configuration

echo ================================================
echo ProjectX DAO - Security Setup
echo ================================================
echo.

REM Check if .env already exists
if exist ".env" (
    echo WARNING: .env file already exists!
    set /p OVERWRITE="Do you want to overwrite it? (y/N): "
    if /i not "%OVERWRITE%"=="y" (
        echo Aborting. Existing .env file preserved.
        exit /b 1
    )
)

echo Creating .env file from template...
copy .env.example .env >nul

echo.
echo Generating secure secrets...
echo.

REM Generate random secrets (Windows doesn't have openssl by default)
REM Using PowerShell to generate random hex strings

powershell -Command "$csrf = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_random_csrf_secret_here', $csrf | Set-Content .env"

powershell -Command "$session = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_random_session_secret_here', $session | Set-Content .env"

powershell -Command "$jwt = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_random_jwt_secret_here', $jwt | Set-Content .env"

powershell -Command "$test = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_test_private_key_here', $test | Set-Content .env"

powershell -Command "$source = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_test_source_private_key_here', $source | Set-Content .env"

powershell -Command "$proposal = -join ((48..57) + (97..102) | Get-Random -Count 64 | ForEach-Object {[char]$_}); (Get-Content .env) -replace 'your_proposal_private_key_here', $proposal | Set-Content .env"

echo.
echo [OK] Secure secrets generated and added to .env
echo.

REM Set file as hidden (Windows equivalent of restricted permissions)
attrib +h .env

echo [OK] Set .env file as hidden
echo.

echo ================================================
echo Security Setup Complete!
echo ================================================
echo.
echo WARNING - IMPORTANT SECURITY NOTES:
echo.
echo 1. The .env file contains sensitive secrets
echo 2. NEVER commit .env to version control
echo 3. Keep .env file secure and hidden
echo 4. Rotate secrets regularly in production
echo 5. Use different secrets for each environment
echo.
echo Next Steps:
echo.
echo 1. Review and customize .env file if needed:
echo    notepad .env
echo.
echo 2. Update database credentials in .env
echo 3. Configure IPFS URLs if using IPFS
echo 4. Set appropriate CORS origins
echo.
echo 5. Run tests to verify setup:
echo    cd projectx
echo    go test ./...
echo.
echo 6. Review remaining security fixes:
echo    type FIXES_APPLIED_SUMMARY.md
echo.
echo ================================================
echo.
pause
