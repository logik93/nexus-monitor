# Diagnostyka NEXUS Monitor z Computer Use

Skopiuj poniższy blok do lokalnej sesji z dostępem do aplikacji Windows. Otwórz wcześniej NEXUS Monitor. Jeśli masz raport JSON, prywatne źródła lub paczkę referencyjną, udostępnij je w tej sesji. Sam tekst promptu nie zapewnia dostępu do pulpitu.

```text
@Computer

Przeprowadź diagnostykę NEXUS Monitor na moim komputerze Windows 11.
Pracuj po polsku. Zacznij od sprawdzenia, czy widzisz lokalne okno NEXUS
Monitor i masz dostęp do projektu. Podaj, co faktycznie udało się otworzyć.
Jeżeli nie widzisz pulpitu, opisz ograniczenie i wykonaj dostępne testy
na kodzie i raportach. Wyraźnie oddziel symulację od pomiarów sprzętowych.

1. Cel i zasady pracy

Ustal przyczynę przerw w telemetrii i wylogowywania podczas diagnostyki.
Odtwórz problem, wprowadź poprawki w lokalnej kopii, skompiluj i przetestuj.
Przed zmianami sprawdź stan Git, zachowaj lokalne zmiany i przygotuj powrót
do działającej wersji. Pracuj tylko na składnikach NEXUS.

Możesz wykonywać lokalną diagnostykę, analizować kod, budować binarki
i obsługiwać interfejs NEXUS. Poproś o zgodę przed wgraniem firmware,
zatrzymaniem usług produkcyjnych, instalacją sterowników, zmianą routera,
ingerencją w Proxmox lub VM oraz publikacją na GitHubie.
Nie wyłączaj ochrony Windows ani zapory. Pozwól mi wpisać hasło w aplikacji.
Nie ujawniaj kluczy, haseł, nexus.conf ani prywatnych danych w raportach.

2. Projekt i sprzęt referencyjny

Repozytorium https://github.com/logik93/nexus-monitor
Instrukcja płytki https://manuals.plus/asin/B0GZT2ZSPB
Ustal lokalny katalog projektu, adres ESP32, bramę i port COM z konfiguracji
oraz stanu Windows. Nie zakładaj stałego adresu IP. Odczytaj /health z płytki.

MAM / IdeaSpark ESP32-WROOM-32, ST7789 1,14 cala 135 × 240, poziomo 240 × 135.
CH340, USB-A do USB-C z laptopa, Wi-Fi 2,4 GHz. Przyciski EN, BOOT, KEY21.
ST7789_2_DRIVER, MOSI 23, SCLK 18, CS 15, DC 2, BL 32, SPI 40 MHz.
TFT_RST = -1. Zachowaj osobną obsługę GPIO4 i ponowną inicjalizację LCD
z poprawki 4.2. Po naciśnięciu KEY21 ekran wcześniej pozostawał czarny.
Krótkie naciśnięcie zmienia hosta, 0,7–3 s przełącza paski i wykresy,
a przytrzymanie co najmniej 3 s i puszczenie wznawia LCD.

Windows 11, Core i7-8750H, GTX 1070, 32 GB RAM, Ethernet, usługa NexusMonitor.
Proxmox, Ryzen 5 3600, GTX 1660 Super przekazana do maszyny wirtualnej.
Host i VM mają osobne agenty. GPU odczytuj z VM.

Zachowaj natywny EXE z ikoną w zasobniku, bez WebView i otwierania przeglądarki.
Małe okno zawiera dane, wykresy i przycisk Administracja. Duży panel wymaga
logowania. Zachowaj WWW, podgląd LCD, OTA, zmianę IP, wybór metryk, fontów,
kolorów, jasności, historii i odświeżania 500–2000 ms. Sprawdź CPU, GPU,
temperatury, VRAM, pobór mocy, VM, kontenery i RAM w formacie 9,9 GB z 32 GB.

3. Historia i objawy

5.1.0 — podgląd WebSocket i długie przerwy danych.
5.2.0 — administracja i diagnostyka Windows.
5.3.2 — UDP 49753, ACK, zapasowy HTTP, ICMP i profile Wi-Fi.
Wersje eksperymentalne mogą występować tylko w prywatnych kopiach.
5.3.3 — osobne zadanie UDP i przesyłanie zmienionych wierszy LCD.
5.3.4 — ponowienie UDP, równoległy ping bramy i ESP32, dwa testy czasowe.
5.3.5 — opcjonalny USB z powrotem do sieci, kopie pomiarów co 30 s
i zmiany w obsłudze sesji. Ustal, które funkcje są dostępne w badanej wersji.

Objawy obejmują opóźnienia ping rosnące z 4–7 do 100–200 ms, timeouty HTTP
około 1500 ms, zatrzymanie WWW i podglądu, OFFLINE na LCD oraz wylogowanie
po kilku minutach. Sprawdź przejście na paski z KEY21 i z panelu oraz
kilka minut ciągłej pracy w tym trybie.

Przykład historyczny z 5.3.4, eksport ręczny bez rozpoczętej serii Windows.
Started było zerowe, Series puste, ESP32 zwróciło idle.
Windows od startu usługi
GatewayFails=0 GatewaySamples=825 BothLost=0 EspOnly=200 UDPRecovered=4
UDPok=1195 UDPmiss=8 Pings=825 PingFails=200 Sent=2291 Failed=303
Retries=170 MaxMs=1516
ESP32 od ostatniego uruchomienia
up=694 reset=3 mode=bars rssi=-47 drops=0 reason=0 retries=0 starts=1
frames=33 frameErrors=0 heap=142656 minHeap=54500 largest=51188
winAgeMs=227 winGapMaxMs=62039 httpMaxMs=49 wsMaxMs=0 drawMaxMs=5
losses=0 joinFails=0 lossReason=0 lastDownMs=0 maxDownMs=0 channel=6
udpOK=1167 udpSeq=55 gapBarsMs=62039 gapChartsMs=0 renderBarsMs=5
renderChartsMs=0 avgRowsBars=17 avgRowsCharts=0 spiMaxMs=19 initMaxMs=0
udpTask=1 pollMaxMs=58

Porównuj przyrosty z tych samych przedziałów czasu. Brak ACK nie dowodzi
utraty próbki. Zero próbek wykresów nie potwierdza ich stabilności.
Rozróżnij ręczne restarty, zanik dostępu IP i utratę połączenia Wi-Fi.

4. Diagnostyka

Sprawdź wersje panelu, usługi i firmware, ścieżki EXE, duplikaty agentów,
port CH340, ostatnie Nexus-test-*.json, ARP i ewentualny konflikt IP.
Porównaj ping bramy i ESP32 z HTTP, UDP, numerami sekwencji i ACK.
Zbadaj zachowanie przy zamkniętym WWW i przy wyłączonej aplikacji tray
z nadal działającą usługą. Przed zamknięciem zapisz pomiary.

Sprawdź tryby uśpienia Wi-Fi, b/g/n, pasmo 20 MHz, powody rozłączeń,
ponowne łączenie, zasilanie i zakłócenia USB. Zmieniaj jeden parametr naraz.
Przejrzyj priorytety i stosy zadań FreeRTOS, blokady, watchdog, framebuffer,
fragmentację heap, czas SPI, TCP, HTTP i WebSocket. Sprawdź, czy wysyłka
i ponowienia nie blokują następnych pomiarów.

Prześledź logowanie, 401 i 403, bezczynność, minimalizację i wylogowanie.
Porównaj odpowiedź na start testu ze stanem /study, jeśli jest obsługiwany.
Zweryfikuj zapis częściowy, powrót po zalogowaniu i końcowy raport JSON.
Po wylogowaniu usuń dane uwierzytelniające i zachowaj pomiary Windows.

5. Projekty porównawcze

Jeżeli dostępne, zbadaj archiwum
NerdMiner_v2_IdeaSpark1.9in-ST7789-Display-LCD-TFT-170x320-dev.rar
Sprawdź platformio.ini, src/wManager.cpp, src/mining.cpp,
src/NerdMinerV2.ino.cpp, sterowniki, SPI i konfigurację FreeRTOS.
Zweryfikuj wariant sprzętowy przed przenoszeniem ustawień.

Porównaj rozwiązania i licencje projektów
https://github.com/innocircuitslab/ESP32-Wireless-PC-Dashboard
https://github.com/codewitch-honey-crisis/espmon3
https://github.com/esp-cpp/wireless-debug-display

6. Poprawki i weryfikacja

Dla Windows preferuj skonfigurowany USB, następnie UDP i awaryjny HTTP.
Zachowaj uwierzytelnianie, agentów sieciowych Proxmox i VM oraz niezależność
telemetrii od LCD i WWW. Przywracaj transmisję bez restartu, gdy to możliwe.
Nie maskuj przerw przez wydłużenie progu OFFLINE.

Wykonaj testy i zapisz rzeczywisty czas każdego z nich.
A. Paski przez minimum 10 minut.
B. Wykresy przez minimum 10 minut.
C. Paski przy wstrzymanym zapisie SPI z aktywnym renderowaniem w pamięci.
D. Paski z alternatywnym trybem oszczędzania energii Wi-Fi.
E. UDP bez otwartego WWW.
F. UDP z aktywnym podglądem WWW.
G. USB z potwierdzeniami oraz powrót do sieci.
H. Odzyskiwanie po utracie łączności.
I. Wielokrotna zmiana widoku z KEY21 i panelu.
J. Końcowa próba stabilności przez co najmniej 60 minut, jeśli możliwa.

Wbudowane próby 7 min 30 s i 8 min traktuj jako testy wstępne.
Dla każdego etapu zanotuj wersje, transport, interwał, ping min/średni/max,
P95 i P99, brakujące odpowiedzi, błędy HTTP, przerwy danych, restarty,
obciążenie CPU, pamięć, czasy renderowania i SPI. Zapisz CSV lub JSON,
wykresy i porównanie przed zmianami i po nich. Wskaż brakujące pomiary.

7. Docelowe wydanie 5.4.0

Po potwierdzeniu poprawek przygotuj lokalnie EXE Windows x64 z usługą
i trayem, OTA.bin, pełny obraz flash, agentów Proxmox i VM, instrukcje
aktualizacji i odzyskiwania po polsku, CHANGELOG, SHA256SUMS oraz raport.
Zachowaj konfigurację IP, klucze, ustawienia LCD i OTA.
Oddziel prywatny wariant Sony Sketch EF od publicznego wydania z fontem
dopuszczonym do redystrybucji. Nie publikuj bez osobnej zgody.

Zacznij od odczytu stanu usługi, okna NEXUS i /health. Informuj o istotnych
wynikach. Zakończ listą potwierdzonych przyczyn, zmian, testów i ograniczeń.
```
