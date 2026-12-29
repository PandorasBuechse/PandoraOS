// The Caddx Ascent Goggles (CX10, board 401): the Ascent VRX's chip, NAND layout,
// container and signing key, with a panel, keys and radio pins of their own.
// Two profiles: with Caddx's firmware, and with fpvOS/PandoraOS. What the stock
// goggles answer is read out of Caddx's own programs (18.21.10: run.sh,
// ar_fpv_upgrade); the first real goggles (27 December 2026, 401-V1.1-1.0) answer
// the same and passed the check. Nothing has been installed on real ones yet.
import { ASCENT_TRANSPORT, ASCENT_PROTOCOL, deviceModeOf } from '../transports/ascent.js';
import { defineDevice, aswImage, sameFactoryIdentity, stockFirmware, fpvosVersion } from './common.js';
import { parseVrx } from './ascent-vrx.js';
import { parseFpvosBundle as parseBundle, bundleForBoard } from './fpvos-bundle.js';
import { FPVOS_PREPARE, FPVOS_TRANSFER, FPVOS_INSTALL, FPVOS_REBOOT_VERIFY } from '../stages/fpvos.js';
import { SEND_LOCATION } from '../stages/location.js';

const matchesStock = (info) => /^Ascent[_ ]google$/i.test(info.name ?? '')
  && (!info.firmware || /^Ascent_L_Gnd(?:_\d+_\d+_\d+)?$/i.test(info.firmware));
const cleanHardware = 'FPV-Ascent-Gnd-401-V0.0-0.0';
export const isStockGoggles = (info) => !!info && matchesStock(info) && /^Ascent_L_Gnd_\d+_\d+_\d+$/.test(info.firmware ?? '')
  && /^FPV-Ascent-Gnd-401-V\d+\.\d+-\d+\.\d+$/.test(info.hardware ?? '') && info.hardware !== cleanHardware
  && !!info.serial && info.status === 0 && info.detail === 'OK';

// Caddx's images are taken for the way back only (vrx-stock-restore.js).
const notHere = async () => { throw new Error('Caddx images are not installed on the Ascent Goggles from this page.'); };
const unit = Object.freeze({ board: 1, name: 'Ascent Goggles (L_Gnd)', prefix: 'Ascent_L_Gnd', what: 'The Ascent Goggles' });

export const ASCENT_GOGGLES = defineDevice({
  meta: {
    id: 'ascent-goggles', name: 'Ascent Goggles · Stock', models: ['Ascent Goggles · Stock'],
    usb: [{ usbVendorId: 0x1d6e, usbProductId: 0x0101 }],
    describe: (info) => ({ model: 'Caddx Ascent Goggles', fpvos: false, firmware: stockFirmware(info) }),
    leftInUpdateMode: (info) => matchesStock(info) && info.hardware === cleanHardware && !info.serial,
    updateModeModel: 'Caddx Ascent Goggles',
    identity: { matches: matchesStock, normalMatches: sameFactoryIdentity, updateMatches: () => false },
    image: aswImage({ prefix: 'Ascent_L_Gnd', board: 1, capacity: true, parse: (b, n, o = {}) => parseVrx(b, n, { ...o, unit }),
      checks: (p) => [
        ['Body SHA-256', p.shaCalc ? `${p.hashOk ? 'OK' : 'Mismatch'} · ${p.shaCalc}` : '', p.hashOk ? 'good' : ''],
        ['RSA signature', p.signatureOk == null ? '' : p.signatureOk ? 'OK · Caddx key' : 'Invalid', p.signatureOk ? 'good' : ''],
      ] }),
    notices: { flash: '' },
  },
  stages: { preflash: [notHere], flash: [notHere], postflash: [notHere] },
});

export const matchesFpvosF401 = (info) => info.name === 'fpvOS updater' && info.hardware === 'Gnd401'
  && info.serial === 'fpvos-ascent-f401' && info.status === 0;

export const FPVOS_F401 = defineDevice({
  meta: {
    diagnostics: Object.freeze({ host: '192.168.3.1' }),
    id: 'fpvos-f401', name: 'Ascent Goggles · fpvOS', models: ['Ascent Goggles · fpvOS'],
    usb: [{ usbVendorId: 0x1d6b, usbProductId: 0x0104 }],
    deviceVersion: () => null,
    deviceModes: (info) => deviceModeOf(info) !== null,
    bridgeKept: false,
    stockReturn: 'restore',
    describe: (info) => ({ model: 'Caddx Ascent Goggles', fpvos: true, firmware: fpvosVersion(info) }),
    identity: { matches: matchesFpvosF401, normalMatches: (a, b) => matchesFpvosF401(a) && matchesFpvosF401(b) },
    // what the goggles answer once Caddx's kernel is back
    stock: { usb: ASCENT_GOGGLES.meta.usb, matches: matchesStock, verified: isStockGoggles },
    image: { pattern: /\.fwu$/i, detect: (b) => bundleForBoard(b, 401),
      parse: (bytes) => parseBundle(bytes, { board: 401, boardName: 'fpvOS AR9311 / Gnd401', restore: true, maxSize: 21757952,
        names: ['kernel.img', 'ascent-f401.dtb', 'rootfs.cpio.uboot'], limits: [0x600000, 0x60000, 0x1000000] }),
      columns: ['Component', 'Size', 'Offset', 'Update flag'],
      checks: (p) => [['Bundle SHA-256', p.sha256 ?? ''], ['Operation', p.kind === 1 ? 'Restore original stock kernel/DTB' : 'Install fpvOS']] },
    notices: { flash: 'Keep external DC power connected. Shared kernel/DTB writes are not power-loss atomic.' },
  },
  transport: Object.freeze({ ...ASCENT_TRANSPORT, strictReplies: true,
    protocol: Object.freeze({ createSession: ASCENT_PROTOCOL.createSession, deviceMode: ASCENT_PROTOCOL.deviceMode }),
    timeouts: Object.freeze({ ...ASCENT_TRANSPORT.timeouts, connect: 30000, install: 15 * 60000 }) }),
  stages: { preflash: [FPVOS_PREPARE], flash: [FPVOS_TRANSFER, FPVOS_INSTALL], postflash: [FPVOS_REBOOT_VERIFY, SEND_LOCATION] },
});

// The two profiles of a unit, with Caddx's firmware and with fpvOS; both ways.
export const AR9311_PAIRS = Object.freeze({ 'ascent-vrx': 'fpvos-ar9311', 'ascent-goggles': 'fpvos-f401' });
