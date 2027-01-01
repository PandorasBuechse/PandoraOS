// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// A small QR code: version 3-L, byte mode, mask 0, up to 53 characters. qr(text) -> 29 x 29 of 0/1.
export const qr=s=>{const N=29,d=[...new TextEncoder().encode(s)];if(d.length>53)throw Error('zu lang');
 let b='0100'+d.length.toString(2).padStart(8,'0')+d.map(x=>x.toString(2).padStart(8,'0')).join('')+'0000';b=b.slice(0,440);while(b.length%8)b+='0';
 const w=b.match(/.{8}/g).map(x=>parseInt(x,2));for(let i=0;w.length<55;i++)w.push(i%2?17:236);
 const E=[],L=[];for(let i=0,x=1;i<255;i++){E[i]=x;L[x]=i;x<<=1;if(x>255)x^=285}const mul=(a,c)=>a&&c?E[(L[a]+L[c])%255]:0;
 let g=[1];for(let i=0;i<15;i++){const n=Array(g.length+1).fill(0);g.forEach((c,j)=>{n[j]^=c;n[j+1]^=mul(c,E[i])});g=n}
 const r=[...w,...Array(15).fill(0)];for(let i=0;i<55;i++){const f=r[i];g.forEach((c,j)=>r[i+j]^=mul(c,f))}
 const bits=[...w,...r.slice(55)].map(x=>x.toString(2).padStart(8,'0')).join('')+'0000000';
 const M=[...Array(N)].map(()=>Array(N).fill(-1)),set=(y,x,v)=>{if(y>=0&&x>=0&&y<N&&x<N)M[y][x]=v?1:0};
 for(const[y,x]of[[0,0],[0,22],[22,0]])for(let i=-1;i<8;i++)for(let j=-1;j<8;j++)set(y+i,x+j,i>=0&&i<7&&j>=0&&j<7&&(i%6==0||j%6==0||(i>1&&i<5&&j>1&&j<5)));
 for(let i=8;i<21;i++){set(6,i,i%2==0);set(i,6,i%2==0)}
 for(let i=-2;i<3;i++)for(let j=-2;j<3;j++)set(22+i,22+j,Math.max(Math.abs(i),Math.abs(j))!=1);
 const F='111011111000100',a=[[8,0],[8,1],[8,2],[8,3],[8,4],[8,5],[8,7],[8,8],[7,8],[5,8],[4,8],[3,8],[2,8],[1,8],[0,8]];
 for(let i=0;i<15;i++){set(...a[i],+F[i]);i<7?set(28-i,8,+F[i]):set(8,14+i,+F[i])}set(21,8,1);
 let k=0,up=1;for(let x=N-1;x>0;x-=2){if(x==6)x--;for(let i=0;i<N;i++){const y=up?N-1-i:i;for(const q of[x,x-1])if(M[y][q]<0)M[y][q]=+bits[k++]^((y+q)%2==0?1:0)}up^=1}return M};
