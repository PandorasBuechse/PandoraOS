// The line in the header on both of the phone's pages: leads to the switch far down.
export function toBeta() {
  const m = document.getElementById('more');
  const calm = matchMedia('(prefers-reduced-motion:reduce)').matches;
  document.getElementById('beta-neon').scrollIntoView({ block: 'center', behavior: calm ? 'auto' : 'smooth' });
  m.classList.remove('found'); void m.offsetWidth; m.classList.add('found');
}
