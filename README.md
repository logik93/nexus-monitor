# NEXUS Monitor 6.0.0

Monitor Windows 11 i Proxmox na ESP32 z LCD ST7789 135 × 240, CH340 i przyciskiem KEY21.

[Pobierz bieżące wydanie](https://github.com/logik93/nexus-monitor/releases/latest) • [Instalacja i aktualizacja](START.md)

- Aplikacja Windows x64 w zasobniku, konfiguracja USB i usługa w jednym EXE.
- Edytor WWW z podglądem LCD, zapisem PNG, wykresami, diagnostyką i konfiguracją IP.
- Oddzielne hasła admin i view. Konto view pozwala edytować ustawienia. HTTP tylko w zaufanej sieci lokalnej.
- Windows korzysta z TCP 49754, UDP 49753 i opcjonalnego USB. WWW można wyłączyć.
- Agenci Linux amd64 dla Proxmox i maszyny wirtualnej. Limit Wi-Fi TX 9,5 dBm.

## Budowanie publicznego wydania

Linux, Go 1.24, Python z Pillow, fonty DejaVu, arduino-cli z esp32:esp32@3.3.13. Wykonaj `bash build.sh`. Wyniki trafiają do `out/Public`. Wersja publiczna korzysta z DejaVu. Testy sprzętowe wymagają płytki, Windows i lokalnej sieci.
