// PandoraOS: the video part of the Caddx Nexus X5 / X5S. An Ascent Lite+ by its
// updater and image layout, with a name, a radio calibration and an image of its
// own. Its image looks like the Lite+'s to detect(): the page's backend tells them
// apart (nexus.go) and web/nexus.js gives the image this profile.
import { ASCENT_AIR, parseAirImage } from './ascent-air.js';
import { defineDevice, sameFactoryIdentity, stockFirmware } from './common.js';

const matches = (info) => info.name === 'Ascent_Nexus_X5' && /^FPV-Ascent-Sky-X5A-V\d+\.\d+-\d+\.\d+$/.test(info.hardware ?? '')
  && /^Ascent_H_Sky_\d+_\d+_\d+$/.test(info.firmware ?? '');
// The serial number is "<chip>_<sn>". Caddx's 18.21.17 and our updater number the chip
// differently on some units (seen in the model), so only the part after it counts.
const unitSn = (info) => ({ ...info, serial: (info.serial ?? '').replace(/^-?\d+_/, '') });
const normalMatches = (current, before) => matches(current) && matches(before) && sameFactoryIdentity(unitSn(current), unitSn(before));
// In update mode it shows the same placeholders as a Lite+ (seen with Caddx's own
// updater in the model), so only right after the unit itself was identified.
const updateMatches = (current, before, phase) => matches(before) && (normalMatches(current, before)
  || phase === 'clean' && current.name === 'Ascent' && current.hardware === 'FPV-Edu-Sky-V0.0-0.0'
    && (current.serial === '' || current.serial === before.serial) && current.firmware === before.firmware
    && current.status === 0 && (current.detail === 'OK' || current.detail === ''));
const own = (info) => /^(normal|bridge|clean RAM) mode$/.test(info.detail ?? '');

export const ASCENT_NEXUS = defineDevice({
  meta: {
    id: 'ascent-nexus', name: 'Caddx Nexus X5 / X5S', models: ['Caddx Nexus X5', 'Caddx Nexus X5S'],
    usb: ASCENT_AIR.meta.usb,
    describe: (info) => ({ model: 'Caddx Nexus X5 / X5S', fpvos: own(info), firmware: own(info) ? (info.sdk ?? '').trim() : stockFirmware(info) }),
    identity: { matches, normalMatches, updateMatches },
    image: Object.freeze({ ...ASCENT_AIR.meta.image, prefix: 'Nexus_Ascent_H_Sky', pattern: /^Nexus_Ascent_H_Sky_\d+_\d+_\d+\.img$/i,
      detect: () => false, parse: parseAirImage }),
    notices: ASCENT_AIR.meta.notices,
  },
  transport: ASCENT_AIR.transport,
  stages: ASCENT_AIR.stages,
});
