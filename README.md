# Nexus Monitor 5.3.2

Monitor Windows 11 i Proxmoxa na IdeaSpark ESP32-WROOM-32 z ekranem ST7789 135 × 240. Panel WWW i historia pomiarów działają na płytce.

**[Instalacja i aktualizacja z 4.2](START.md)** · [Pliki wydania](https://github.com/logik93/nexus-monitor/releases/tag/v5.3.2) · [Punkt powrotu 4.2](https://github.com/logik93/nexus-monitor/tree/recovery-4.2)

[Diagnostyka ESP32 i Windows — prompt do Computer Use](docs/diagnostyka-computer-use.md)

![Symulacja dashboardu z opcjonalnym fontem Sony Sketch EF](Nexus-test.png)

## Co oferuje wersja 5

- Natywne okno Win32 w zasobniku, dwa wykresy i przycisk Administracja. Logowanie danymi ESP32 otwiera edytor, aktualizacje i diagnostykę. Uruchom Nexus-5.3.2.exe. Firmware i agent Windows 5.3.2 obsługują UDP z potwierdzeniami, powrót do HTTP, ping oraz testowanie ustawień Wi-Fi przez 120 sekund.
- Podgląd WebSocket na porcie 81 z powrotem do HTTP na porcie 80 w razie awarii. Osobne zadania serwerów i LCD.
- Edycja wierszy i wykresów, trzy rozmiary tekstu, kolory, jasność PWM i historia do 10 minut.
- Temperatura CPU z lokalnego LibreHardwareMonitor, telemetria NVIDIA, VM i LXC z pvesh.
- Obsługa KEY21 i GPIO4, przejście na Proxmox po utracie Windows, DHCP lub statyczne IPv4 z potwierdzeniem.
- Aktualizacje aplikacji przez panel. Pierwsza aktualizacja z 4.2 wymaga USB od 0x10000, bez kasowania flash.

## Kompilacja w Linuksie

Użyj Go 1.19+, Pythona 3.12, DejaVu Sans Bold i poleceń poniżej. Skrypt tworzy katalog out z agentami x64, instalatorem, obrazami i sumami kontrolnymi.

```bash
python -m pip install platformio==6.1.18 Pillow==11.3.0 esptool==4.8.1
bash build.sh
```

Opcjonalnie dodaj własny Sony_Sketch_EF.ttf i uruchom bash build.sh --sony. Odpowiedzialność za licencję fontu spoczywa na dystrybutorze. W repozytorium pozostaje wariant DejaVu oraz podzbiór TFT_eSPI 2.5.23 z licencją w lib/TFT_eSPI. Wersja 5.3 jest przeznaczona do pracy w zaufanej sieci lokalnej. Połączenie HTTP nie jest szyfrowane.
