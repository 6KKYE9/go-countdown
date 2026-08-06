cd c:\Users\ASUS\CodeBuddy\20260805150739\go-countdown
$job = Start-Process -FilePath "go" -ArgumentList "run",".","to","23:59" -PassThru -RedirectStandardOutput "$env:TEMP\cd.log" -RedirectStandardError "$env:TEMP\cd.err"
Start-Sleep -Seconds 2
Stop-Process -Id $job.Id -Force -ErrorAction SilentlyContinue
$lines = Get-Content "$env:TEMP\cd.log" -Encoding utf8
Write-Host ("COUNTDOWN-OUTPUT: " + ($lines -join " | "))
Write-Host "COUNTDOWN-RUN-DONE"
