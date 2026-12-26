from pathlib import Path
import json,re,yaml,csv
from urllib.parse import urlsplit
from collections import defaultdict
p=Path(__file__).resolve().parent.parent/'tmp'
def read(path): return (p/path).read_text()
def key(name): return re.sub(r'[^a-z0-9]','',re.sub(r'\.com$','',name.lower().strip()))
def host(url): return (urlsplit(url or '').hostname or '').removeprefix('www.')
bs=yaml.safe_load(read('../data/brokers.yaml'))['brokers']
names=defaultdict(list)
hosts=defaultdict(list)
for b in bs:
    names[key(b['name'])].append(b)
    if host(b.get('website')): hosts[host(b['website'])].append(b)
rows=[]
def add(src,name,website='',url='',status=''):
    h=host(website)
    matches=hosts.get(h) or names.get(key(name),[])
    method='hôte' if h in hosts else 'nom' if matches else 'aucun'
    ids=', '.join(b['id'] for b in matches)
    old=matches[0].get('opt_out_url','') if len(matches)==1 else ''
    flag='à comparer' if url and old and url.rstrip('/')!=old.rstrip('/') else ''
    rows.append([src,name,h,method,ids,old,url,flag,status])
for b in json.loads(read('optery/data/data-brokers.json')):
    add('Optery',b['title'],b['website'],b['opt_out_url'])
for b in json.loads(read('DataBrokerOptOut/brokers.json'))['brokers']:
    add('moderatedan',b['name'],'',b.get('optout_url'),b.get('method'))
for n,b in json.loads(read('auto-identity-remove/data/broker-health.json'))['results'].items():
    add('stephenlthorn',n,status=b['status'])
for line in read('remove-your-data/references/brokers.md').splitlines():
    if line.startswith('| '):
        n,u=map(str.strip,line.split('|')[1:3])
        if n not in ('Broker','---') and u.startswith('http'): add('k7cfo',n,'',u.split()[0])
section=read('big-ass-data-broker-opt-out-list/README.md').split('## People Search Sites\n')[1].split('\n## ')[0]
for n in re.findall('^### (.+)',section,re.M):
    add('yaelwrites',re.sub('^[^a-zA-Z0-9]+','',n))
with (p/'comparaison.csv').open('w',newline='',encoding='utf-8-sig') as f:
    w=csv.writer(f)
    w.writerow(['Source','Entrée','Hôte','Correspondance possible','ID Eraser','URL Eraser','URL source','Écart URL','Méthode ou état source'])
    for row in rows: w.writerow(["'"+x if x and x.startswith(('=','+','-','@')) else x for x in row])
for src in sorted(set(r[0] for r in rows)):
    group=[r for r in rows if r[0]==src]
    print(src,len(group),sum(bool(r[4]) for r in group),sum(bool(r[7]) for r in group))
