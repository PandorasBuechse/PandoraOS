// "Check only" for the Ascent Goggles: starts a small program from RAM the way
// an installation does, asks it for its report and goes back to Caddx. The
// program holds no installer and gets read-only NAND nodes; this file sends no
// firmware and knows no command that would install one.
import { CHECK_BOOTSTRAP, startFromRam, supportsAr9311Bootstrap } from './ar9311-bootstrap.js';
import { ASCENT_GOGGLES, isStockGoggles } from '../devices/ascent-goggles.js';
import { GOGGLES_SYSTEM } from '../devices/goggles-system.js';
import { sameFactoryIdentity } from '../devices/common.js';
import { CMD, rebootPayload, withTimeout, LinkLostError, TimeoutError } from '../transports/ascent.js';

const CHECK_REPORT = 203;
export const isCheckProgram = (info) => info?.name === 'PandoraOS check' && info.serial === 'pandoraos-check-f401' && info.hardware === 'Gnd401';
export const canCheckGoggles = (info) => isStockGoggles(info) && supportsAr9311Bootstrap(info);
const eligible = (info) => (canCheckGoggles(info) ? CHECK_BOOTSTRAP : null);

// The report's lines [{name, ok, text}] and its verdict; throws if one is missing.
export function parseCheckReport(text) {
  const lines = text.split('\n').filter(Boolean).map((l) => /^(\S+) (ok|bad)(?: (.*))?$/.exec(l));
  if (!lines.length || lines.some((l) => !l) || lines.at(-1)[1] !== 'result') throw new Error('The check report is damaged.');
  const rows = lines.slice(0, -1).map(([, name, r, t = '']) => ({ name, ok: r === 'ok', text: t }));
  const ok = lines.at(-1)[2] === 'ok';
  if (ok !== rows.every((r) => r.ok)) throw new Error('The check report is damaged.');
  return { ok, rows };
}

// The way back to Caddx writes only a kernel and a device tree; they must belong to the system the goggles keep. The
// program says which one that is, and here it is compared as the way back does later. Another one: not passed.
export function checkWayBack(report) {
  const row = report.rows.find((r) => r.name === 'caddx-system');
  if (!row) {
    if (report.ok) throw new Error('The check report is damaged.'); // passed without having looked
    return report;                                                  // something else is in the way already
  }
  if (!row.ok || row.text === GOGGLES_SYSTEM) return report;
  return { ok: false, rows: report.rows.map((r) => (r === row ? { ...r, ok: false, text: `${r.text}, not the system of 18.21.10 the way back needs` } : r)) };
}

// Back at Caddx: {info} of the unit, or null if it was not seen again.
async function backToCaddx(ctx) {
  const { session, originalDevice: before } = ctx;
  await withTimeout(session.link.closed, ctx.profile.transport.timeouts.reboot, 'The check program did not restart the goggles.');
  session.reset();
  let seen = null;
  const usb = ASCENT_GOGGLES.meta.usb;
  await session.link.reopen({ timeoutMs: ctx.profile.transport.timeouts.normalBoot, filters: usb,
    acceptPort: (i) => usb.some((u) => u.usbVendorId === i.usbVendorId && u.usbProductId === i.usbProductId),
    acceptDevice: async () => {
      session.reset();
      session.attach(session.link);
      seen = await session.deviceInfo({ timeoutMs: 3000 });
      return isStockGoggles(seen);
    } });
  session.attach(session.link);
  seen ??= await session.deviceInfo({ timeoutMs: 15000 });
  if (!isStockGoggles(seen) || !sameFactoryIdentity(seen, before) || seen.firmware !== before.firmware) throw new Error('Something else answered after the check.');
  return seen;
}

// -> {report, back, error}: report null: the program did not get that far;
// back: what the goggles answer on Caddx's firmware afterwards, or null.
// started false: nothing was restarted.
export async function checkGoggles(session, info, { profile = ASCENT_GOGGLES, progress = () => {}, log = () => {}, bootstrapFetch } = {}) {
  if (!canCheckGoggles(info)) throw new Error('Stock firmware/identity is not eligible for the bundled AR9311 bootstrap.');
  const ctx = { session, profile, originalDevice: Object.freeze({ ...info }), options: { bootstrapFetch }, signal: undefined,
    runtime: { critical: false }, report: { log }, step: (stage, frac, text) => progress({ stage, frac, text }), checkCancelled() {} };
  const out = { started: false, report: null, back: null, error: null };
  try {
    await startFromRam(ctx, CHECK_BOOTSTRAP, eligible, isCheckProgram);
    ctx.step('check', 0.6, 'Reading the check report');
    const f = await session.request(CHECK_REPORT, undefined, { timeoutMs: 30000, retryMs: 5000 });
    if (!f.crcOk || f.payload.length < 5) throw new Error('The check report is damaged.');
    out.report = checkWayBack(parseCheckReport(new TextDecoder().decode(f.payload.subarray(4))));
    ctx.step('restart', 0.7, 'Restarting into the Caddx firmware');
    try { await session.request(CMD.REBOOT, rebootPayload('reboot'), { retryMs: 0, timeoutMs: 10000 }); } catch (e) {
      if (!(e instanceof LinkLostError || e instanceof TimeoutError)) throw e; // gone before its reply
    }
    out.back = await backToCaddx(ctx);
  } catch (e) { out.error = e; }
  out.started = ctx.runtime.critical || !!ctx.runtime.bootstrapVerified; // the flag may be there from "critical" on
  if (out.error) await session.link.close().catch(() => {});
  return out;
}
