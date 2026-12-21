# NEXUS Monitor 6.1.0

Monitor Windows 11 i Proxmox na ESP32 z LCD ST7789 135 × 240, CH340 i przyciskiem KEY21.

[Pobierz bieżące wydanie](https://github.com/logik93/nexus-monitor/releases/latest) • [Instalacja i aktualizacja](START.md)

- Aplikacja Windows x64 w zasobniku, konfiguracja USB i usługa w jednym EXE.
- Edytor WWW z podglądem LCD, zapisem PNG, wykresami, diagnostyką i konfiguracją IP.
- Oddzielne hasła admin i view. Konto view pozwala edytować ustawienia. HTTP tylko w zaufanej sieci lokalnej.
- Windows korzysta z TCP 49754, UDP 49753 i opcjonalnego USB. WWW można wyłączyć.
- Agenci Linux amd64 dla Proxmox i maszyny wirtualnej. Limit Wi-Fi TX 9,5 dBm.

## Zrzuty ekranu

Zrzuty pochodzą z renderera aplikacji Windows w wersji publicznej. Przedstawiają dane testowe.

### Monitor w zasobniku

![Kompaktowy monitor z wykresami CPU i RAM](docs/Nexus-Monitor.png)

### Ekran sieciowy Windows i Proxmox

Przytrzymaj KEY21 przez 0,7–3 s i puść, aby przełączyć widok. Ekran Sieć pokazuje prędkość pobierania i wysyłania, liczniki pakietów wybranej karty i ping do ESP32. Zegar synchronizuje się z agentem.

![Podgląd LCD i ustawienia Windows](docs/Nexus-Admin0.png)

### Wydajność ESP32

Taktowanie SPI wyświetlacza można zmienić w panelu Windows i WWW. Przytrzymanie KEY21 przez co najmniej 3 s podczas pracy przywraca 20 MHz.

![Wydajność i wybór 10, 20 lub 40 MHz](docs/Nexus-Admin4.png)

## Budowanie publicznego wydania

Linux, Go 1.24, Python z Pillow, fonty DejaVu, arduino-cli z esp32:esp32@3.3.13. Wykonaj `bash build.sh`. Wyniki trafiają do `out/Public`. Wersja publiczna korzysta z DejaVu. Testy sprzętowe wymagają płytki, Windows i lokalnej sieci.
