#Requires -RunAsAdministrator
param([ValidateSet("win","vm")][string]$Role="win")
$ErrorActionPreference="Stop"
$ip=Read-Host "IPv4 ESP32"
if($ip -notmatch '^\d+\.\d+\.\d+\.\d+$'){throw 'IPv4'}
$key=Read-Host "Klucz agentow"
if($key -notmatch '^[a-f0-9]{32}$'){throw 'Klucz'}
$dir=Join-Path $env:ProgramFiles "NexusMonitor"
$svc=Get-Service NexusMonitor -ErrorAction SilentlyContinue
if($svc){Stop-Service NexusMonitor}
New-Item $dir -ItemType Directory -Force | Out-Null
Copy-Item "$PSScriptRoot\nexus.exe" $dir -Force
Set-Content "$dir\nexus.conf" "$ip $key $Role" -Encoding ASCII
icacls.exe "$dir\nexus.conf" /inheritance:r /grant:r '*S-1-5-18:F' '*S-1-5-32-544:F' '*S-1-5-19:R'
if($LASTEXITCODE){throw 'ACL'}
if(!$svc){
 $cred=[Management.Automation.PSCredential]::new('NT AUTHORITY\LocalService',[Security.SecureString]::new())
 New-Service -Name NexusMonitor -BinaryPathName ('"'+$dir+'\nexus.exe"') -StartupType Automatic -Credential $cred
}
Start-Service NexusMonitor
Get-Service NexusMonitor
