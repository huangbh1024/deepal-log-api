# Remove the broken MySQL service and register a logon scheduled task (run elevated)
$log = 'D:\Codes\deepal-log-api\scripts\mysql-autostart-setup.log'
function Log($m) { "$(Get-Date -Format 'HH:mm:ss') $m" | Out-File -FilePath $log -Append -Encoding utf8 }

try {
    $principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
    if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
        Log 'ERROR: not running elevated'
        exit 1
    }

    $admin = 'C:\Users\57809\AppData\Local\mise\installs\conda-mysql-client\9.7.4\Library\bin\mysqladmin.exe'
    $user  = "$env:USERDOMAIN\$env:USERNAME"

    if (Get-Service -Name 'MySQL-mise' -ErrorAction SilentlyContinue) {
        & sc.exe delete MySQL-mise 2>&1 | ForEach-Object { Log ('sc delete: ' + $_) }
    }

    & $admin -u root "-p$env:DEEPAL_MYSQL_ROOT_PASSWORD" -h 127.0.0.1 shutdown 2>$null | Out-Null
    Start-Sleep -Seconds 4
    Get-Process mysqld -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 2

    $lines = @(
        '<?xml version="1.0" encoding="UTF-16"?>'
        '<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">'
        '  <RegistrationInfo><Description>MySQL 9.7.4 (mise, conda-forge) - start at logon</Description></RegistrationInfo>'
        ('  <Triggers><LogonTrigger><Enabled>true</Enabled><UserId>' + $user + '</UserId></LogonTrigger></Triggers>')
        ('  <Principals><Principal id="Author"><UserId>' + $user + '</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>')
        '  <Settings><MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy><DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries><StopIfGoingOnBatteries>false</StopIfGoingOnBatteries><AllowHardTerminate>true</AllowHardTerminate><StartWhenAvailable>true</StartWhenAvailable><RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable><AllowStartOnDemand>true</AllowStartOnDemand><Enabled>true</Enabled><Hidden>false</Hidden><RunOnlyIfIdle>false</RunOnlyIfIdle><WakeToRun>false</WakeToRun><ExecutionTimeLimit>PT0S</ExecutionTimeLimit><Priority>7</Priority></Settings>'
        '  <Actions Context="Author"><Exec><Command>wscript.exe</Command><Arguments>"D:\Codes\deepal-log-api\scripts\start-mysql.vbs"</Arguments></Exec></Actions>'
        '</Task>'
    )
    $xmlPath = Join-Path $env:TEMP 'mysql-mise-task.xml'
    [IO.File]::WriteAllLines($xmlPath, $lines, [Text.Encoding]::Unicode)
    & schtasks.exe /Create /TN 'MySQL-mise' /XML $xmlPath /F 2>&1 | ForEach-Object { Log ('schtasks create: ' + $_) }

    & schtasks.exe /Run /TN 'MySQL-mise' 2>&1 | ForEach-Object { Log ('schtasks run: ' + $_) }
    Start-Sleep -Seconds 8

    $p = Get-Process mysqld -ErrorAction SilentlyContinue
    Log ('mysqld pids: ' + (@($p | ForEach-Object { $_.Id }) -join ','))
    Log 'DONE'
}
catch {
    Log ('EXCEPTION: ' + $_.Exception.Message)
}
