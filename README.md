# Nexus Monitor 5.2.0

Monitor Windows 11 i Proxmoxa na IdeaSpark ESP32-WROOM-32 z ekranem ST7789 135 × 240. Panel WWW i historia pomiarów działają na płytce.

**[Instalacja i aktualizacja z 4.2](START.md)** · [Pliki wydania](https://github.com/logik93/nexus-monitor/releases/tag/v5.2.0) · [Punkt powrotu 4.2](https://github.com/logik93/nexus-monitor/tree/recovery-4.2)

![Symulacja dashboardu z opcjonalnym fontem Sony Sketch EF](Nexus-test.png)

## Co oferuje wersja 5

- Windows x64 z ikoną w zasobniku, oknem Edge, diagnostyką lokalną i aktualizatorem Nexus-Admin.exe. Wybierz 4 do aktualizacji usługi 5.x.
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

Opcjonalnie dodaj własny Sony_Sketch_EF.ttf i uruchom bash build.sh --sony. Odpowiedzialność za licencję fontu spoczywa na dystrybutorze. W repozytorium pozostaje wariant DejaVu oraz podzbiór TFT_eSPI 2.5.23 z licencją w lib/TFT_eSPI. Wersja 5.2 jest przeznaczona do testów w zaufanej sieci lokalnej. Połączenie HTTP nie jest szyfrowane.
