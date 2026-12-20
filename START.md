# Nexus Monitor • pierwsze uruchomienie

Pakiet testowy dla ideaspark ESP32-WROOM-32 ST7789 135×240 z pamięcią flash 4 MB, Windows 11 x64 i Proxmox x64. Komputery oraz ESP muszą się widzieć w sieci lokalnej. Nie jest potrzebny serwer pośredniczący. Każdy agent kontaktuje się tylko z adresem ESP32.

## 1. Płytka

Wgranie obrazu nadpisuje poprzedni program i ustawienia. W razie potrzeby wykonaj wcześniej kopię. Podłącz przez USB z transmisją danych. W Menedżerze urządzeń sprawdź port CH340 i zastąp COM5 właściwym numerem. Otwórz PowerShell w rozpakowanym katalogu. Z Pythonem i programem esptool 4.8.1 możesz użyć poleceń

```powershell
py -m pip install esptool==4.8.1
py -m esptool --chip esp32 --port COM5 write_flash 0x0 Nexus-ESP32.bin
.\usb.ps1 -Port COM5
```

Alternatywnie wgraj scalony obraz przez narzędzie do flashowania ESP32 od adresu 0x0. Jeśli automatyczny reset nie działa, przy łączeniu przytrzymaj BOOT i krótko naciśnij EN. Zwolnij BOOT po nawiązaniu połączenia. Po wgraniu naciśnij EN, jeśli nie pojawia się USB SETUP. Zamknij monitor portu przed uruchomieniem usb.ps1. Skrypty są niepodpisane. Przejrzyj je przed uruchomieniem. Jeśli Windows blokuje pobrany plik, sprawdź właściwości i odblokuj wyłącznie sprawdzony skrypt zgodnie z zasadami swojego systemu.

usb.ps1 pyta o nazwę i hasło Wi-Fi 2,4 GHz oraz nowe hasło panelu (12–48 liter ASCII i cyfr). Zapisz wygenerowany klucz agentów i adres IP. Zarezerwuj adres w DHCP. Do panelu wejdź po HTTP na ten adres jako admin. Używaj tylko w zaufanej, odizolowanej sieci. HTTP nie szyfruje danych ani haseł. Nie wystawiaj portu 80 do internetu i nie używaj hasła z innego serwisu.

Ponowna konfiguracja wymaga przytrzymania KEY21 podczas resetu EN aż do USB SETUP. Zwolnij KEY21. Jeżeli otwieranie portu resetuje płytkę, przytrzymaj KEY21 również podczas otwierania portu przez usb.ps1 i zwolnij po pojawieniu się USB SETUP. Skrypt wygeneruje nowy klucz, więc powtórz instalację agentów.

## 2. Usługi

Użyj tego samego adresu IP i klucza na trzech systemach. Nie wpisuj protokołu przed IP. Python nie jest potrzebny agentom. Sterownik NVIDIA musi udostępniać nvidia-smi w systemie obsługującym kartę. Agent wybiera GPU NVIDIA o indeksie 0.

| Gdzie | Pliki do skopiowania | Polecenie |
|---|---|---|
| Laptop i7-8750H i GTX 1070 | nexus.exe i install.ps1 | PowerShell jako administrator, .\\install.ps1 -Role win |
| Host Ryzen 5 3600 | nexus i install.sh | jako root, bash install.sh pve |
| VM z GTX 1660 SUPER, Linux z systemd 247+ | nexus i install.sh | jako root, bash install.sh vm |
| VM z GTX 1660 SUPER, Windows | nexus.exe i install.ps1 | PowerShell jako administrator, .\\install.ps1 -Role vm |

Wybierz tylko jeden wariant dla VM. Agent VM wysyła wyłącznie GPU. Host zbiera CPU, RAM i opcjonalnie temperaturę k10temp. Nie wymaga tokenu Proxmoxa ani zmiany passthrough. Agent Windows pobiera CPU i RAM przez WinAPI. Temperatura CPU laptopa nie jest dostępna. Odczyty GPU zależą od sterownika i uprawnień usługi. Jeśli ich brak, sprawdź działanie nvidia-smi w VM lub na laptopie. Pod Linuksem agent szuka /usr/bin/nvidia-smi. Pod Windows sprawdza System32 i katalog NVIDIA Corporation/NVSMI w Program Files.

Usługi uruchamiają się przy starcie systemu. Sprawdź stan przez Get-Service NexusMonitor lub systemctl status nexus-monitor. Logi Linuksa wyświetla journalctl -u nexus-monitor. Powtórzenie instalacji aktualizuje konfigurację. Aby zatrzymać i wyłączyć autostart, użyj Stop-Service NexusMonitor i Set-Service NexusMonitor -StartupType Disabled lub systemctl disable --now nexus-monitor.

## 3. Ekran i panel

- KEY21 krótko zmienia komputer. Przytrzymanie przez minimum 0,7 s i zwolnienie zmienia paski na wykresy lub odwrotnie. EN resetuje płytkę.
- Panel pobiera bufor LCD. W edytorze wybierz komputer, cztery wiersze, kolor oraz dwa wykresy. Zapisz układ. Przełącz widok osobno, aby zobaczyć zmiany danego profilu. Układ jest stały, edytujesz zawartość pól. Ustawienia są zapamiętywane po restarcie.
- Odświeżanie wynosi 500–2000 ms co 250 ms, domyślnie 1000 ms. Agenci otrzymują zmianę przy kolejnej odpowiedzi ESP32. Sieć i wywołanie nvidia-smi mogą wydłużyć cykl. Przy 500 ms sprawdź obciążenie i pobór energii laptopa. Automatyczna zmiana komputera jest niezależna.
- Wykresy przechowują w RAM 113 próbek na parametr dla obu komputerów. Okno obejmuje około 56–224 s. Zmiana interwału lub reset czyści historię. Biały punkt oznacza ostatni odczyt. Temperatura ma skalę 0–100 C, moc 0–200 W, pamięć do pojemności, obciążenie do 100%. Wartości ponad skalą są widoczne liczbowo.
- RAM oznacza zajętą pamięć fizyczną i całość widoczną dla systemu. 1 GB na LCD odpowiada 1024 MiB. Całość zaokrąglana jest do pełnych GB. Długie wartości mają skrócony zapis. Brak danych to --. Po 12 s ciszy OFFLINE lub VM OFF oznacza brak telemetrii, nie potwierdza wyłączenia urządzenia.

## 4. Źródła i testy

Firmware zbudowano przez PlatformIO, środowisko esp32dev. Piny MOSI 23, SCLK 18, CS 15, DC 2, RST 4, BL 32. KEY21 zakłada GPIO21 zwierany do masy. Ekran używa bitmap znaków Sony Sketch EF z https://fonts2u.com/sony-sketch-ef.font. Do ponownego generowania potrzebujesz własnego Sony_Sketch_EF.ttf oraz Pillow i font.py. Przed dalszą dystrybucją sprawdź licencję fontu.

Źródła agentów są w agent wraz z zależnością x/sys. Z katalogu agent w Bash użyj GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus . lub GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus.exe . Do budowy w katalogu bez metadanych Git możesz dodać -buildvcs=false.

Sprawdzono kompilację, integralność obrazu, transmisję Linux do lokalnego odbiornika, obsługę zmian interwału i renderowanie testowych wartości. Nexus-test.png pokazuje trzy symulowane klatki powiększone 2×. Usług, odczytów NVIDIA i działania na fizycznej płytce nie testowano.
