// The page in English where the computer is not set to German (?lang=en / ?lang=de
// to choose). The page and the program are written in German; T() turns a German
// text - static, built from parts, or sent by the program - into English by its
// phrases, longest first. A phrase missing here simply stays German.
export const LANG = (() => {
  const q = new URLSearchParams(location.search).get('lang');
  if (q === 'de' || q === 'en') return q;
  return (navigator.language || 'de').toLowerCase().startsWith('de') ? 'de' : 'en';
})();

const P = [
  // Caddx firmware / recipes (1.1)
  ['PandoraOS enthält keine Dateien von Caddx. Der Patcher lädt einmal die Original-Firmware von Caddx (Ascent_V18.21.10.zip, ca. 350 MB, direkt von Caddx) und baut daraus PandoraOS auf deinem PC zusammen. Das fertige Image wird Bit für Bit gegen das geprüfte verglichen.', 'PandoraOS contains no files from Caddx. The patcher downloads Caddx\'s original firmware once (Ascent_V18.21.10.zip, about 350 MB, straight from Caddx) and builds PandoraOS from it on your PC. The finished image is compared bit for bit with the tested one.'],
  ['Original-Firmware von Caddx', 'Original Caddx firmware'],
  ['PandoraOS enthält keine Dateien von Caddx. Der Patcher baut PandoraOS aus der <b>Original-Firmware von Caddx</b> zusammen und braucht dafür <b>Ascent_V18.21.10.zip</b>.', 'PandoraOS contains no files from Caddx. The patcher builds PandoraOS from the <b>original Caddx firmware</b> and needs <b>Ascent_V18.21.10.zip</b> for it.'],
  ['Der automatische Download hat nicht geklappt. Bitte die ZIP selbst laden:', 'The automatic download did not work. Please download the zip yourself:'],
  ['Caddx-Wiki › Ascent HD Firmware</a> öffnen, bei <b>V18.21.10</b> (nicht der neuesten Version!) auf „Click to Download“ klicken.', 'Caddx wiki › Ascent HD Firmware</a>, and under <b>V18.21.10</b> (not the latest version!) click “Click to Download”.'],
  ['Hier „ZIP auswählen“ klicken und die geladene <b>Ascent_V18.21.10.zip</b> wählen (nicht entpacken).', 'Click “Choose zip” here and pick the downloaded <b>Ascent_V18.21.10.zip</b> (do not unpack it).'],
  ['ZIP auswählen', 'Choose zip'],
  ['Abbrechen', 'Cancel'],
  ['keine Datei für Patcher 1.1 im Release', 'no file for Patcher 1.1 in the release'],
  ['Das neueste Release enthält noch keine Datei für den Patcher 1.1 (.pandora). Unter „Eigene Datei“ die .pandora-Datei wählen.', 'The latest release has no file for Patcher 1.1 yet (.pandora). Choose the .pandora file under “Own file”.'],
  ['Das neueste Release enthält noch keine Datei für den Patcher 1.1: unter „Eigene Datei“ die .pandora-Datei wählen.', 'The latest release has no file for Patcher 1.1 yet: choose the .pandora file under “Own file”.'],
  ['Notfall-Rettungsdateien erstellen?', 'Create emergency files?'],
  ['Notfall-Rettungsdateien', 'Emergency files'],
  ['Für eine Air Unit, die gar nicht mehr startet (HiSilicon BurnTool, siehe Anleitung auf GitHub)', 'For an air unit that no longer starts (HiSilicon BurnTool, see the guide on GitHub)'],
  ['Nur für eine Air Unit, die <b>gar nicht mehr startet</b>. Der Patcher legt den Ordner', 'Only for an air unit that <b>no longer starts</b>. The patcher creates the folder'],
  ['an: den Bootloader der Air Unit und ein funktionierendes fpv-Dateisystem, beides aus der Caddx-Firmware und dem aktuellen PandoraOS Air gebaut.', 'with the air unit\'s bootloader and a working fpv file system, both built from the Caddx firmware and the current PandoraOS Air.'],
  ['Wie es weitergeht, steht in', 'What to do next is in'],
  ['Erstellen', 'Create'],
  ['Rettungsdateien in', 'Emergency files in'],
  ['Ordner öffnen', 'Open folder'],
  ['zuerst die Air-Firmware laden (Neuestes Release)', 'load the air firmware first (latest release)'],
  ['Weiter', 'Continue'],
  ['Patchen', 'Patch'],
  ['Ohne die Caddx-Firmware kann der Patcher PandoraOS nicht zusammenbauen.', 'Without the Caddx firmware the patcher cannot build PandoraOS.'],
  ['Keine Datei gewählt.', 'No file chosen.'],
  ['Die Caddx-Firmware fehlt.', 'The Caddx firmware is missing.'],
  ['Die Original-Firmware von Caddx konnte nicht automatisch geladen werden.', 'The original Caddx firmware could not be downloaded automatically.'],
  ['Prüfe die Caddx-Firmware im Zwischenspeicher …', 'Checking the cached Caddx firmware …'],
  ['Lade die Original-Firmware von Caddx', 'Downloading the original Caddx firmware'],
  ['ca. 350 MB', 'about 350 MB'],
  ['Prüfe die Caddx-Firmware …', 'Checking the Caddx firmware …'],
  ['Lese das Dateisystem der Caddx-Firmware …', 'Reading the Caddx firmware\'s file system …'],
  ['Baue das Image zusammen …', 'Building the image …'],
  ['Setze die Caddx-Teile ein …', 'Inserting the Caddx parts …'],
  ['Prüfe das fertige Image …', 'Checking the finished image …'],
  ['das zusammengebaute Image stimmt nicht Bit für Bit mit dem geprüften überein - abgebrochen, es wird nichts geschrieben', 'the built image does not match the tested one bit for bit - stopped, nothing is written'],
  ['die Kompression ergibt nicht dasselbe Ergebnis - abgebrochen, es wird nichts geschrieben', 'the compression does not give the same result - stopped, nothing is written'],
  ['das ist nicht die Caddx-Firmware V18.21.10 (Prüfsumme passt nicht) - bitte genau diese ZIP aus dem Caddx-Wiki laden', 'this is not the Caddx firmware V18.21.10 (checksum does not match) - please download exactly this zip from the Caddx wiki'],
  ['aus der Caddx-Firmware passt nicht (Prüfsumme)', 'from the Caddx firmware does not match (checksum)'],
  ['HiSilicon-Bibliotheken nicht ladbar', 'HiSilicon libraries could not be downloaded'],
  ['diese Rezeptdatei ist für das andere Gerät', 'this recipe file is for the other device'],
  ['keine PandoraOS-Rezeptdatei (.pandora)', 'not a PandoraOS recipe file (.pandora)'],
  ['Lade VRX-Rezept', 'Downloading VRX recipe'],
  ['Lade Air-Rezept', 'Downloading air recipe'],
  ['.pandora, .img.xz oder .img wählen', 'choose .pandora, .img.xz or .img'],
  ['.pandora oder Ascent_H_Sky_18_21_10.img wählen', 'choose .pandora or Ascent_H_Sky_18_21_10.img'],
  ['Baue ', 'Building '],
  [' von ', ' of '],
  // page
  ['Schreibt PandoraOS auf eine microSD-Karte für den Caddx Ascent VRX Pro.', 'Writes PandoraOS to a microSD card for the Caddx Ascent VRX Pro.'],
  ['Flasht PandoraOS Air per USB-Kabel. Air Unit direkt am PC anstecken (ohne Akku reicht).', 'Flashes PandoraOS Air over a USB cable. Plug the air unit straight into the PC (no battery needed).'],
  ['Angezeigt werden nur Wechseldatenträger (SD/USB), keine Festplatten.', 'Only removable drives (SD/USB) are listed, never hard disks.'],
  ['Nach dem Schreiben prüfen (dauert etwas länger)', 'Verify after writing (takes a little longer)'],
  ['⚠ Fragt Windows, ob die Karte formatiert werden soll: ', '⚠ If Windows asks to format the card: '],
  ['Abbrechen</b> klicken!', 'Cancel</b>!'],
  ['.img.xz oder .img wählen', 'choose .img.xz or .img'],
  ['Ascent_H_Sky_18_21_10.img wählen', 'choose Ascent_H_Sky_18_21_10.img'],
  ['Air Unit erneut auswählen', 'Select the air unit again'],
  ['Zurück auf Caddx-Firmware?', 'Back to the Caddx firmware?'],
  ['Zurück auf Caddx-Firmware', 'Back to Caddx firmware'],
  ['Zurück auf Caddx', 'Back to Caddx'],
  ['Noch keine Firmware geprüft.', 'No firmware checked yet.'],
  ['Lade Release von GitHub …', 'Loading the release from GitHub …'],
  ['Neuestes Release', 'Latest release'],
  ['Eigene Datei', 'Own file'],
  ['SD-Karte patchen', 'Patch SD card'],
  ['Air Unit patchen', 'Patch air unit'],
  ['Nicht verbunden.', 'Not connected.'],
  ['Brick-Schutz', 'Brick protection'],
  ['Protokoll', 'Log'],
  ['Verbinden', 'Connect'],
  ['Trennen', 'Disconnect'],
  ['Bereit.', 'Ready.'],
  ['Nutzung auf eigene Gefahr', 'use at your own risk'],
  ['Air-Flash-Code aus dem', 'air flashing code from the'],
  // SD
  ['Keine SD-Karte gefunden – Karte einstecken und ↻ drücken', 'No SD card found – insert one and press ↻'],
  ['Karten konnten nicht gelesen werden', 'Could not list the cards'],
  ['Wechseldatenträger', 'Removable drive'],
  ['Datenträger ', 'disk '],
  ['Laufwerk ', 'drive '],
  ['Bitte zuerst eine SD-Karte auswählen.', 'Choose an SD card first.'],
  ['Das Release ist nicht erreichbar. Unter „Eigene Datei“ ein Image wählen.', 'The release cannot be reached. Choose an image under “Own file”.'],
  ['Bitte unter „Eigene Datei“ ein Image auswählen.', 'Choose an image under “Own file”.'],
  ['SD-Karte überschreiben?', 'Overwrite the SD card?'],
  ['Alles auf dieser Karte wird <b>gelöscht</b> und durch', 'Everything on this card is <b>erased</b> and replaced by'],
  ['ersetzt.', '.'],
  ['Vorhandene Dateien sichern?', 'Save the files on the card?'],
  ['Auf der Karte sind Dateien (z. B. Aufnahmen, Logs, Flugberichte). Sollen sie vorher auf deinen PC kopiert werden?', 'The card holds files (recordings, logs, flight reports). Copy them to your PC first?'],
  ['Ziel: Dokumente', 'To: Documents'],
  ['&lt;Datum&gt;', '&lt;date&gt;'],
  ['Ja, sichern', 'Yes, save them'],
  ['Nein, nicht sichern', 'No'],
  ['Sichere Dateien', 'Saving files'],
  ['Dateien gesichert', 'files saved'],
  ['Keine Dateien auf der Karte', 'No files on the card'],
  ['Ordner öffnen', 'Open folder'],
  ['Gesicherte Dateien', 'Saved files'],
  ['Windows fragt gleich nach Admin-Rechten: mit <b>Ja</b> bestätigen.', 'Windows will ask for admin rights: answer <b>Yes</b>.'],
  ['Warte auf die Admin-Freigabe (Windows fragt)', 'Waiting for admin rights (Windows asks)'],
  ['Karte wird vorbereitet', 'Preparing the card'],
  ['Schreibe PandoraOS auf die Karte', 'Writing PandoraOS to the card'],
  ['Prüfe die Karte', 'Verifying the card'],
  ['Fertig: PandoraOS ist auf der Karte und geprüft', 'Done: PandoraOS is on the card and verified'],
  ['Fertig: PandoraOS ist auf der Karte', 'Done: PandoraOS is on the card'],
  ['Karte auswerfen, in den VRX Pro stecken und einschalten.', 'Eject the card, put it in the VRX Pro and power up.'],
  ['Keine Admin-Freigabe erhalten: die Karte wurde nicht verändert.', 'No admin rights given: the card was not changed.'],
  ['Lade VRX-Image', 'Downloading VRX image'],
  ['Lade Air-Image', 'Downloading air image'],
  ['Lade ', 'Downloading '],
  [' von ', ' of '],
  ['Übernehme ', 'Taking '],
  ['Weiter', 'Continue'],
  // air
  ['Firmware geprüft. „Air Unit patchen“ drücken.', 'Firmware checked. Press “Patch air unit”.'],
  ['Firmware geprüft. Jetzt die Air Unit verbinden.', 'Firmware checked. Now connect the air unit.'],
  ['Release nicht erreichbar: eigene Datei wählen.', 'Release not reachable: choose your own file.'],
  ['Release wird noch geladen …', 'Loading the release …'],
  ['Image darf geflasht werden', 'Image may be flashed'],
  ['<b>GESPERRT:</b> dieses Image wird nicht geflasht', '<b>BLOCKED:</b> this image will not be flashed'],
  ['✖ Brick-Schutz: dieses Image wird nicht geflasht.', '✖ Brick protection: this image will not be flashed.'],
  ['Air Unit verbunden.', 'Air unit connected.'],
  ['Verbinde …', 'Connecting …'],
  ['Air Unit patchen?', 'Patch the air unit?'],
  [' auf deine ', ' onto your '],
  ['flashen.', ''],
  ['Air Unit während des Vorgangs <b>nicht abziehen</b>. Sie startet am Ende neu.', 'Do <b>not unplug</b> the air unit meanwhile. It restarts at the end.'],
  ['Patchen', 'Patch'],
  ['Umschalten', 'Switch'],
  ['Die Air Unit startet neu. Chrome/Edge braucht sie noch einmal: <b>„Air Unit erneut auswählen“</b> klicken und sie in der Liste wählen.', 'The air unit restarts. Chrome/Edge needs it again: click <b>“Select the air unit again”</b> and pick it.'],
  ['✔ Fertig in ', '✔ Done in '],
  ['Die Air Unit meldet jetzt ', 'The air unit now reports '],
  ['Die Air Unit startet neu.', 'The air unit is restarting.'],
  ['Im VRX unter INFO › Air-App sollte die neue Version stehen.', 'The VRX shows the new version under INFO › Air app.'],
  ['Falls die Air Unit nicht mehr reagiert: USB und Strom abziehen, wieder anstecken, neu verbinden und erneut patchen.', 'If the air unit stops answering: unplug USB and power, plug back in, connect and patch again.'],
  ['✖ Dieser Browser kann kein Web Serial. Den Patcher in Edge oder Chrome öffnen.', '✖ This browser has no Web Serial. Open the patcher in Edge or Chrome.'],
  ['✖ Die Air Unit antwortet nicht. Ein paar Sekunden warten, bis sie gestartet ist, dann neu verbinden. Andere USB-Geräte (Flugcontroller) abziehen.', '✖ The air unit does not answer. Wait a few seconds for it to start, then connect again. Unplug other USB devices (flight controllers).'],
  ['✖ Dieses Gerät wird nicht unterstützt.', '✖ This device is not supported.'],
  ['Diese Air Unit läuft schon mit der Caddx-Firmware.', 'This air unit already runs the Caddx firmware.'],
  ['Die Air Unit startet die Caddx-Originalfirmware, die auf ihrem zweiten Speicher liegt.', 'The air unit starts the original Caddx firmware kept on its second bank.'],
  ['PandoraOS bleibt installiert, startet aber erst wieder, wenn du es hier erneut patchst.', 'PandoraOS stays installed but starts again only once you patch it here.'],
  ['✔ Die Air Unit startet jetzt die Caddx-Firmware.', '✔ The air unit now starts the Caddx firmware.'],
  ['✔ Die Air Unit startet neu in die Caddx-Firmware.', '✔ The air unit restarts into the Caddx firmware.'],
  // checks from the program
  ['Space Fixup (Brick-Schutz)', 'Space fixup (brick protection)'],
  ['gesetzt, Image ist sicher gebaut', 'set, image built safely'],
  ['FEHLT: so gebaut startet die Air Unit nicht (rote LED)', 'MISSING: built like this the air unit does not start (red LED)'],
  ['Prüfsumme (CRC32)', 'Checksum (CRC32)'],
  ['Größe im Kopf', 'Size in header'],
  ['Kopf sagt', 'header says'],
  ['im Kopf', 'in header'],
  ['berechnet', 'computed'],
  ['UBI-Dateisystem', 'UBI file system'],
  ['Blöcke gelesen', 'blocks read'],
  ['unlesbar', 'unreadable'],
  ['gefunden', 'found'],
  ['nicht found', 'not found'],
  ['Dateiname', 'File name'],
  ['Größe', 'Size'],
  ['(erwartet', '(expected'],
  // header
  ['Neuestes Release: ', 'Latest release: '],
  ['eigene Dateien gehen trotzdem', 'your own files still work'],
  ['nicht erreichbar', 'not reachable'],
];
P.sort((a, b) => b[0].length - a[0].length);

export function T(s) {
  if (LANG === 'de' || s == null) return s;
  let out = String(s);
  for (const [de, en] of P) if (out.includes(de)) out = out.split(de).join(en);
  return out;
}

// The static page, once.
export function translatePage() {
  if (LANG === 'de') return;
  document.documentElement.lang = 'en';
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  const nodes = [];
  while (walk.nextNode()) nodes.push(walk.currentNode);
  const EXACT = { 'Karte': 'Card', 'SD-Karte ': 'SD card ', 'Air Unit ': 'Air unit ', 'Air Unit': 'Air unit', 'Firmware': 'Firmware' };
  for (const n of nodes) if (n.nodeValue.trim()) n.nodeValue = EXACT[n.nodeValue] ?? T(n.nodeValue);
  for (const el of document.querySelectorAll('[title]')) el.title = T(el.title);
  document.querySelector('#sd-hint').innerHTML = T(document.querySelector('#sd-hint').innerHTML);
}
