# Nexus Monitor • instalacja bez kompilacji

Instrukcja dla ideaspark ESP32-WROOM-32 z ekranem ST7789 135 × 240, CH340 i 4 MB flash. Do pierwszego uruchomienia wystarczy Windows 11, Chrome lub Edge, PowerShell oraz przewód USB z transmisją danych. Nie potrzebujesz Arduino IDE, Pythona ani PlatformIO.

## 1. Pobierz dwa pliki na laptop

- [Nexus-ESP32.bin](https://github.com/logik93/nexus-monitor/raw/refs/heads/master/downloads/Nexus-ESP32.bin) to scalony obraz z bootloaderem, tablicą partycji, aplikacją i panelem WWW. Wgrywasz tylko jeden plik, od adresu **0x0**.
- [Nexus-agents.zip](https://github.com/logik93/nexus-monitor/raw/refs/heads/master/downloads/Nexus-agents.zip) zawiera agentów x64 i skrypty instalacyjne. Kliknij prawym przyciskiem, wybierz „Wyodrębnij wszystkie” i otwórz folder, w którym widać usb.ps1 i nexus.exe.

Jeśli pobierasz pliki ze strony GitHuba, użyj **Download raw file**. Nie zapisuj strony HTML. Opcjonalnie porównaj wyniki poniższych poleceń wykonanych w folderze pobierania z [sumami SHA-256](downloads/SHA256SUMS.txt).

```powershell
Get-FileHash .\Nexus-ESP32.bin
Get-FileHash .\Nexus-agents.zip
```

**Uwaga** Wgrywanie scalonego obrazu nadpisuje poprzedni program i obszar ustawień NVS, również przy aktualizacji. Zachowaj kopię wcześniejszego firmware, jeśli będzie potrzebna. Po ponownym wgraniu przygotuj się na konfigurację Wi-Fi i wymianę klucza we wszystkich usługach.

## 2. Wgraj obraz przez przeglądarkę

1. Podłącz płytkę przez USB. Otwórz Menedżer urządzeń → Porty (COM i LPT). Zanotuj numer obok USB-SERIAL CH340, np. COM5. Jeśli portu brak, sprawdź przewód, inny port USB i [sterownik producenta CH340](https://www.wch.cn/downloads/CH341SER_EXE.html).
2. Zamknij programy używające portu COM. W Chrome lub Edge na laptopie otwórz [ESP Tool firmy Espressif](https://espressif.github.io/esptool-js/).
3. W sekcji **Program** wybierz 115200. Pozostaw **WebUSB (CH340)** wyłączone, aby użyć portu szeregowego Windows. Kliknij **Connect**, wybierz zapisany port i potwierdź połączenie. Sprawdź, czy wykryty układ to klasyczny ESP32. Dla S2, S3 lub C3 przerwij.
4. Jeśli połączenie utknie na Connecting, przytrzymaj **BOOT**, krótko naciśnij i zwolnij **EN**, po czym puść BOOT po wykryciu układu. W razie potrzeby ponów Connect.
5. W jednym wierszu **Flash Address** wpisz **0x0**. Wybierz plik Nexus-ESP32.bin. Usuń zbędne wiersze z innymi obrazami. Pozostaw tryb, częstotliwość i rozmiar flash zgodne z obrazem (Keep). Nie zaznaczaj **Erase all**. Adresy 0x1000 i 0x10000 nie są właściwe dla tego scalonego pliku.
6. Kliknij **Program**. Nie odłączaj płytki podczas zapisu. Poczekaj na zakończenie bez błędów, rozłącz port i zamknij kartę flashera. Naciśnij **EN** bez przytrzymywania BOOT.
7. Na LCD powinien pojawić się napis **USB SETUP**. Pozostaw podłączony kabel.

Jeśli korzystasz z esptool 4.8.1 zamiast przeglądarki, odpowiednikiem kroku zapisu jest `py -m esptool --chip esp32 --port COM5 write_flash 0x0 Nexus-ESP32.bin`. Zastąp COM5 własnym portem. Nie wykonuj obu metod.

## 3. Skonfiguruj Wi-Fi i panel

1. W rozpakowanym folderze z usb.ps1 kliknij pasek adresu Eksploratora, wpisz `powershell` i naciśnij Enter. Skrypty są niepodpisane. Przejrzyj je przed użyciem. Gdy Windows blokuje pobrany skrypt, po sprawdzeniu pliku użyj opcji Odblokuj we Właściwościach, o ile zasady komputera na to pozwalają.
2. Uruchom polecenie z właściwym numerem portu.

```powershell
.\usb.ps1 -Port COM5
```

3. Podaj dokładną nazwę Wi-Fi 2,4 GHz, hasło do sieci i nowe hasło panelu (12–48 liter ASCII i cyfr). Użyj osobnego hasła. Hasła są ukryte przy wpisywaniu.
4. Po komunikacie OK skrypt wyświetli **32-znakowy klucz agentów**. Skopiuj go do bezpiecznego miejsca przed zamknięciem okna. Po restarcie odczytaj adres IP. Zarezerwuj go w DHCP routera, aby usługi nie straciły połączenia.
5. Otwórz wyświetlony adres, np. `http://192.168.1.50/`. Login to **admin**, hasło pochodzi z kroku 3. Klucz agentów służy wyłącznie instalatorom. Panel działa na płytce. **OFFLINE** przed instalacją usług jest normalne.

ESP32 i obydwa komputery oraz VM muszą mieć łączność przez TCP 80. Komputery mogą korzystać z Ethernetu. Panel i agenci używają HTTP bez szyfrowania. Korzystaj tylko w zaufanej sieci lokalnej. Nie przekierowuj portu na internet.

## 4. Uruchom usługi

W każdej instalacji podaj sam adres IPv4 płytki bez http:// oraz ten sam klucz. Po instalacji każda usługa uruchamia się automatycznie przy starcie swojego systemu. Jeśli Windows ma być wyłączany, zasilaj ESP32 niezależnie od laptopa.

### Laptop z Windows 11 i GTX 1070

Otwórz PowerShell jako administrator. Przejdź do rozpakowanego folderu, dostosowując ścieżkę. Sprawdź, czy nvidia-smi widzi kartę.

```powershell
cd "$HOME\Downloads\Nexus-agents"
nvidia-smi
.\install.ps1 -Role win
Get-Service NexusMonitor
```

Oczekiwany stan to **Running**. W ciągu kilku sekund widok WIN 11 powinien pokazać LIVE. Pierwsza próbka CPU może wyświetlać kreski. Porównaj RAM z Menedżerem zadań.

### Host Proxmox z Ryzenem 5 3600

Skopiuj pliki nexus i install.sh z rozpakowanego folderu do katalogu na hoście. Przykład z PowerShell, jeśli używasz SSH i masz dostęp jako root, po zamianie przykładowego IP na adres hosta Proxmox.

```powershell
scp .\nexus .\install.sh root@192.168.1.20:/root/
```

W panelu Proxmox wybierz węzeł → Shell i wykonaj jako root.

```bash
cd /root
bash install.sh pve
systemctl is-enabled nexus-monitor
systemctl is-active nexus-monitor
```

Oczekiwane wyniki to enabled i active. Host wysyła CPU, RAM i temperaturę, jeśli działa czujnik k10temp. Do tego projektu nie trzeba tworzyć tokenu API Proxmoxa.

### Maszyna wirtualna z GTX 1660 SUPER

Wykonaj tylko wariant dla systemu zainstalowanego w VM. Przy PCI passthrough GPU odczytuje agent wewnątrz VM. Nie instaluj drugiej roli na hoście, bo zastąpi konfigurację pve.

- **Linux z systemd 247 lub nowszym** — skopiuj nexus i install.sh jak wyżej, używając adresu VM. W katalogu z plikami jako root uruchom `nvidia-smi`, następnie `bash install.sh vm` i `systemctl is-active nexus-monitor`.
- **Windows x64** — rozpakuj ZIP wewnątrz VM. W PowerShell jako administrator w folderze z nexus.exe uruchom `nvidia-smi`, następnie `.\install.ps1 -Role vm` i `Get-Service NexusMonitor`.

Wybierz PROXMOX przyciskiem KEY21. Sprawdź, czy zniknęło VM OFF i pojawiły się odczyty GPU. Jeśli VM nie uruchamia się razem z hostem, włącz jej autostart w opcjach VM, jeśli chcesz widzieć GPU od startu serwera.

## 5. Diagnostyka

| Objaw | Co sprawdzić |
|---|---|
| Port zajęty lub brak potwierdzenia | Zamknij kartę ESP Tool i monitory portu. Sprawdź COM i napis USB SETUP. |
| Brak IP po zapisaniu klucza | Sprawdź listę DHCP i sieć 2,4 GHz. Aby wrócić do USB SETUP, przytrzymaj KEY21 podczas resetu EN. Jeśli otwarcie COM resetuje płytkę, trzymaj KEY21 również przy otwieraniu portu przez skrypt. Zwolnij po pojawieniu się USB SETUP. Powtórzenie konfiguracji generuje nowy klucz. Ponów instalację usług. |
| Panel nie odpowiada | Użyj HTTP i właściwego adresu. W PowerShell sprawdź `Test-NetConnection 192.168.1.50 -Port 80` po zmianie IP. Sprawdź izolację klientów Wi-Fi i reguły VLAN. |
| OFFLINE lub VM OFF | Sprawdź IP, klucz i rolę. W Linuksie użyj `journalctl -u nexus-monitor -n 30`. Kod 403 oznacza odrzucenie klucza. |
| LIVE, ale GPU pokazuje kreski | Sprawdź nvidia-smi w systemie z kartą. Agent odczytuje GPU NVIDIA nr 0. Pod Linuksem oczekuje /usr/bin/nvidia-smi. W Windows sprawdza System32 i NVIDIA Corporation/NVSMI w Program Files. Nie każdy sterownik podaje moc. Temperatura CPU laptopa jest niedostępna. |

Aby wyłączyć autostart i zatrzymać usługę, w Windows uruchom `Stop-Service NexusMonitor` i `Set-Service NexusMonitor -StartupType Disabled`. W Linuksie użyj `systemctl disable --now nexus-monitor`. Aby ponownie włączyć Windows, wykonaj `Set-Service NexusMonitor -StartupType Automatic` i `Start-Service NexusMonitor`. W Linuksie wykonaj `systemctl enable --now nexus-monitor`.

## 6. Ekran i panel

- KEY21 krótko zmienia komputer. Przytrzymanie przez minimum 0,7 s i zwolnienie zmienia paski na wykresy lub odwrotnie. EN resetuje płytkę.
- Panel pobiera bufor LCD. W edytorze wybierz komputer, cztery wiersze, kolor oraz dwa wykresy. Zapisz układ. Przełącz widok osobno, aby zobaczyć zmiany danego profilu. Układ jest stały, edytujesz zawartość pól. Ustawienia są zapamiętywane po restarcie.
- Odświeżanie wynosi 500–2000 ms co 250 ms, domyślnie 1000 ms. Agenci otrzymują zmianę przy kolejnej odpowiedzi ESP32. Sieć i wywołanie nvidia-smi mogą wydłużyć cykl. Przy 500 ms sprawdź obciążenie i pobór energii laptopa. Automatyczna zmiana komputera jest niezależna.
- Wykresy przechowują w RAM 113 próbek na parametr dla obu komputerów. Okno obejmuje około 56–224 s. Zmiana interwału lub reset czyści historię. Biały punkt oznacza ostatni odczyt. Temperatura ma skalę 0–100 C, moc 0–200 W, pamięć do pojemności, obciążenie do 100%. Wartości ponad skalą są widoczne liczbowo.
- RAM oznacza zajętą pamięć fizyczną i całość widoczną dla systemu. 1 GB na LCD odpowiada 1024 MiB. Całość zaokrąglana jest do pełnych GB. Długie wartości mają skrócony zapis. Brak danych to --. Po 12 s ciszy OFFLINE lub VM OFF oznacza brak telemetrii, nie potwierdza wyłączenia urządzenia.

## 7. Źródła i testy

Firmware zbudowano przez PlatformIO, środowisko esp32dev. Piny MOSI 23, SCLK 18, CS 15, DC 2, RST 4, BL 32. KEY21 zakłada GPIO21 zwierany do masy. Publiczny obraz używa DejaVu Sans Bold. Zrzut pokazuje opcjonalny wariant Sony Sketch EF z https://fonts2u.com/sony-sketch-ef.font. Do ponownego generowania potrzebujesz własnego Sony_Sketch_EF.ttf oraz Pillow i font.py. Przed dalszą dystrybucją sprawdź licencję fontu.

Źródła agentów są w agent wraz z zależnością x/sys. Z katalogu agent w Bash użyj GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus . lub GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus.exe . Do budowy w katalogu bez metadanych Git możesz dodać -buildvcs=false.

Sprawdzono kompilację, integralność obrazu, transmisję Linux do lokalnego odbiornika, obsługę zmian interwału i renderowanie testowych wartości. Nexus-test.png pokazuje trzy symulowane klatki powiększone 2×. Usług, odczytów NVIDIA i działania na fizycznej płytce nie testowano.
