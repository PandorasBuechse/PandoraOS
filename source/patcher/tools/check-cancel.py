#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""check-cancel.py   (needs playwright with Chromium)

What stands on a device's page (p1.js) after "Cancel", in every language and
every state a run can be in: no German word may be left. The sentences are put
together from parts, so a missing part shows only in the finished message.
Ends with 0 only without a German rest."""
import functools,http.server,os,re,sys,threading
from playwright.sync_api import sync_playwright
W=os.path.join(os.path.dirname(os.path.abspath(__file__)),'..','web')
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
src=open(W+'/p1.js').read()
made=re.search(r'const cancelled = \(\) => (Object\.assign\(new Error\(.*?\{ cancel: true \}\));',src,re.S)[1]
again=re.search(r"const AGAIN = ('[^'\n]*'|`[^`]*`);",src); ram=re.search(r'const RAM = (`[^`]*`|\'[^\'\n]*\');',src)
states='''()=>{const all=new Set();const AGAIN=%s,RAM=%s;
 for(const aio of[true,false])for(const switched of[true,false])for(const ram of[true,false])for(const runs of[true,false]){
  const D={aio},U={switched,ram,runs},m=(%s).message;all.add(m);if(ram&&RAM&&!m.includes(RAM))all.add(m+' '+RAM)}
 return[...all]}'''%(again[1] if again else "''",ram[1] if ram else "''",made)
NAMES={'PandoraOS','OpenIPC','BETAFPV','USB','Firmware','Patcher'}
s=http.server.ThreadingHTTPServer(('127.0.0.1',0),functools.partial(H,directory=W)); threading.Thread(target=s.serve_forever,daemon=True).start()
bad=0
with sync_playwright() as p:
    b=p.chromium.launch(channel='chromium'); g=b.new_page()
    g.route('**/blank.html',lambda r:r.fulfill(body='<!doctype html>',content_type='text/html'))
    for l in 'en','es','it','fr','zh','ja':
        g.goto(f'http://127.0.0.1:{s.server_port}/blank.html?lang={l}'); texts=g.evaluate(states)
        if len(texts)<3 or not any('OpenIPC' in t for t in texts): sys.exit('check-cancel: the messages were not found in p1.js')
        for t,o in zip(texts,g.evaluate("async l=>{const i=await import('./i18n.js');return l.map(x=>i.T(x))}",texts)):
            german={w for w in re.findall(r'[A-Za-zÄÖÜäöüß]{4,}',t)}-NAMES
            left=sorted(german&set(re.findall(r'[A-Za-zÄÖÜäöüß]{4,}',o)))
            if left: bad+=1; print(l,'German left:',left,'in',repr(o))
        print(l,len(texts),'messages')
    b.close()
print('problems:',bad); sys.exit(bad>0)
