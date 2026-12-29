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
  devices/ascent-goggles.js (new), devices/ascent-vrx.js, devices/index.js, flasher.js,
  stages/ar9311-bootstrap.js, stages/fpvos.js, stages/vrx-stock-restore.js,
  assets/ar9311-updater/f401-v1  the Caddx Ascent Goggles CX10 (board 401): the Ascent VRX's
                        way there and back with a RAM updater and stock checks of their
                        own; the updater is built from our branch cx10 of fpvOS, which
                        starts from its pull request 63 (2026-12-25)
  stages/ar9311-check.js (new), stages/ar9311-bootstrap.js, assets/ar9311-updater/f401-check-v1
                        "check only" for the Ascent Goggles: a program without an
                        installer, built from our branch cx10-naechste of fpvOS
                        (tools/fpvos-update/build-check-f401.sh) (2026-12-27; it also
                        reads Caddx's system, compared with devices/goggles-system.js (new))
