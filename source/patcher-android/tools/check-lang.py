#!/usr/bin/env python3
# Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
# GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
"""check-lang.py [--source OUT.json]   (needs playwright with Chromium)

The page's texts in its seven languages. Loads web/ in Chromium and reports
  - German texts of the page or the program that English does not know,
  - texts missing in lang/<xx>.js, texts there that nothing uses any more,
  - other placeholders, numbers or tags than the German text has,
  - texts that change when translated twice.
Ends with 0 only without a gap. --source writes the list for the translators."""
import collections,functools,glob,http.server,json,os,re,sys,threading
from playwright.sync_api import sync_playwright
W=os.path.join(os.path.dirname(os.path.abspath(__file__)),'..'); OTHER=['es','it','fr','zh','ja']
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(*a): pass
s=http.server.ThreadingHTTPServer(('127.0.0.1',0),functools.partial(H,directory=W+'/web')); threading.Thread(target=s.serve_forever,daemon=True).start()
open_page='''async()=>{const i=await import('./i18n.js'),c=await import('./catalog_en.js'),f=await import('./fpvos_de.js');window.i=i;window.h=await import('./handy-lang.js');
 return{strings:i.SOURCE.P,exact:i.SOURCE.EXACT,groups:c.GROUPS_EN,items:c.ITEMS_EN,flasher:f.FLASHER_SOURCE.EXACT,patterns:f.FLASHER_SOURCE.PATTERNS.map(([r,d])=>[String(r),d]),
 L:{STRINGS:i.L.STRINGS??{},GROUPS:i.L.GROUPS??{},ITEMS:i.L.ITEMS??{},FLASHER:i.L.FLASHER??{}}}}'''
def flat(items): # setting.label, setting.description, setting.options.value.label/.note
    o={}
    for k,v in items.items():
        for f in 'label','description':
            if f in v: o[f'{k}.{f}']=v[f]
        for n,x in v.get('options',{}).items():
            for f in 'label','note':
                if f in x: o[f'{k}.options.{n}.{f}']=x[f]
    return o
marks=lambda t:collections.Counter(re.findall(r'</?[a-z]+[^>]*>|\$\{[^}]*\}|\$\d|%[sd]|https?://[^\s"<]*[\w/]|Ascent_[\w]+\.img|\.(?:pandora(?:-p1)?|img(?:\.xz)?|fwu|zip|exe)(?![A-Za-z0-9_])',t))
numbers=lambda t:collections.Counter(re.findall(r'\d+(?:\.\d+)*',re.sub(r'(?<=\d),(?=\d)','.',re.sub(r'(?<=\d)[ ,.](?=\d{3}\b)','',t)))) # 5,8 and 5.8 are the same
bad=0
def say(*a):
    global bad; bad+=1; print(*a)
with sync_playwright() as p:
    b=p.chromium.launch(channel='chromium'); g=b.new_page(); url=f'http://127.0.0.1:{s.server_port}/'
    g.route('**/blank.html',lambda r:r.fulfill(body='<!doctype html>',content_type='text/html'))
    g.goto(url+'blank.html?lang=en'); E=g.evaluate(open_page)
    # the German catalogue: its texts by the same names
    cat=json.load(open(W+'/tools/settings-catalog.json')); ger={}
    for x in cat['groups']:
        for it in x['items']:
            ger[it['key']+'.label']=it.get('label'); ger[it['key']+'.description']=it.get('description')
            for o in it.get('options') or []: ger[f"{it['key']}.options.{o['value']}.label"]=o.get('label'); ger[f"{it['key']}.options.{o['value']}.note"]=o.get('note')
    items=flat(E['items'])
    for k in ('link_preset.options.%d.note'%i for i in range(4)):  # texts by their German words: older images have others under the same key
        if ger[k] not in E['exact']: say('EN  catalogue text not by its German words',k)
    for r in g.evaluate('h.ROWS'): # the phone's texts: all seven languages in a row
        if len(r)!=7 or not all(x.strip() for x in r): say('HANDY missing',repr(r[0][:90]))
        elif any(marks(x)!=marks(r[1]) for x in r[2:]): say('HANDY placeholders or tags',repr(r[0][:90]))
    for r in g.evaluate('h.PHONE'): # the PC's German, then the phone's in seven languages
        if len(r)!=8 or not all(x.strip() for x in r): say('PHONE missing',repr(r[0][:90]))
        elif any(marks(x)!=marks(r[1]) for x in r[2:]): say('PHONE placeholders or tags',repr(r[0][:90]))
    src=[dict(art='STRINGS',key=d,de=d,en=e) for d,e in E['strings']]+[dict(art='STRINGS',key=d,de=d,en=e,exact=True) for d,e in E['exact'].items()]
    src+=[dict(art='GROUPS',key=d,de=d,en=e) for d,e in E['groups'].items()]+[dict(art='ITEMS',key=k,de=ger.get(k) or '',en=e) for k,e in items.items()]
    src+=[dict(art='FLASHER',key=e,de=d,en=e) for e,d in E['flasher'].items()]+[dict(art='FLASHER',key=r,de=d,en=r) for r,d in E['patterns']]
    if '--source' in sys.argv: json.dump(src,open(sys.argv[sys.argv.index('--source')+1],'w'),ensure_ascii=False,indent=1)
    for k,v in ger.items(): # options without an English text keep the catalogue's: only for names
        if v and k not in items and not k.startswith('volt_mode.') and re.search(r'[äöüß]|\b(?:AUS|EIN|JA|NEIN|OHNE|IMMER|Aus|Nur|Kein|Ohne|Zelle|Gesamt)\b',v): say('EN  catalogue text stays German',k,repr(v[:90]))
    # German in English: every literal of the program and the page goes through T()
    lits=set()
    for f in glob.glob(W+'/*.go'):
        if f.endswith('_test.go'): continue
        t=re.sub(r'(?m)^\s*//.*$|\s// .*$','',open(f).read())
        for l in t.split('\n'):
            if re.search(r'log\.|fmt\.Print|flag\.|"en": "',l): continue # the notification's texts carry their languages with them
            lits|={('go',json.loads(m)) for m in re.findall(r'"(?:[^"\\\n]|\\["\\nt])*"',l)}
    html=re.sub(r'(?s)<!--.*?-->|<style.*?</style>|<script.*?</script>','',open(W+'/web/index.html').read())
    lits|={('html',x) for x in re.split(r'<[^>]*>',html)}|{('html',x) for x in re.findall(r'(?:title|placeholder)="([^"]*)"',html)}
    for f in 'app.js','p1.js','nexus.js','fcread.js','geraete.js','handy-serial.js','highscore.js':
        t=re.sub(r'(?m)^\s*//.*$|\s// .*$','',open(W+'/web/'+f).read()); t='\n'.join(l for l in t.split('\n') if not re.search(r'\blog\(|md5',l))
        for k,v in {'${D.name}':'BETAFPV P1 HD VRX','${U.profile.meta.name}':'BETAFPV P1 Air','${D.ran}':re.search(r"ran: '([^']*)'",t)[1] if 'ran:' in t else '','${BETA_HINT}':(re.search(r"BETA_HINT = '([^']*)'",t) or ['',''])[1]}.items(): t=t.replace(k,v)
        for m in re.findall(r"'((?:[^'\\\n]|\\.)*)'",t): lits.add((f,m))
        for m in re.findall(r'`((?:[^`\\]|\\.)*)`',t): lits.add((f,re.sub(r'\$\{(?:[^{}]|\{[^{}]*\})*\}','\x01',m)))
    german=re.compile(r'[äöüßÄÖÜ„]|\b(?:und|nicht|der|die|das|den|dem|ein|eine|einen|für|mit|auf|Gerät|wählen|oder|ist|sind|von|zu|bei|keine?|Karte|Datei|neu|wird|wurde|Einstellung|laden|Lade|suchen|klicken|per|Neu|Prüfe|bitte|aus dem)\b')
    lits=[(w,re.sub(r'%[-.\d]*[a-zA-Z]','\x01',x).replace('%%','%') if w=='go' else x) for w,x in sorted(lits) if german.search(x) and len(x)>2 and x not in('.neu','laden','mit ',' klicken!') and not x.startswith('PandoraOS lief ') and not(w=='app.js' and x.strip('\x01')=='mit ')]
    for (w,x),y in zip(lits,g.evaluate("l=>l.map(x=>i.TX(x))",[x for _,x in lits])):
        for u,v in [(x,y)] if '\x01' not in y and '<' not in y else [('',v) for v in re.split(r'<[^>]*>|\x01|\n',y)]:
            if german.search(re.sub(r'<[^>]*>','',v)): say('EN  unknown German text',f'({w})',repr(v))
    for l in OTHER:
        g.goto(url+f'blank.html?lang={l}'); L=g.evaluate(open_page)['L']; L['ITEMS']=flat(L['ITEMS']); used=collections.defaultdict(set); gap=0
        for x in src:
            k=x['key']; k2=re.sub(r'^/|/\w*$','',k) if x['art']=='FLASHER' and k.startswith('/^') else k; used[x['art']]|={k,k2}
            t=L[x['art']].get(k,L[x['art']].get(k2))
            if not t or not t.strip(): gap+=1; say(l,'missing',x['art'],repr(k[:110])); continue
            a=x['de'] if x['art']!='ITEMS' else x['en']
            if re.search(r'[\x00-\x08\x0b-\x1f\ufffd]',t): say(l,'control character',x['art'],repr(k[:90]))
            if marks(a)!=marks(t): say(l,'placeholders or tags',x['art'],repr(k[:90]),dict(marks(a)-marks(t)),dict(marks(t)-marks(a)))
            if x['art'] in('STRINGS','FLASHER') and numbers(re.sub(r'\$\d','',a))-numbers(re.sub(r'\$\d','',t)): say(l,'numbers',repr(k[:90]),dict(numbers(a)-numbers(t)))
            if x['art']=='STRINGS' and a[:1]!='-' and not x.get('exact') and (len(a)-len(a.lstrip()),len(a)-len(a.rstrip()))!=(len(t)-len(t.lstrip()),len(t)-len(t.rstrip())) and l not in('zh','ja'): say(l,'spaces at the ends',repr(a[:90]),repr(t[:90])) # „fpvOS-Paket“: der Bindestrich wird anderswo ein Leerzeichen
        for a in L:
            for k in set(L[a])-used[a]-(set(ger) if a=='ITEMS' else set()): print(l,'note: nothing uses',a,repr(k[:110]))
        for x,y,z in g.evaluate("()=>i.SOURCE.P.map(([d])=>[d,i.T(d),i.T(i.T(d))])"):
            if y!=z: say(l,'changes when translated twice',repr(y[:100]),'->',repr(z[:100]))
        print(l,'gaps:',gap,'of',len(src))
    b.close()
print('problems:',bad); sys.exit(bad>0)
