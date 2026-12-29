Copied from https://github.com/gehee/fpvOS_flasher (GPL v3) at commit aaf6a56.
Changed for PandoraOS on 2026-12-23, everything else is unchanged:
  stages/fpvos.js       a lost status reply is asked for again; a USB drop during
                        the installation or at the final reboot is reconnected and
                        the installed SHA-256 decides; the reconnect answer is reused
  devices/fpvos-p1-aio.js, index.js  the BETAFPV P1 AIO (2026-12-24)
  transports/ascent.js  a write the unit does not take times out; a command that is
                        to be sent once is never sent a second time
  devices/ascent-nexus.js (new), devices/index.js  the Caddx Nexus X5 / X5S (2026-12-24)
  stages/ascent.js      an installer that says 100 % before it has ended is asked once
                        more, or fpvOS's updater does not restart (2026-12-24)
  assets/ar9311-updater the updater for the Ascent VRX, built from fpvOS 2026.11.beta1
                        (1cdb3ac) with commit 2685b58 and our changes: of the kernel and
                        the device tree it writes only what differs (2026-12-24)
  stages/ascent.js      after an update the unit's version is compared with the one in the
                        image where that was sent under another name (../airguard.js)
  stages/vrx-stock-restore.js  Caddx' kernel is filled with zeros up to a multiple of 256
                        bytes: Caddx pads to 32 only, and the updater on the VRX refuses
                        such a kernel (2026-12-26)
  devices/common.js     a unit that calls its version "PandoraOS ..." is shown without
                        "fpvOS" before it (2026-12-25)
  devices/fpvos-p1-gnd.js, stages/fpvos.js, transports/ascent.js  the VR04 HD Pro: packages
                        of fpvOS 2026.12 (squashfs), the bridge to them, the unit's
                        device tree in its answer (2026-12-25)
