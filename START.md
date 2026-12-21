# NEXUS 5.4.0 dla Windows • firmware 5.4.0

## Zmiany w 5.4.0

- W Administracji otwórz **Wydajność**. Próbki co 2 s szacują udział czasu poza zadaniem bezczynności każdego rdzenia. Krótkie zadania i przerwania mogą zniekształcać wynik. Maksima od rozruchu obejmują rysowanie, SPI i oczekiwanie na blokadę danych.
- W WWW rozwiń **ESP32 · Wydajność**. LCD można spowolnić do 1 lub 2 s bez zmiany wysyłki agenta. Wybór LCD działa do restartu, a podglądu do przeładowania strony.
- **Diagnostyka** pozwala uruchomić test pasków 8 min lub porównanie 7 min 30 s. W porównaniu od 3:00 do 4:30 LCD celowo stoi. Podczas testu możesz minimalizować okno. Pozostaw aplikację uruchomioną i zalogowaną. Kopia częściowa trafia co 30 s do %USERPROFILE%. Po zakończeniu zostaje Nexus-test-*.json. Wylogowanie zachowuje pomiary Windows, ale do odczytu ESP32 potrzebne jest ponowne logowanie.
- Opcjonalnie po aktualizacji obu składników otwórz **Sieć i UDP → USB • wybierz port COM**. Wybierz port CH340 płytki z kablem danych. Zamknij monitor szeregowy. Otwarcie portu może zresetować ESP32. Po 3 s bez potwierdzeń USB agent próbuje wrócić do sieci. Przed flashowaniem przez kabel wyłącz USB w tym samym menu.
- Przy badaniu strat Wi-Fi zostaw USB wyłączone w panelu. Porównuj przyrosty liczników z tego samego okresu. Przed aktualizacją zachowaj poprzedni obraz OTA i EXE. Obraz FULL jest przeznaczony do instalacji od zera i może skasować ustawienia.

## Windows 11 x64

1. Zamknij poprzednią ikonę NEXUS prawym przyciskiem. Pozostaw usługę Windows. Rozpakuj ZIP. Uruchom Nexus-5.4.0.exe jako zwykły użytkownik. Aplikacja zawiera własny interfejs Win32 i agenta. Do działania nie potrzebuje przeglądarki, WebView, PowerShell ani instalacji środowiska uruchomieniowego.

2. Małe okno pokazuje CPU i RAM. Kliknij wykres, aby wybrać inną wartość. Wybór jest zapisywany w profilu użytkownika. Linia pokazuje ostatnie 60 sekund od startu aplikacji. LOKALNIE oznacza odczyty z laptopa bez potwierdzenia połączenia przez usługę Windows. GPU wymaga nvidia-smi, temperatura CPU opcjonalnego LibreHardwareMonitor na 127.0.0.1:8085.

3. Kliknij Administracja. Sprawdź IP swojej płytki, podaj login admin i hasło do panelu ESP32. Możesz wkleić hasło skrótem Ctrl+V. Klucz agenta jest osobnym sekretem. Logowanie wymaga działającego ESP32 z firmware od 5.1. Używaj zaufanej sieci lokalnej. Połączenie HTTP z ESP32 nie jest szyfrowane. Aplikacja nie zapisuje hasła na dysku.

4. Jeśli ESP32 ma starsze firmware 5.1–5.3.5, wybierz Usługa i aktualizacje → Wgraj firmware OTA i wskaż Nexus-5.4.0-Public-OTA-0x10000.bin. Poczekaj na restart i zaloguj się ponownie. Wybierz Usługa i aktualizacje → Aktualizuj agenta i potwierdź UAC. Dotychczasowa usługa NexusMonitor z Program Files zachowa konfigurację. EXE zostanie skopiowany do katalogu usługi i jako aplikacja uruchamiana po zalogowaniu. Kopia poprzedniego pliku usługi pozwala wrócić przez Przywróć wersję. Jeśli usługa jeszcze nie istnieje, wybierz Pierwsza instalacja i podaj IP oraz 32-znakowy klucz agenta. W systemowym oknie konfiguracji pole nazwy użytkownika służy do wpisania IP, a hasło to klucz agenta. Autostart ikony obejmuje wszystkich użytkowników komputera. Po aktualizacji odczekaj kilka sekund.

5. Wyświetlacz pozwala zmieniać profil, wiersze, wykresy, jasność, kolor, odstęp odświeżania i rozmiar tekstu. Kliknij Zapisz układ. PC ↔ przełącza fizyczny ekran. Diagnostyka pozwala zapisać lokalny raport JSON i sprawdzić ESP32. Nie trzeba aktualizować Proxmoxa.

6. Wyloguj, Esc lub zamknięcie dużego panelu przywraca małe okno. Poza testem minimalizacja ukrywa aplikację w zasobniku i kończy sesję administracyjną. Sesja wygasa po 10 minutach bezczynności. Zamknięcie małego okna ukrywa je w zasobniku. Kliknij ikonę N, aby je przywrócić. Prawy przycisk → Zakończ aplikację zamyka interfejs, a usługa nadal może wysyłać pomiary. Po zalogowaniu do Windows ikona startuje w tle.

Aktualizacja z kolejnego wydania wymaga zamknięcia dotychczasowej ikony, uruchomienia nowego EXE i wybrania Aktualizuj agenta. Program nie pobiera ani nie uruchamia aktualizacji samodzielnie.

Pliki EXE bez podpisu cyfrowego. Sprawdzono kompilację x64 i testy programowe. Działanie zasobnika, usługi, UAC, logowania i OTA wymaga sprawdzenia na urządzeniach.

## Sieć i UDP

Windows i ESP32 5.4.0 negocjują sesję przez HTTP. Agent wysyła numerowane pomiary UDP na port 49753. Po 450 ms bez potwierdzenia ponawia UDP. Po drugiej nieudanej próbie wraca do HTTP i prosi o nową sesję UDP. Przy kolejnych niepowodzeniach odczekuje 10 s przed ponowną negocjacją. Proxmox i VM pozostają przy HTTP. Używaj tylko zaufanej sieci lokalnej. Nie przekierowuj portów do Internetu.

W Administracji wybierz Sieć i UDP → Odczytaj z ESP32. Zmień jeden parametr i wybierz Testuj i uruchom ponownie. Po restarcie odczytaj ustawienia i potwierdź w ciągu 120 sekund. Bez potwierdzenia urządzenie przywróci poprzedni profil. Dotyczy to ustawień radiowych i transportu, nie cofania firmware.

Diagnostyka pokazuje brak potwierdzeń UDP i niezależne wyniki ping co 2 s. Brak ACK nie rozstrzyga, czy zaginęła próbka, czy odpowiedź. Przerwy mogą wystąpić nawet przy zerowym liczniku rozłączeń Wi-Fi. Zerowanie liczników widoku nie usuwa historii raportu.

## Jak odczytać diagnostykę

DELAY sygnalizuje 4 s bez próbki, OFFLINE oznacza 12 s lub brak pierwszej próbki. Laptop liczy czas od odpowiedzi, ESP od odebrania pomiaru. Jeśli problem wróci, zapisz raport lokalny oraz /health w tym samym czasie. Podczas uśpienia laptopa przerwa jest oczekiwana. Temperatura CPU jest opcjonalna i wymaga lokalnego serwera LibreHardwareMonitor na 127.0.0.1:8085. GPU korzysta z nvidia-smi. Limity czasu to 1,2 s dla LHM, 1,5 s dla GPU i 1,5 s na próbę wysłania HTTP. Przy awarii sieci lub błędzie serwera agent ponawia próbę raz po 180 ms z najnowszym odczytem Windows.

Panel WWW i starsi agenci używają HTTP na porcie 80. Podgląd działa w osobnym zadaniu WebSocket na porcie 81. W sieci lokalnej udostępnij oba porty tylko zaufanym urządzeniom. Po utracie WebSocketu panel próbuje pobierać obraz przez HTTP, a po 10 sekundach wraca do próby WS. Pod podglądem widać transport, czas odpowiedzi z dekodowaniem i rozmiar danych obrazu. Kolejne żądanie wysyłane jest po ustawionym interwale 500–2000 ms. W tle przeglądarka wstrzymuje podgląd.

Przy zacięciu zapisz /health przed restartem, a następnie ponownie po powrocie połączenia.

- winAgeMs oznacza czas od ostatniej próbki Windows w ms, 0 także przed pierwszą próbką. OFFLINE pojawia się po 12 s bez pomiarów.
- winGapMaxMs to najdłuższa zakończona przerwa między pomiarami od uruchomienia ESP32. Obejmuje także uśpienie laptopa.
- httpMaxMs, wsMaxMs i drawMaxMs to maksymalne czasy obsługi żądania HTTP, przygotowania i wysłania odpowiedzi WS oraz renderowania LCD w ms. Nie obejmują całego czasu w kolejce. Aktualizacja OTA może zwiększyć httpMaxMs.
- drops i reason dotyczą Wi-Fi, starts liczy uruchomienia HTTP. frames i frameErrors dotyczą przygotowania i wysyłania podglądu. heap, minHeap i largest podają wolną pamięć, jej minimum i największy dostępny blok w bajtach.

## Aktualizacja z działającej wersji 4.2

1. Nie usuwaj działających usług. Zanotuj adres ESP32 i zapisz układ. Rozpakuj ZIP. Sony oznacza wersję osobistą, Public używa DejaVu Sans Bold.
2. Pierwszą aktualizację wykonaj przez USB, ponieważ 4.2 nie ma odbiornika OTA. Zamknij monitor portu COM. W Chrome lub Edge otwórz [ESP Tool](https://espressif.github.io/esptool-js/). Wybierz 115200, Connect i port CH340.
3. Wybierz dokładnie jeden plik **OTA-0x10000.bin** z odpowiednim prefiksem. Wpisz **0x10000**, wyłącz **Erase all**, pozostałe parametry Keep. Kliknij Program. Po sukcesie rozłącz port i krótko naciśnij EN bez trzymania KEY21. Układ 4.2 zostanie zaimportowany. Adres 0x10000 dotyczy aktualizacji z poprzedniego obrazu 4.2 uruchamianego z pierwszej partycji.
4. Odśwież panel przez Ctrl+F5. Pod adresem /health powinno być NEXUS OK v5.4.0. Agent 4.2 nadal wysyła podstawowe statystyki. Aktualizuj usługi dla nowych czujników.
5. Na laptopie uruchom wypakowany Nexus-USB.exe jako administrator. Zamknij services.msc. Wybierz **3** i Enter przy pytaniu o IP. Instalator odczytuje klucz dotychczasowej usługi win, weryfikuje odpowiedź płytki i ponownie instaluje usługę NexusMonitor z autostartem. Instalator i agenci są niepodpisani. Sprawdź SHA256SUMS.txt przed instalacją. Oczekuj RUNNING i WIN LIVE.

## Pierwsze uruchomienie lub odzyskiwanie

Tylko klasyczny ESP32 z 4 MB flash. Wgrywanie FULL resetuje program, ustawienia, hasła i klucz. Do czystej instalacji wybierz **FULL-0x0.bin** przy **0x0** oraz Erase all. Nie wysyłaj FULL do panelu OTA.

Po ekranie USB SETUP wybierz opcję 1 w Nexus-USB.exe. Podaj COM, SSID 2,4 GHz, hasło Wi-Fi (8–63 bajtów), hasło admin (12–48 liter ASCII i cyfr). Zapisz klucz agentów i IP. Opcja 2 instaluje na podstawie IP i klucza. Logowanie w przeglądarce przez HTTP, użytkownik admin. Działanie tylko w zaufanej, odizolowanej sieci. Panel i agenci nie szyfrują transmisji. Nie przekierowuj portów w routerze.

## Panel i KEY21

- PC ↔ przełącza profile. Krótki KEY21 robi to samo. Przytrzymanie od 0,7 do poniżej 3 s przełącza wykresy. Dłuższe przywraca LCD. Po puszczeniu może wystąpić krótka przerwa związana z resetem LCD na GPIO4.
- Wybierz profil, do czterech wierszy i do dwóch wykresów. Ustaw Ukryj dla zbędnych pól. Zostaw co najmniej jeden wiersz i jeden wykres na profil. Kolor i rozmiar tekstu są osobne dla obu komputerów. Rozmiar 12, 16 lub 22 px dotyczy treści, nagłówek pozostaje stały. Długie teksty mogą być zmniejszane automatycznie.
- Zapisz układ utrwala też jasność 10–100%, odświeżanie 500–2000 ms, zakres wykresów i przełączanie. Historia 30 s, 2 min i 10 min powstaje równolegle w RAM od startu. Szybkie wykresy mogą powtarzać ostatnią próbkę. Temperatura ma skalę 100 °C, moc 200 W, pamięć i liczba gości względem całości. Przerwa na wykresie oznacza brak pomiaru.
- Automatyczne przejście na PVE działa po 12 s ciszy Windows lub około 15 s bez danych od uruchomienia. Gdy Windows jest offline, automatyczna rotacja jest wstrzymana. Ręczne przełączanie nadal działa. Brak danych nie dowodzi wyłączenia komputera.

## Temperatura i7-8750H

Zainstaluj osobno [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases). Uruchom z uprawnieniami potrzebnymi do odczytu czujników i sprawdź CPU Package. Włącz serwer WWW w Options → Remote Web Server, port 8085. Ogranicz go do komputera lokalnego, nie udostępniaj portu 8085 sieci. Agent czyta http://127.0.0.1:8085/data.json co około 2 s. Potrzebuje pola CPU Package z wartością temperatury. Ustaw autostart programu, jeśli ma działać po zalogowaniu. Bez działającego źródła lub przy wymaganym logowaniu pojawi się --. Sam agent startuje jako usługa przed zalogowaniem. W edytorze wybierz Temperatura CPU dla Windows. Temperaturę GPU dostarcza nvidia-smi.

## Proxmox i maszyna z GTX 1660 SUPER

Na host skopiuj razem nexus, install.sh, guest-snapshot.py oraz change-ip.sh. W tym katalogu jako root uruchom:

```bash
bash install.sh pve
systemctl status nexus-monitor nexus-guests.timer
journalctl -u nexus-guests.service -n 15
```

Podaj IP i klucz z instalacji. Jeśli istniejący klucz jest zapisany wyłącznie w /opt/nexus/nexus.conf, zachowaj go lokalnie przed reinstalacją. Timer uruchamia pvesh co około 15 s jako root. Do /run/nexus-guests/list.json trafiają tylko typ, VMID, nazwa i status gości klastra. Plik jest czytelny dla lokalnych użytkowników hosta. Agent działa oddzielnie z DynamicUser. Dane starsze niż 45 s wygasają. W panelu rozwiń Proxmox, aby sprawdzić listę. Liczniki dotyczą całego klastra, lista ma limit 1500 bajtów, nazwy są skracane do 24 znaków ASCII. W edytorze PVE wybierz liczniki VM lub LXC. Kreski oznaczają brak danych. K10temp jest opcjonalny.

Na VM z przekazaną kartą sprawdź nvidia-smi. Dotychczasowy agent GPU może zostać. Dla nowej instalacji w Linuksie z systemd jako root uruchom bash install.sh vm, a w Windows x64 jako administrator .\\install.ps1 -Role vm obok nexus.exe. Nie instaluj roli vm na hoście. Agent używa GPU NVIDIA o indeksie 0. VM OFF wskazuje brak sygnału agenta GPU.

## Zmiana IP

1. Panel → Sieć. Wybierz DHCP lub wolny prywatny adres IPv4 z puli poza automatycznym przydziałem routera. Ustaw bramę i maskę swojej sieci. Przykład dla sieci 192.168.1.0/24 to 192.168.1.103, 192.168.1.1 i 255.255.255.0. Upewnij się, że IP jest wolne.
2. Kliknij Testuj adres. Po restarcie wejdź na nowy adres HTTP i kliknij Potwierdź adres w ciągu 120 s. Przy DHCP sprawdź dzierżawę w routerze. Bez potwierdzenia ESP32 restartuje się z poprzednią konfiguracją. Wcześniejszy tryb DHCP może przydzielić inne IP. Odłączenie zasilania w trakcie próby również kończy próbę po pierwszym odczytaniu ustawień testowych.
3. Po potwierdzeniu zaktualizuj adres w każdej usłudze. Laptop → Nexus-USB.exe, opcja 3 i nowy IP. Linux → bash change-ip.sh jako root. Windows VM → .\\install.ps1 -Role vm i zachowaj klucz. Hasło panelu i klucz agentów nie zmieniają się.

## Kolejne aktualizacje OTA

Po przejściu na 5.0 otwórz Aktualizacja firmware przez Wi-Fi. Sprawdź sumę SHA-256 pobranego pliku, wybierz wyłącznie zgodny plik OTA dla IdeaSpark i kliknij Wgraj OTA. Nie odłączaj zasilania. Panel sprawdza uwierzytelnienie, format i znacznik zgodności, a ESP32 zapisuje do drugiej partycji i sprawdza obraz przed zmianą rozruchu. Nie ma podpisu cyfrowego ani automatycznego wycofania po nieudanym starcie. Nie aktualizuj przez niezaufaną sieć. Po restarcie sprawdź /health. Wersja Public zastąpi krój Sony.

Powrót do 4.2 bez wcześniejszych aktualizacji przez Wi-Fi jest możliwy przez USB z pliku 4.2 pod 0x10000, bez Erase all. Po zmianie aktywnej partycji przez OTA użyj pełnego obrazu ratunkowego 4.2 pod 0x0, co wymaga ponownej konfiguracji. Pliki 4.2 z fontem Sony są w osobistej paczce. Nie publikuj ich bez odpowiedniej licencji.

Sprawdzono kompilację i testy programowe. Pierwsze uruchomienie na docelowej płytce, OTA, jasność, zmiana IP i integracje usług wymagają weryfikacji sprzętowej.
