// PandoraOS: the HGLRC Draco VRX running fpvOS or PandoraOS. Written after fpvos-steadydigital.js (same updater,
// other board number and names: fpvOS's backends/draco/profile.json). Without the step from HGLRC's own firmware:
// fpvOS's companion does that. Never tried on a real one.
import { deviceModeOf } from '../transports/ascent.js';
import { defineDevice, fpvosVersion } from './common.js';
import { FPVOS_STEADYDIGITAL } from './fpvos-steadydigital.js';
import { parseFpvosBundle as parseBundle, bundleForBoard } from './fpvos-bundle.js';

const parse = (bytes) => parseBundle(bytes, {
  board: 1146241871, boardName: 'fpvOS Draco', maxSize: 33554432,
  names: ['kernel.img', 'hglrc-draco.dtb', 'rootfs.squashfs'], limits: [6291456, 61440, 25165824],
});
export const matchesFpvosDraco = (info) => info.name === 'fpvOS updater'
  && info.hardware === 'DRACO_VRX' && info.serial === 'fpvos-draco' && info.status === 0;

const S = FPVOS_STEADYDIGITAL;
export const FPVOS_DRACO = defineDevice({
  meta: {
    diagnostics: S.meta.diagnostics, usb: S.meta.usb, stockReturn: 'bank',
    id: 'fpvos-draco', name: 'HGLRC Draco VRX · fpvOS', models: ['HGLRC Draco VRX · fpvOS'],
    deviceVersion: () => null, deviceModes: (info) => deviceModeOf(info) !== null,
    describe: (info) => ({ model: 'HGLRC Draco VRX', fpvos: true, firmware: fpvosVersion(info) }),
    identity: { matches: matchesFpvosDraco, normalMatches: (a, b) => matchesFpvosDraco(a) && matchesFpvosDraco(b) },
    image: { ...S.meta.image, detect: (b) => bundleForBoard(b, 1146241871), parse },
    notices: S.meta.notices,
  },
  transport: S.transport, stages: S.stages,
});
