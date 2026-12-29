// PandoraOS: after fpvOS_flasher's own devices/fpvos-p1-aio.js (GPL v3). The BETAFPV P1 AIO: 32 MiB SPI NOR,
// two banks; fpvOS's updater (hardware "P1_AIO", serial "fpvos-p1-aio") rewrites its own bank, "stock" erases
// the boot record that selects it. The way from BETAFPV's firmware is the program's (p1aio.go).
import { ASCENT_TRANSPORT, ASCENT_PROTOCOL } from '../transports/ascent.js';
import { defineDevice, fpvosVersion } from './common.js';
import { FPVOS_PREPARE, FPVOS_TRANSFER, FPVOS_INSTALL, FPVOS_REBOOT_VERIFY } from '../stages/fpvos.js';
import { parseFpvosBundle, bundleForBoard } from './fpvos-bundle.js';

const BOARD = 0x50314149;
export const parseP1AioBundle = (bytes) => parseFpvosBundle(bytes, {
  board: BOARD, boardName: 'BETAFPV P1 AIO', maxSize: 16777216,
  names: ['kernel.img', 'betafpv-p1-aio.dtb', 'rootfs.squashfs'],
  limits: [0x3a0000, 0x40000, 0x830000],
});
export const matchesFpvosP1Aio = (info) => info.name === 'fpvOS updater'
  && info.hardware === 'P1_AIO' && info.serial === 'fpvos-p1-aio' && info.status === 0;

export const FPVOS_P1_AIO = defineDevice({
  meta: {
    id: 'fpvos-p1-aio', name: 'BETAFPV P1 AIO · fpvOS', models: ['BETAFPV P1 AIO · fpvOS'],
    usb: [{ usbVendorId: 0x1d6b, usbProductId: 0x0104 }],
    deviceVersion: () => null,
    describe: (info) => ({ model: 'BETAFPV P1 AIO', fpvos: true, firmware: fpvosVersion(info) }),
    stockReturn: 'bank',
    identity: { matches: matchesFpvosP1Aio, normalMatches: (a, b) => matchesFpvosP1Aio(a) && matchesFpvosP1Aio(b) },
    image: { pattern: /\.fwu$/i, detect: (b) => bundleForBoard(b, BOARD), parse: parseP1AioBundle,
      columns: ['Component', 'Size', 'Offset', 'Update flag'],
      checks: (p) => [['Bundle SHA-256', p.sha256 ?? ''], ['Operation', 'Install fpvOS']] },
    notices: { flash: 'Keep external power connected.' },
  },
  transport: Object.freeze({ ...ASCENT_TRANSPORT, strictReplies: true,
    protocol: Object.freeze({ createSession: ASCENT_PROTOCOL.createSession, deviceMode: ASCENT_PROTOCOL.deviceMode }),
    // the NOR erases slowly, and the updater first checksums BETAFPV's whole bank
    timeouts: Object.freeze({ ...ASCENT_TRANSPORT.timeouts, connect: 30000, install: 15 * 60000 }) }),
  stages: { preflash: [FPVOS_PREPARE], flash: [FPVOS_TRANSFER, FPVOS_INSTALL], postflash: [FPVOS_REBOOT_VERIFY] },
});
