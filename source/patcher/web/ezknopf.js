// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.13: the button of the event centre: the box sends, a drone swings on each arc of its WiFi sign.
// Off: dark, the box closed, drawn once. On: about 30 pictures a second, and only while somebody can
// see it; with "reduce motion" a still picture. Drone and box as on the web page (docs/drone.js).
import { TX } from './i18n.js';

export const CY='25,245,211',PK='255,43,214',U=17;
export const drohne=(c,X,Y,s,{roll=0,pitch=0,yaw=0,t=0,tint=0}={})=>{
  const q0=pitch+.52,cr=Math.cos(roll),sr=Math.sin(roll),cp=Math.cos(q0),sp=Math.sin(q0),cy=Math.cos(yaw),sy=Math.sin(yaw);
  const at=(x,y,z)=>{const a=x*cy-z*sy,b=x*sy+z*cy,y2=y*cp-b*sp,z2=y*sp+b*cp,x3=a*cr+y2*sr,y3=-a*sr+y2*cr,k=U*s*(1+z2*.07);return[X+x3*k,Y-y3*k,z2]};
  const path=(p,zu)=>{c.beginPath();p.forEach((v,i)=>i?c.lineTo(v[0],v[1]):c.moveTo(v[0],v[1]));zu&&c.closePath()};
  c.save();c.lineCap=c.lineJoin='round';const m1=CY.split(',').map(Number),m2=PK.split(',').map(Number),lit=m1.map((v,i)=>Math.round(v+(m2[i]-v)*tint)).join(',');
  const g=c.createRadialGradient(X,Y,0,X,Y,46*s);g.addColorStop(0,`rgba(${lit},.20)`);g.addColorStop(1,`rgba(${lit},0)`);c.fillStyle=g;c.fillRect(X-46*s,Y-46*s,92*s,92*s);
  const mot=[[-1.02,-.82,PK,1],[1.02,-.82,PK,-1],[-1.02,.82,CY,-1],[1.02,.82,CY,1]].sort((a,b)=>at(a[0],0,a[1])[2]-at(b[0],0,b[1])[2]);
  const props=()=>mot.forEach(([mx,mz,col,dir])=>{const p=[];for(let i=0;i<26;i++){const a=i/26*6.28319;p.push(at(mx+Math.cos(a)*.68,.2,mz+Math.sin(a)*.68))}path(p,1);c.fillStyle=`rgba(${col},.13)`;c.fill();c.strokeStyle=`rgba(${col},.24)`;c.lineWidth=3.4*s;c.stroke();c.strokeStyle=`rgba(${col},.95)`;c.lineWidth=1.2*s;c.stroke();
    c.strokeStyle='rgba(238,247,255,.32)';c.lineWidth=1.5*s;for(let i=0;i<3;i++){const a=dir*t*31+i*2.0944;path([at(mx,.2,mz),at(mx+Math.cos(a)*.64,.2,mz+Math.sin(a)*.64)]);c.stroke()}});
  const box=(x0,x1,y0,y1,z0,z1,top,front,side,edge)=>{const v=[at(x0,y0,z0),at(x1,y0,z0),at(x1,y1,z0),at(x0,y1,z0),at(x0,y0,z1),at(x1,y0,z1),at(x1,y1,z1),at(x0,y1,z1)];
    [[[7,6,2,3],top],[[4,5,6,7],front],[[1,0,3,2],front],[[5,1,2,6],side],[[0,4,7,3],side],[[0,1,5,4],side]].forEach(f=>{const q=f[0].map(i=>v[i]);let a=0;for(let i=0;i<4;i++){const n=q[(i+1)%4];a+=q[i][0]*n[1]-n[0]*q[i][1]}if(a>0)return;path(q,1);c.fillStyle=f[1];c.fill();c.strokeStyle=edge;c.lineWidth=.8*s;c.stroke()})};
  const unter=at(0,1,0)[2]<0;if(unter)props();
  mot.forEach(m=>{const q=[at(m[0]*.16,0,m[1]*.3),at(m[0],0,m[1])];path(q);c.strokeStyle='#05040a';c.lineWidth=5*s;c.stroke();path(q);c.strokeStyle='#4a4170';c.lineWidth=3*s;c.stroke();path([at(m[0],0,m[1]),at(m[0],.18,m[1])]);c.strokeStyle='#b9b2e0';c.lineWidth=3.6*s;c.stroke()});
  [[-.12,-.42],[.12,.42]].forEach(o=>{path([at(o[0],.2,-.55),at(o[1],.86,-.95)]);c.strokeStyle='#a99fd0';c.lineWidth=1.2*s;c.stroke();const e=at(o[1],.86,-.95);c.fillStyle=`rgb(${PK})`;c.beginPath();c.arc(e[0],e[1],1.7*s,0,6.3);c.fill()});
  box(-.27,.27,-.12,.2,-.62,.6,'#2a1d4a','#150c28','#0d0718',`rgba(${lit},.75)`);box(-.17,.17,.2,.42,-.5,.3,'#3a2a63','#22153f','#170e2c','rgba(255,43,214,.55)');
  const L=at(0,.06,.66);if(L[2]>-.2){c.fillStyle='#05040a';c.beginPath();c.arc(L[0],L[1],3.7*s,0,6.3);c.fill();c.strokeStyle=`rgb(${lit})`;c.lineWidth=1.3*s;c.stroke();c.fillStyle=`rgb(${lit})`;c.beginPath();c.arc(L[0],L[1],1.6*s,0,6.3);c.fill()}
  if(!unter)props();c.restore()};
export const glow=(c,p,col,w,a=1)=>{c.strokeStyle=`rgb(${col})`;for(const[g,l]of[[.10,8],[.22,4],[1,1]]){c.globalAlpha=g*a;c.lineWidth=l*w;c.beginPath();p.forEach((v,i)=>i?c.lineTo(v[0],v[1]):c.moveTo(v[0],v[1]));c.stroke()}c.globalAlpha=1};
const kiste=(c,X,Y,s,auf,t=0)=>{const w=150*s,h=120*s,k=42*s,dy=30*s; // Vorderseite w x h, Tiefe k/dy
  const P=(x,y)=>[X+x,Y+y],v=[P(-w/2-k/2,dy/2),P(w/2-k/2,dy/2),P(w/2-k/2,dy/2+h),P(-w/2-k/2,dy/2+h)],r=[P(w/2-k/2,dy/2),P(w/2+k/2,-dy/2),P(w/2+k/2,-dy/2+h),P(w/2-k/2,dy/2+h)],ob=[v[0],v[1],r[1],P(-w/2+k/2,-dy/2)];
  const fl=(q,f)=>{c.fillStyle=f;c.beginPath();q.forEach((p,i)=>i?c.lineTo(p[0],p[1]):c.moveTo(p[0],p[1]));c.closePath();c.fill()};
  c.save();c.lineJoin='round';const a=auf*1.9,hx=Math.cos(a),hy=Math.sin(a),dl=Math.hypot(k,dy),D0=ob[3],D1=ob[2],D2=[D1[0]-k*hx,D1[1]+dy*hx-dl*2.1*hy],D3=[D0[0]-k*hx,D0[1]+dy*hx-dl*2.1*hy];
  fl(ob,`rgba(25,245,211,${.12+.6*auf})`);if(auf>.5){fl([D0,D1,D2,D3],'#160a28ee');glow(c,[D0,D1,D2,D3,D0],PK,2.4*s)}
  if(auf>0){const g=c.createLinearGradient(0,Y,0,Y-260*s);g.addColorStop(0,`rgba(190,255,244,${.42*auf})`);g.addColorStop(1,'rgba(25,245,211,0)');fl([ob[3],ob[2],P(w*.8,-260*s),P(-w*.8,-260*s)],g)}
  fl(v,'#091420');fl(r,'#0b1a26');glow(c,[...v,v[0]],CY,2.6*s);glow(c,[r[0],r[1],r[2],r[3]],CY,2.6*s);if(auf<=.5){fl([D0,D1,D2,D3],'#160a28ee');glow(c,[D0,D1,D2,D3,D0],PK,2.4*s)}
  const m=P(-k/2,dy/2+h/2);for(const[z,f]of[[24,0],[11,1]]){const q=[[m[0],m[1]-z*s],[m[0]+z*s,m[1]],[m[0],m[1]+z*s],[m[0]-z*s,m[1]]];f?fl(q,`rgb(${PK})`):glow(c,[...q,q[0]],PK,2*s)}
  c.restore()};

const TAU = Math.PI * 2, UP = -Math.PI / 2, HALF = Math.PI * 0.26, W = 210, H = 150;
function arc(c, r, col, a) {
  c.strokeStyle = `rgb(${col})`;
  for (const [g, l] of [[0.10, 9], [0.24, 4.5], [1, 1]]) { c.globalAlpha = a * g; c.lineWidth = 2.4 * l; c.beginPath(); c.arc(105, 104, r, UP - HALF, UP + HALF); c.stroke(); }
  c.globalAlpha = 1;
}
function draw(c, on, t) {
  const g = c.createRadialGradient(105, 104, 0, 105, 104, 100);
  g.addColorStop(0, `rgba(${PK},${0.3 * on})`); g.addColorStop(1, `rgba(${PK},0)`);
  c.fillStyle = g; c.fillRect(0, 0, W, H);
  const R = [38, 62, 86];
  R.forEach((r, i) => arc(c, r, i % 2 ? PK : CY, 0.22 + on * (0.4 + 0.38 * (0.5 + 0.5 * Math.sin(t * 3.4 - i * 1.1)))));
  kiste(c, 108, 108, 0.27, on ? 1 : 0, t);
  R.forEach((r, i) => {
    const w = (t * (1.25 - 0.2 * i) + i * 2.1) % TAU, a = UP + (on ? Math.sin(w) * HALF * 0.96 : (i - 1) * HALF * 0.8), v = on * Math.cos(w);
    c.save(); if (!on) c.filter = 'saturate(.25) brightness(.5)';
    drohne(c, 105 + Math.cos(a) * r, 104 + Math.sin(a) * r, 0.4 + 0.05 * i, { roll: v * 0.55, yaw: v * 0.7, pitch: 0.1, t: t * on, tint: i % 2 });
    c.restore();
  });
}

// The picture alone, for the button and for the centre's own side bar: set(on).
export function sign(cv) {
  const D = 2, c = cv.getContext('2d'), calm = matchMedia('(prefers-reduced-motion: reduce)');
  let on = false, seen = true, raf = 0, last = -1e9;
  cv.width = W * D; cv.height = H * D;
  const paint = (t) => { c.setTransform(D, 0, 0, D, 0, 0); c.clearRect(0, 0, W, H); draw(c, on ? 1 : 0, t); cv.dataset.n = +(cv.dataset.n ?? 0) + 1; };
  const step = (ms) => {
    raf = 0;
    if (!on || !seen || document.hidden || calm.matches || !cv.isConnected) return;
    if (ms - last > 30) { last = ms; paint(ms / 1000); }
    raf = requestAnimationFrame(step);
  };
  const go = () => { if (on && seen && !calm.matches) raf ||= requestAnimationFrame(step); else paint(0.6); };
  new IntersectionObserver((e) => { const s = e.at(-1).isIntersecting; if (s !== seen) { seen = s; if (s) go(); } }).observe(cv);
  calm.addEventListener('change', go);
  document.addEventListener('visibilitychange', () => { if (on && !document.hidden) go(); });
  go();
  return (v) => { if (v !== on) { on = v; go(); } };
}

// "Zuschauer" beside a number.
export const viewers = (n) => (n === 1 ? TX('1 Zuschauer').replace(/^1\s*/, '') : TX('Zuschauer'));

// The wide button on the patcher's page. It asks the program every 3 s, and only in a visible window.
export function band(el, { api, open }) {
  el.classList.add('ezk', 'breit');
  el.innerHTML = '<canvas></canvas><span class="ezk-t"><b><span></span><em>BETA</em></b><i></i></span><span class="ezk-n"><span></span><small></small></span>';
  const q = (s) => el.querySelector(s), set = sign(q('canvas'));
  q('b span').textContent = TX('EVENT-ZENTRALE');
  const show = (z) => {
    set(z.an); el.classList.toggle('an', z.an);
    q('i').textContent = !z.an ? TX('Livebild für alle im WLAN') : z.quelle === 'live' ? TX('Livebild läuft') : TX('Läuft, wartet auf den VRX');
    q('.ezk-n span').textContent = z.an ? z.zahl : ''; q('small').textContent = z.an ? viewers(z.zahl) : '';
  };
  let timer = 0;
  const ask = async () => {
    clearTimeout(timer);
    if (document.hidden) return;
    try { show(await api('/api/zuschauer')); } catch { show({ an: false }); }
    clearTimeout(timer); timer = setTimeout(ask, 3000);
  };
  document.addEventListener('visibilitychange', ask);
  new BroadcastChannel('pandora-zentrale').onmessage = ask; // started or stopped over there
  show({ an: false }); ask();
  el.onclick = open;
}
