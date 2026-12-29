// 1.12.4: the fpvOS Flasher's modules (./fpvos, unchanged) speak English. D()
// is what they say, in the page's language, for the page's status lines only: the code goes
// on comparing the modules' own texts, and the log keeps them as they are. A
// text missing here stays English.
import { LANG, L } from './i18n.js';

const EXACT = {
  // the steps (ctx.step, progress)
  'Rebooting the unit into update mode': 'Das Gerät startet in den Update-Modus',
  'Rebooting into the selected clean-mode script': 'Das Gerät startet neu in den sauberen Modus',
  'Waiting for the unit to restart': 'Warte, bis das Gerät neu startet',
  'Waiting for the update-mode USB serial port': 'Warte auf den USB-Anschluss im Update-Modus',
  'Starting the update': 'Starte das Update',
  'Sending the firmware': 'Übertrage die Firmware',
  'Unit is checking the file': 'Das Gerät prüft die Datei',
  'Writing the firmware to flash': 'Schreibe die Firmware in den Speicher',
  'Unit is restarting': 'Das Gerät startet neu',
  'Done': 'Fertig',
  'Staging the one-shot VRX unlock script': 'Lege das einmalige Entsperr-Skript auf den VRX',
  'Arming the one-shot clean-mode selector': 'Stelle den einmaligen Start in den sauberen Modus ein',
  'Checking the bundled AR9311 RAM updater': 'Prüfe das mitgelieferte Update-Programm',
  'Staging the RAM updater (without starting installation)': 'Übertrage das Update-Programm (installiert noch nichts)',
  'Select this VRX’s RAM updater port; disconnect other VRXs': 'Den neuen Anschluss dieses VRX wählen, andere VRX vom PC trennen',
  'Select the goggles’ RAM updater port; disconnect other devices': 'Den neuen Anschluss der Brille wählen, andere Geräte vom PC trennen',
  'For the Ascent Goggles this version only has the check. Installing will come once it has been tested on real goggles.': 'Für die Ascent Goggles gibt es in dieser Version nur die Prüfung. Das Installieren kommt, wenn es auf einer echten Brille getestet ist.',
  'The check report is damaged.': 'Das Ergebnis der Prüfung kam beschädigt an.',
  'The check program did not restart the goggles.': 'Das Prüfprogramm hat die Brille nicht neu gestartet.',
  'Something else answered after the check.': 'Nach der Prüfung hat sich ein anderes Gerät gemeldet.',
  'Stock Ascent Goggles did not restart into the RAM updater.': 'Die Brille hat ihr Update-Programm nicht gestartet.',
  'Stock Ascent Goggles identity changed before bootstrap staging.': 'Am Kabel hängt nicht mehr dieselbe Brille.',
  'The bundled bootstrap requires healthy normal-mode Ascent Goggles on stock 18.21.10.': 'Dafür braucht es normal gestartete Ascent Goggles mit Caddx 18.21.10.',
  'Preparing fpvOS RAM recovery': 'Bereite das Update-Programm vor',
  'Sending fpvOS bundle': 'Übertrage das Paket',
  'Rebooting and verifying installed firmware': 'Das Gerät startet neu, prüfe die installierte Firmware',
  // what can go wrong
  'The unit disconnected.': 'Die Verbindung zum Gerät ist abgerissen.',
  'Cancelled.': 'Abgebrochen.',
  'The device has been lost.': 'das Gerät ist nicht mehr am USB',
  'The unit did not restart.': 'Das Gerät hat nicht neu gestartet.',
  'fpvOS did not disconnect for reboot.': 'Das Gerät hat nicht neu gestartet.',
  'Stock VRX did not restart into the RAM updater.': 'Der VRX hat sein Update-Programm nicht gestartet.',
  'fpvOS clean recovery identity was not verified.': 'Das Update-Programm auf dem Gerät hat sich nicht richtig gemeldet.',
  'AR9311 RAM updater identity/readiness was not verified.': 'Das Update-Programm auf dem VRX hat sich nicht richtig gemeldet.',
  'Selected port is not the AR9311 RAM updater USB identity.': 'Der gewählte Anschluss gehört nicht zum Update-Programm des VRX.',
  'Stock VRX identity changed before bootstrap staging.': 'Am Kabel hängt nicht mehr derselbe VRX.',
  'Stock firmware/identity is not eligible for the bundled AR9311 bootstrap.': 'Diese Caddx-Version auf dem VRX kennt der Patcher nicht.',
  'Invalid recovery transfer chunk limit.': 'Das Gerät hat eine unlesbare Antwort geschickt.',
  'Invalid transfer chunk size.': 'Das Gerät hat eine unlesbare Antwort geschickt.',
  'Invalid fpvOS installation status.': 'Das Gerät hat eine unlesbare Statusmeldung geschickt.',
  // the reasons fpvOS's updater gives (receiver.c, nand.c)
  'Update operation active; query status': 'es schreibt gerade noch',
  'restoration failed; retain backups and recover via console': 'die Sicherung ließ sich nicht zurückschreiben',
  'restoration failed; KEEP POWER ON; use USB RAM recovery': 'die Sicherung ließ sich nicht zurückschreiben',
  'installer killed while writing; KEEP POWER ON': 'das Schreiben ist mittendrin abgebrochen',
  'update failed; previous affected regions restored': 'Schreiben fehlgeschlagen, der alte Stand ist zurückgeschrieben',
  'reboot blocked by update state': 'Neustart gesperrt, weil etwas halb geschrieben ist',
  'transfer active': 'eine Übertragung läuft noch',
  'clean-mode preparation failed': 'der Update-Modus ließ sich nicht starten',
  'enter clean mode first': 'es ist nicht im Update-Modus',
  'installer failed; see console log': 'das Installationsprogramm ist abgebrochen',
  'verified only; not installed': 'nur geprüft, nicht installiert',
  'md5 fail': 'die Datei kam beschädigt an',
  'no reason given': 'kein Grund genannt',
  'stock return unsupported or preparation failed': 'das Umschalten geht mit dieser Version nicht oder ist fehlgeschlagen',
  'no stock firmware: the other bank holds fpvOS': 'auf dem zweiten Speicher liegt keine Original-Firmware mehr',
  'Failed to open serial port.': 'der Anschluss ist belegt oder weg',
  'The unit restarted during the installation and runs the Caddx firmware again.': 'Das Gerät hat während der Installation neu gestartet, darauf läuft wieder die Caddx-Firmware.',
  'The device did not come back.': 'Das Gerät hat sich nicht wieder gemeldet.',
  'The unit did not restart after the update.': 'Das Gerät ist nach dem Update nicht neu gestartet.',
  'The install did not finish within 10 minutes.': 'Die Installation war nach 10 Minuten nicht fertig.',
  'The unit sent a malformed update-status reply.': 'Das Gerät hat eine unlesbare Statusmeldung geschickt.',
  'The reconnected device does not match the original hardware profile/identity.': 'Das wieder verbundene Gerät ist nicht dasselbe wie vorher.',
  'A validated image and matching connected hardware profile are required.': 'Es braucht eine geprüfte Firmware und das passende verbundene Gerät.',
  'fpvOS installation timed out; retain power and inspect recovery status.': 'Die Installation hat zu lange gedauert. Den Strom dranlassen.',
  'fpvOS installed package SHA-256 was not verified after reboot.': 'Nach dem Neustart ließ sich die installierte Firmware nicht bestätigen.',
  'Original-stock restoration completed, but stock boot identity was not verified.': 'Die Caddx-Firmware ist zurückgeschrieben, ihr Start ließ sich aber nicht bestätigen.',
  'This Caddx VRX image has no stock kernel, device tree or system to go back to.': 'In dieser Caddx-Datei fehlen Kernel, Gerätebaum oder System.',
  'This file is not a firmware image this page knows.': 'Diese Datei ist keine Firmware, die der Patcher kennt.',
  'The bundled bootstrap requires a healthy normal-mode standard VRX on stock 17.5.3, 17.5.8 or 18.21.10.': 'Dafür braucht es einen normal gestarteten Ascent VRX mit Caddx 17.5.3, 17.5.8 oder 18.21.10.',
};
const PATTERNS = [
  [/^fpvOS refused (\S+) \(status (-?\d+)\): (.*)\.$/s, 'Das Gerät hat $1 abgelehnt (Status $2): $3.'],
  [/^fpvOS (\S+) reply damaged \((.*)\)\.$/s, 'Die Antwort des Geräts auf $1 kam beschädigt an ($2).'],
  [/^fpvOS has not installed the bundle \(state (-?\d+)\): (.*)$/s, 'Das Gerät hat die Firmware nicht installiert (Status $1): $2'],
  [/^The reconnected device does not match the original hardware profile\/identity\. Before: (.*)$/s, 'Das wieder verbundene Gerät ist nicht dasselbe wie vorher. Vorher: $1'],
  [/^Staging request rejected or damaged: (.*)\.$/s, 'Das Gerät hat das Update-Programm nicht angenommen: $1.'],
  [/^(?:Cannot load AR9311|AR9311 bootstrap|Unsupported AR9311|Invalid AR9311|Invalid bootstrap|Invalid bounded) .*$/s, 'Das mitgelieferte Update-Programm ist beschädigt oder fehlt. Den Patcher neu herunterladen.'],
  [/^Sending the firmware \((\d+)%\)$/, 'Übertrage die Firmware ($1 %)'],
  [/^Writing the firmware to flash \((\d+)%\)$/, 'Schreibe die Firmware in den Speicher ($1 %)'],
  [/^Verified unlocked update daemon \(version (.*)\)$/, 'Update-Programm entsperrt und geprüft (Version $1)'],
  [/^Writing to the unit failed: (.*)$/s, 'Senden an das Gerät fehlgeschlagen: $1'],
  [/^The unit did not answer (.*)\.$/, 'Das Gerät hat auf $1 nicht geantwortet.'],
  [/^The unit does not know (.*)\.$/, 'Das Gerät kennt $1 nicht.'],
  [/^The unit rejected the file: (.*)$/s, 'Das Gerät hat die Datei abgelehnt: $1'],
  [/^The unit rejected or miscounted chunk (\d+): (.*)$/s, 'Das Gerät hat Teil $1 abgelehnt oder falsch gezählt: $2'],
  [/^The unit reports update failure \(status (-?\d+)\)(.*)$/s, 'Das Gerät meldet ein fehlgeschlagenes Update (Status $1)$2'],
  [/^The unit reports: (.*)$/s, 'Das Gerät meldet: $1'],
  [/^Installed firmware does not match the requested image: (.*)$/s, 'Auf dem Gerät läuft nicht die gewählte Firmware, sondern: $1'],
  [/^fpvOS rejected bundle finalization: (.*)$/s, 'Das Gerät hat das Paket abgelehnt: $1'],
  [/^fpvOS installation failed \((-?\d+)\): (.*)$/s, 'Die Installation ist fehlgeschlagen ($1): $2'],
  [/^This image is for (.*), not (.*)\.$/, 'Diese Firmware ist für $1, nicht für $2.'],
];

export const FLASHER_SOURCE = { EXACT, PATTERNS }; // for tools/check-lang.py
// The other languages: FLASHER in lang/<xx>.js, by the English text or the pattern as written here.
const other = (key) => (Object.hasOwn(L.FLASHER ?? {}, key) ? L.FLASHER[key] : null);

export function D(s) {
  if (LANG === 'en' || typeof s !== 'string') return s;
  if (Object.hasOwn(EXACT, s)) return LANG === 'de' ? EXACT[s] : other(s) ?? s;
  for (const [re, de] of PATTERNS) {
    const m = re.exec(s);
    if (!m) continue;
    const to = LANG === 'de' ? de : other(String(re)) ?? other(re.source);
    return to ? to.replace(/\$(\d)/g, (_, n) => D(m[n] ?? '')) : s; // the unit's own reason in it as well
  }
  return s;
}
