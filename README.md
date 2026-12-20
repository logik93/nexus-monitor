# Nexus Monitor

Monitor Windows 11 i Proxmoxa na ESP32 z ekranem ST7789 240 × 135. Agenci wysyłają dane bezpośrednio do płytki. Panel WWW na ESP32 pokazuje bieżącą klatkę i pozwala zmieniać parametry, kolory oraz odświeżanie co 500–2000 ms.

![Symulacja wyświetlacza na przykładowych danych](Nexus-test.png)

## Budowa ze źródeł

Potrzebujesz Go 1.19 lub nowszego, Pythona 3 i płytki opisanej w [instrukcji](START.md). Polecenia dla Bash wykonaj w głównym katalogu repozytorium.

1. Umieść własną kopię [Sony Sketch EF](https://fonts2u.com/sony-sketch-ef.font) jako `Sony_Sketch_EF.ttf`. Sprawdź licencję przed udostępnianiem firmware. Możesz użyć innego fontu po dopasowaniu rozmiaru w skrypcie.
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
