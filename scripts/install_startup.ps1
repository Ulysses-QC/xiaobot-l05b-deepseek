#Requires -Version 5.1
<#
.SYNOPSIS
    Register XiaoBot to start at logon (background, no console window) and create a desktop shortcut.

.DESCRIPTION
    - Scheduled task "XiaoBot": launches xiaobot.exe directly (GUI subsystem, no cmd.exe window)
      with "-w 127.0.0.1:9997", single instance (IgnoreNew), at current-user logon.
    - Desktop shortcut "XiaoBot.lnk": starts the same command on demand; double-clicking it while
      XiaoBot is already running only shows an "already running" prompt (single-instance mutex).
    - Logs are appended to <InstallDir>\run.log and <InstallDir>\run.err.log by the program itself.

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File .\scripts\install_startup.ps1
    powershell -ExecutionPolicy Bypass -File .\scripts\install_startup.ps1 -InstallDir 'D:\Tools\XiaoBot' -Listen '127.0.0.1:9997'
#>
param(
    [string]$InstallDir = 'C:\Tools\XiaoBot',
    [string]$Listen = '127.0.0.1:9997',
    [string]$TaskName = 'XiaoBot',
    [switch]$NoStart,
    [switch]$NoShortcut
)

$ErrorActionPreference = 'Stop'

$exe = Join-Path $InstallDir 'xiaobot.exe'
$ico = Join-Path $InstallDir 'xiaobot.ico'
if (-not (Test-Path -LiteralPath $exe)) {
    throw "xiaobot.exe not found in $InstallDir. Build it first (see README) and copy xiaobot.exe + xiaobot.ico into $InstallDir."
}

# 1) Scheduled task: start directly (no cmd.exe wrapper => no black console window)
$action = New-ScheduledTaskAction -Execute $exe -Argument "-w $Listen" -WorkingDirectory $InstallDir
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet `
    -MultipleInstances IgnoreNew `
    -AllowStartIfOnBatteries `
    -DontStopIfGoingOnBatteries `
    -ExecutionTimeLimit ([TimeSpan]::Zero)
Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger $trigger -Settings $settings -Force | Out-Null
Write-Host "Scheduled task '$TaskName' registered: $exe -w $Listen (AtLogOn, working dir $InstallDir)"

# 2) Desktop shortcut
if (-not $NoShortcut) {
    $desktop = [Environment]::GetFolderPath('Desktop')
    $lnkPath = Join-Path $desktop 'XiaoBot.lnk'
    $ws = New-Object -ComObject WScript.Shell
    $lnk = $ws.CreateShortcut($lnkPath)
    $lnk.TargetPath = $exe
    $lnk.Arguments = "-w $Listen"
    $lnk.WorkingDirectory = $InstallDir
    if (Test-Path -LiteralPath $ico) {
        $lnk.IconLocation = "$ico,0"
    }
    $lnk.Description = 'XiaoBot - Xiaomi L05B speaker AI assistant (runs in background, tray icon, right-click to exit)'
    $lnk.WindowStyle = 1
    $lnk.Save()
    Write-Host "Desktop shortcut created: $lnkPath"
}

# 3) Start now (if an instance is already running, the task's IgnoreNew keeps the existing one)
if (-not $NoStart) {
    Start-ScheduledTask -TaskName $TaskName
    Start-Sleep -Seconds 2
    $task = Get-ScheduledTask -TaskName $TaskName
    Write-Host "Task state: $($task.State)"
    Get-Process xiaobot -ErrorAction SilentlyContinue |
        Select-Object Id, StartTime, MainWindowHandle |
        Format-Table -AutoSize
}

Write-Host ''
Write-Host 'Done. Tray icon: right-click for "Open config page / Open Web chat / Exit XiaoBot", double-click opens the config page.'
Write-Host "Logs: $InstallDir\run.log , $InstallDir\run.err.log"
