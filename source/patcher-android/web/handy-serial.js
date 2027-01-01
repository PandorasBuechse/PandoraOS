// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The phone's stand-in for the browser's Web Serial: Android's WebView has none. The app
// drives the USB port, the program behind the page hands the bytes over (/api/serial/,
// handy_usb.go). To the page it looks like navigator.serial, so everything that checks and
// flashes a unit is the same code as on the PC.
import { H } from './handy-lang.js';

const TOKEN = location.hash.slice(1);
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const lost = (m) => new DOMException(m || 'The device has been lost.', 'NetworkError');

async function call(what, { q = {}, body, signal } = {}) {
  const r = await fetch(`${what}?${new URLSearchParams(q)}`, { method: 'POST', headers: { 'X-Token': TOKEN }, body, signal });
  if (r.ok) return r;
  let msg = `${r.status}`;
  try { msg = (await r.json()).error ?? msg; } catch { /* not json */ }
  throw new Error(msg);
}
const serial = (what, o) => call(`/api/serial/${what}`, o);
const units = async () => (await (await serial('list')).json()) ?? [];

class Port extends EventTarget {
  #id; #info; #key = null; #abort = null; #ctl = null;
  readable = null; writable = null;
  constructor(u) { super(); this.#id = u.id; this.#info = { usbVendorId: u.vendor, usbProductId: u.product }; }
  get id() { return this.#id; }
  getInfo() { return { ...this.#info }; }

  async open({ baudRate } = {}) {
    if (this.#key) throw new DOMException('The port is already open.', 'InvalidStateError');
    let key, body;
    try {
      key = (await (await serial('open', { q: { id: this.#id, baud: baudRate } })).json()).key;
      this.#abort = new AbortController();
      body = (await serial('read', { q: { key }, signal: this.#abort.signal })).body.getReader();
    } catch (e) {
      if (key) serial('close', { q: { key } }).catch(() => {});
      throw lost(e.message);
    }
    this.#key = key;
    this.readable = new ReadableStream({
      start: (c) => { this.#ctl = c; },
      pull: async (c) => {
        let r = { done: true };
        try { r = await body.read(); } catch { /* gone */ }
        if (this.#key !== key) return;
        if (r.done) this.#gone(key); else c.enqueue(r.value);
      },
    }, { highWaterMark: 0 });
    this.writable = new WritableStream({
      write: async (chunk) => {
        if (this.#key !== key) throw lost();
        try { await serial('write', { q: { key }, body: new Blob([chunk]) }); } catch (e) {
          this.#gone(key);
          throw lost(e.message);
        }
      },
    });
  }

  // The unit left the USB port: as in the browser, reading fails and "disconnect" is said.
  #gone(key) {
    if (this.#key !== key) return;
    this.#key = null;
    this.readable = this.writable = null;
    try { this.#ctl.error(lost()); } catch { /* cancelled */ }
    serial('close', { q: { key } }).catch(() => {});
    const e = new Event('disconnect', { bubbles: true });
    Object.defineProperty(e, 'target', { value: this });
    host.dispatchEvent(e);
  }

  async close() {
    const key = this.#key;
    if (!key) throw new DOMException('The port is already closed.', 'InvalidStateError');
    this.#key = null;
    this.readable = this.writable = null;
    this.#abort.abort();
    await serial('close', { q: { key } }).catch(() => {});
  }
}

const ports = new Map();   // one object for each time a unit was plugged in
const known = new Set();   // the kinds the user has picked here: asked for again when they come back
const asked = new Set();
const kind = (u) => `${u.vendor}:${u.product}`;
const port = (u) => { if (!ports.has(u.id)) ports.set(u.id, new Port(u)); return ports.get(u.id); };
const fits = (u, filters) => u.port && (!filters?.length || filters.some((f) => f.usbVendorId === u.vendor && (f.usbProductId == null || f.usbProductId === u.product)));
async function allow(u) { asked.add(u.id); await serial('allow', { q: { id: u.id } }); }

const NAMES = { [0x1d76]: 'Ascent Lite+ / Lite / Nexus', [0x1d75]: 'Ascent VRX', [0x1d6b]: 'PandoraOS / fpvOS', [0x4152]: 'fpvOS', [0x0483]: 'Flight controller' };

const host = new class extends EventTarget {
  async getPorts() {
    const l = (await units().catch(() => [])).filter((u) => u.port);
    // a unit that restarts is a new one to Android, which asks the user again
    for (const u of l) if (!u.allowed && known.has(kind(u)) && !asked.has(u.id)) await allow(u).catch(() => {});
    return l.filter((u) => u.allowed).map(port);
  }

  // The list the browser would show, here as a part of the page.
  requestPort({ filters } = {}) {
    const d = document.createElement('dialog');
    d.className = 'pick';
    d.innerHTML = '<h3></h3><div class="units"></div><p class="sub"></p><div class="btns"><button class="btn ghost small"></button></div>';
    d.querySelector('h3').textContent = H('Gerät auswählen');
    d.querySelector('button').textContent = H('Abbrechen');
    const box = d.querySelector('.units'), note = d.querySelector('.sub');
    document.body.append(d);
    d.showModal();
    return new Promise((res, rej) => {
      let open = true, html = null, say = '';
      const end = (p) => {
        if (!open) return;
        open = false;
        d.close(); d.remove();
        if (p) res(p); else rej(new DOMException('No port selected by the user.', 'NotFoundError'));
      };
      d.querySelector('button').onclick = () => end();
      d.onclose = () => end();
      const take = async (u, b) => {
        b.disabled = true;
        say = u.allowed ? '' : H('Android fragt, ob die App das Gerät benutzen darf. Bitte erlauben.');
        note.textContent = say;
        try {
          if (!u.allowed) await allow(u);
          for (let i = 0; open; i++) {
            const now = (await units()).find((x) => x.id === u.id);
            if (!now) { say = ''; html = null; return; }
            if (now.allowed) { known.add(kind(now)); end(port(now)); return; }
            if (i > 40) { say = H('Android hat den Zugriff auf das Gerät nicht erlaubt.'); html = null; return; }
            await sleep(500);
          }
        } catch (e) { say = H(e.message); html = null; }
      };
      (async () => {
        while (open) {
          const all = await units().catch(() => null), l = all?.filter((u) => fits(u, filters)) ?? [];
          if (!open) return;
          const now = JSON.stringify([l, all?.length ?? -1, say]);
          if (now !== html) {
            html = now;
            box.textContent = '';
            for (const u of l) {
              const b = document.createElement('button');
              b.className = 'unitpick';
              b.append(Object.assign(document.createElement('b'), { textContent: u.name || NAMES[u.vendor] || 'USB' }), `${NAMES[u.vendor] ?? ''} · ${u.vendor.toString(16).padStart(4, '0')}:${u.product.toString(16).padStart(4, '0')}`);
              b.onclick = () => take(u, b);
              box.append(b);
            }
            note.textContent = say || (l.length ? H('Tippe auf das Gerät.')
              : all?.length ? H('Am USB steckt etwas, aber kein Gerät, das hier passt. Ganz starten lassen; kommt nichts, abziehen und wieder anstecken.')
                : H('Noch kein Gerät am USB. Mit einem USB-Datenkabel (bei Bedarf OTG-Adapter) anstecken und starten lassen.'));
          }
          await sleep(700);
        }
      })();
    });
  }
}();
Object.defineProperty(navigator, 'serial', { value: host, configurable: true });

window.HANDY = {
  // The last look before anything is sent: a phone that goes dark takes the unit along.
  async power() { try { await call('/api/battery'); } catch (e) { throw new Error(H(e.message)); } },
};

// While the page works on a unit the app stays awake and says so in its notification.
(async () => {
  let was = false, at = 0;
  for (;; await sleep(300)) {
    const on = !!window.patcherBusy?.();
    if (on === was && !(on && Date.now() - at > 5000)) continue;
    try { await serial('busy', { body: JSON.stringify({ on }) }); was = on; at = Date.now(); } catch { /* the next time */ }
  }
})();
