# NEXUS Monitor 6.1.0

## Z wersji 6.0.x, 5.9 lub 5.8
1. Zamknij WiFi LAB, inne monitory COM i wyłącz USB do pomiarów, jeśli zamierzasz programować po kablu. Zachowaj swoje dane dostępowe. Przy aktualizacji OTA nie kasuj flash.
2. W dotychczasowym panelu Windows wybierz Usługa i aktualizacje → Wgraj firmware OTA. Użyj wyłącznie pliku z końcówką OTA.bin. Poczekaj na restart urządzenia. Zamknij dotychczasowy program w zasobniku.
3. Uruchom Nexus-6.1.0.exe, zaloguj się dotychczasowym hasłem admin. Zaktualizuj agenta w Usługa i aktualizacje, potwierdź UAC. Przy migracji z 5.x otwórz Sieć i UDP → WWW i hasła. Włącz panel WWW, jeżeli był wyłączony. Ustaw własne hasło dla loginu view. Po migracji sprawdź je w nowym oknie prywatnym.
4. Na Proxmox i Linux VM w katalogu Linux jako root wykonaj bash update-agent.sh, jeśli klucz i adres są aktualne.

## Pierwsze uruchomienie, WiFi LAB lub starsze wersje
1. Przed pełnym wgraniem zapisz potrzebne ustawienia. Pełne kasowanie usuwa konfigurację, klucze i oba obrazy ESP32. Zamknij aplikacje używające COM i zatrzymaj usługę NexusMonitor, jeśli korzysta z USB.
2. Na komputerze podłącz ESP32 przewodem danych. W Chrome lub Edge otwórz https://espressif.github.io/esptool-js/ i połącz się z właściwym CH340. Przy instalacji od zera wykonaj Erase Flash, wybierz plik FULL-0x0.bin pod adres 0x0 i kliknij Program. Po zapisie rozłącz port, zamknij stronę i naciśnij EN.
3. Kiedy LCD pokaże USB SETUP, uruchom Nexus-6.1.0.exe → Konfiguracja USB. Zatwierdź UAC. Jeśli wykryto jeden port COM, formularz uzupełni go sam. Podaj sieć Wi-Fi 2,4 GHz, hasło do niej i dwukrotnie hasło administratora NEXUS. Zaczekaj na restart i IP. Zapisz prywatnie klucz agentów z komunikatu przed kliknięciem OK. Instalator weryfikuje połączenie, zastępuje usługę i włącza autostart ikony. Nie ma osobnego instalatora USB.
4. Jeśli urządzenie ma już ustawienia, wejście do USB SETUP wymaga przytrzymania KEY21 podczas resetu EN przez ok. 4 s. Ponowne użycie konfiguracji USB generuje nowy klucz także dla pozostałych hostów. Do zwykłej zmiany hasła użyj panelu administracyjnego.
5. Na Proxmox i Linux VM x86-64 przenieś zawartość katalogu Linux. Jako root w tym katalogu uruchom bash install.sh pve na hoście oraz bash install.sh vm na maszynie z przekazanym GPU. Podaj ten sam IP i nowy klucz agentów.

## Dostęp i zmiana haseł
W aplikacji Windows kliknij Administracja, wpisz IP płytki, login admin i hasło. W Sieć i UDP → WWW i hasła możesz włączyć WWW, sprawdzić wylosowane pierwsze hasło lub ustawić nowe, niezależne hasła dla view i admin. Hasło musi mieć 12–48 drukowalnych znaków ASCII bez spacji. Zapis każdego hasła restartuje płytkę. Odczekaj kilkadziesiąt sekund i zaloguj się ponownie. Własne hasła nie są pokazywane w menu. Zapisy pozostają po restarcie i standardowej aktualizacji OTA, pełne kasowanie flash je usuwa. Zmiana hasła nie zmienia klucza usług.

Panel WWW jest opcjonalny. W telefonie otwórz http://ADRES_IP_ESP32/ i zaloguj się jako view. To konto pozwala także edytować ekran i ustawienia sieci. Nie udostępniaj go do biernego oglądania. HTTP Basic nie szyfruje danych. Korzystaj tylko w zaufanej sieci, bez przekierowania portów. Po zmianie hasła zamknij stare sesje przeglądarki. Aplikacja Windows używa osobnego protokołu TCP 49754, pomiary Windows także UDP 49753 albo USB. Własny protokół nie był niezależnie audytowany. Hasła na ESP32 są zapisane w pamięci NVS bez szyfrowania flash.

W WWW ustaw widoki Windows i Proxmox, wiersze, wykresy, kolor, font i jasność. Zapisz PNG pobiera obraz LCD. Pauza zatrzymuje podgląd w tej karcie. OTA i zmiana haseł wymagają aplikacji Windows. Po zmianie IP potwierdź nowy adres w ciągu 120 s. Zmień też adres usług. Przyciskiem KEY21 przełączasz hosta, po 0,7–3 s widok, po co najmniej 3 s ponawiasz start LCD.
W Diagnostyka → Stan ESP32 sprawdź txDbm=9.50 i powerErr=0. Niższa moc może zmniejszać zasięg. EXE dla Windows x64 nie ma podpisu cyfrowego.

## Zmiany 6.1.0

- Zaktualizuj firmware i obydwa agenty. Po OTA z 6.0.x zachowaj dotychczasowe hasła i konfigurację Wi-Fi. Nie używaj ponownie konfiguracji USB, jeśli adres i klucz są aktualne.
- KEY21 krótko zmienia komputer. Przytrzymaj przez 0,7–3 s i puść, aby przełączyć widok. Kolejność to Paski → Wykresy → Sieć → Paski. Przycisk programu i WWW podaje nazwę następnego widoku.
- DOWN i UP pokazują średnią prędkość w Mb/s od ostatniej próbki (zwykle 1 s). RX i TX to sumy pakietów od uruchomienia lub wyzerowania licznika interfejsu. Agent wybiera kartę z adresem źródłowym trasy do ESP32. Na Proxmoxie może to być most vmbr0. Ruch przekazywany przez most między maszynami może nie wejść do tych sum.
- Ping mierzy czas ICMP z hosta do ESP32 w ms. Na Linux potrzebne jest polecenie ping (iputils-ping) z uprawnieniami dla usługi. Kreski oznaczają brak wyniku. Widok sieci i czas wymagają połączenia TCP 49754, także przy podstawowych pomiarach przez USB. Po 8 s bez próbki sieć pokazuje NETWORK OFFLINE.
- Zegar HH:MM:SS korzysta z czasu hostów i polskiej strefy z automatyczną zmianą czasu. Sprawdź synchronizację czasu na obu komputerach.
- Administracja → Wydajność lub panel WWW → SPI LCD. Wybierz 10, 20 lub 40 MHz. ESP zapamiętuje wybór. W razie zakłóceń przy 40 MHz przytrzymaj KEY21 przez co najmniej 3 s podczas normalnej pracy i puść, aby przywrócić 20 MHz. Nie naciskaj EN.
- W konfiguracji USB wybierz port CH340 z listy. Gdy widzisz kilka portów, sprawdź numer w Menedżerze urządzeń Windows.
