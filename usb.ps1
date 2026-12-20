param([Parameter(Mandatory=$true)][string]$Port)
$ErrorActionPreference='Stop'
$ssid=Read-Host 'Wi-Fi SSID (2.4 GHz)'
$wifi=[Net.NetworkCredential]::new('',(Read-Host 'Haslo Wi-Fi' -AsSecureString)).Password
$admin=[Net.NetworkCredential]::new('',(Read-Host 'Nowe haslo admin (12-48 liter i cyfr)' -AsSecureString)).Password
if($admin -cnotmatch '^[A-Za-z0-9]{12,48}$'){throw 'Sprawdz haslo panelu'}
$key=[guid]::NewGuid().ToString('N')
$s=[IO.Ports.SerialPort]::new($Port,115200)
$s.Encoding=[Text.Encoding]::UTF8
$s.ReadTimeout=1000
try {
 $s.Open()
 Start-Sleep -Seconds 3
 $s.DiscardInBuffer()
 $s.Write("NEXUS`n$ssid`n$wifi`n$admin`n$key`n")
 $ok=$false
 for($i=0;$i -lt 40;$i++){
  try{$line=$s.ReadLine().Trim()}catch{continue}
  if($line -eq 'OK'){$ok=$true;Write-Host "Klucz agentow (zapisz go): $key"}
  if($line -eq 'ERROR'){throw 'Niepoprawne dane'}
  if($ok -and $line -match '^\d+\.\d+\.\d+\.\d+$'){Write-Host "Panel http://$line/ login admin";return}
 }
 if(!$ok){throw 'Brak potwierdzenia. Wprowadz plytke w USB SETUP i ponow.'}
 Write-Warning 'Brak adresu IP. Sprawdz router i dane Wi-Fi.'
}finally{$s.Dispose()}
