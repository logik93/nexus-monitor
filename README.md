# Nexus Monitor

Monitor Windows 11 i Proxmoxa na ESP32 z ekranem ST7789 240 × 135. Agenci wysyłają dane bezpośrednio do płytki. Panel WWW na ESP32 pokazuje bieżącą klatkę i pozwala zmieniać parametry, kolory oraz odświeżanie co 500–2000 ms.

![Symulacja wyświetlacza na przykładowych danych](Nexus-test.png)

## Uruchomienie bez kompilacji

1. Pobierz [Nexus-ESP32.bin](https://github.com/logik93/nexus-monitor/raw/refs/heads/master/downloads/Nexus-ESP32.bin) oraz [Nexus-agents.zip](https://github.com/logik93/nexus-monitor/raw/refs/heads/master/downloads/Nexus-agents.zip).
2. Przeczytaj **[instrukcję pierwszego uruchomienia](START.md)**. Scalony obraz wgrywa się od **0x0**. Zapis nadpisuje program i ustawienia.
3. Po zobaczeniu USB SETUP skonfiguruj Wi-Fi skryptem usb.ps1 z ZIP. Zainstaluj usługi w rolach win, pve oraz vm.

[Sumy kontrolne](downloads/SHA256SUMS.txt) · [Licencja fontu w publicznej binarce](downloads/DejaVu-LICENSE.txt)

## Opcjonalna budowa ze źródeł

Potrzebujesz Go 1.19 lub nowszego, Pythona 3 i płytki opisanej w [instrukcji](START.md). Polecenia dla Bash wykonaj w głównym katalogu repozytorium.

1. Zainstaluj DejaVu Sans Bold lub umieść DejaVuSans-Bold.ttf w katalogu projektu. Zrzut pokazuje opcjonalny wariant [Sony Sketch EF](https://fonts2u.com/sony-sketch-ef.font). Dla niego użyj własnego Sony_Sketch_EF.ttf oraz polecenia `python font.py --sony` zamiast `python font.py`. Sprawdź licencję przed udostępnianiem.
2. Zbuduj agentów i wygeneruj bitmapy znaków.

```bash
python -m pip install Pillow platformio
python font.py
(cd agent && go test -mod=vendor ./...)
(cd agent && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus .)
(cd agent && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -o ../nexus.exe .)
python -m platformio run
```

3. Po wykonaniu kopii poprzedniego programu podłącz płytkę i wgraj firmware poleceniem `python -m platformio run -t upload`. To zastępuje krok wgrywania scalonego obrazu w instrukcji. Sam plik firmware.bin z PlatformIO nie jest scalonym obrazem.
4. Od kroku `usb.ps1` postępuj według [START.md](START.md). Agent GPU dla GTX 1660 SUPER musi działać w maszynie wirtualnej, do której przekazano kartę.

## Stan projektu

Wersja testowa. Sprawdzono kompilację i symulację renderowania. Testy na fizycznej płytce oraz z usługami i kartami NVIDIA pozostają do wykonania. Panel i agenci używają HTTP bez szyfrowania. Korzystaj wyłącznie w zaufanej sieci lokalnej.
