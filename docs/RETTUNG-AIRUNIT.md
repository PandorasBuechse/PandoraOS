# Notfall: Ascent Lite+ über USB wiederherstellen

Nur nötig, wenn die Air Unit **gar nicht mehr startet** und der fpvOS Flasher sie nicht mehr erkennt. Sonst reicht der normale Weg über den [fpvOS Flasher](https://gehee.github.io/fpvOS_flasher/).

> Für Fortgeschrittene. Die Nutzung erfolgt auf eigene Gefahr.
> Der USB-Brennmodus sitzt im Chip (Hi3516CV610) selbst und bleibt immer erreichbar. Geschrieben wird nur das fpv-Dateisystem, Bootloader, Kernel und Werkskalibrierung bleiben unberührt.

## Dateien

Aus dem Release: `AirUnit-Rettung.zip` mit

| Datei | Zweck |
|---|---|
| `boot.bin` | Bootloader der Air Unit. Er wird **nur in den Arbeitsspeicher geladen, nicht gebrannt**. |
| `usrdata_working.ubi` | Ein funktionierendes fpv-Dateisystem |
| `pandora_recovery.xml` | Partitionstabelle für BurnTool |

Entpacke den Ordner nach **`C:\PandoraRecovery`**. Genau dieser Pfad ohne Leerzeichen ist wichtig, weil die XML darauf verweist.

## 1. Werkzeuge

1. **HiSilicon ToolPlatform** (getestet: 5.7.14 mit BurnTool 5.4.59). Den Eintrag für „Hi3516CV610 烧录“ findest du im [HiSilicon Developer Center](https://developers.hisilicon.com/cn/devcenter/tools). Die Seite kann eine Registrierung verlangen.
2. **USB-Treiber** mit [Zadig](https://zadig.akeo.ie/):
   - Air Unit im Brennmodus anschließen: Knopf an der Air Unit gedrückt halten und das USB-Kabel einstecken.
   - In Zadig: **Options › List All Devices**, das Gerät „USBBurn“ wählen (Hardware-ID `USB\VID_3361&PID_D001`). Falls es nicht auftaucht, über **Device › Create New Device** mit VID `3361` und PID `D001` anlegen.
   - Treiber **libusb-win32** wählen und **Install Driver** klicken.
   - Sonst meldet BurnTool „Failed to open the USB port“.

## 2. Einstellungen in ToolPlatform / BurnTool

1. **Chip**: Hi3516CV610
2. **Übertragung**: USB, **Flash-Typ**: SPI NAND
3. Modus: **Brennen nach Partition** (按分区烧写 / Burn by partition)
4. Partitionstabelle importieren: `C:\PandoraRecovery\pandora_recovery.xml`
5. **Prüfen:**
   - `boot`: Start 0, Länge 512K → **nicht angehakt**
   - `usrdata0`: Start 48M, Länge 32M → angehakt, `usrdata_working.ubi`
   - `usrdata1`: Start 80M, Länge 32M → angehakt, `usrdata_working.ubi`
   - Keine weiteren Zeilen (env, kernel, rootfs, factory …), Dateisystem jeweils „none“
   - **Niemals „Erase all / 全部擦除“ wählen!**

## 3. Brennen

1. Air Unit abziehen.
2. In BurnTool auf **Burn / 烧写** klicken.
3. Sofort danach den Knopf an der Air Unit gedrückt halten und das USB-Kabel einstecken. Halten, bis das Log losläuft.
4. Warten, bis **Success / 成功** erscheint. Dabei nicht abziehen.
5. Air Unit abziehen und normal mit Strom versorgen, dann 1–2 Minuten warten. Beim ersten Start richtet sie sich neu ein.

Danach die gewünschte PandoraOS-Air-Version ganz normal über den [fpvOS Flasher](https://gehee.github.io/fpvOS_flasher/) installieren.

## Probleme

- **„Failed to download fastboot“**: Es wurde nichts geschrieben. Timing wiederholen, also Knopf halten, einstecken und erst loslassen, wenn das Log läuft.
- **Gerät wird nicht gefunden**: Im Gerätemanager prüfen, ob „USBBurn“ ohne Warnzeichen erscheint und der libusb-win32-Treiber installiert ist.
