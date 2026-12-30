"""Build the NSGo retail data index from pinned public JSON. See docs/data.md."""
import concurrent.futures
import json
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
CACHE = ROOT / 'dist/qa/atlas'
REV = '4cfc47b33e72770c6888ed4f9ac15a97e8e0b695'
PROJECT = 'danielalanbates/wow-completionist-data'


def fetch(url, path):
    path.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(['curl', '-fsSL', '--max-time', '50', '--retry', '3', url, '-o', str(path)], check=True)


def download():
    tree = CACHE / 'tree.json'
    if not tree.exists() or json.loads(tree.read_text())['sha'] != REV:
        fetch(f'https://api.github.com/repos/{PROJECT}/git/trees/{REV}?recursive=1', tree)
    entries = json.loads(tree.read_text())['tree']

    def get(entry):
        rel = entry['path']
        path = CACHE / rel
        if not path.exists() or path.stat().st_size != entry['size']:
            fetch(f'https://raw.githubusercontent.com/{PROJECT}/{REV}/{rel}', path)
        if path.stat().st_size != entry['size']:
            raise ValueError(rel)
        return len(json.loads(path.read_text())['records'])

    with concurrent.futures.ThreadPoolExecutor(max_workers=5) as pool:
        for kind in ('quests','achievements'):
            files = [e for e in entries if e['path'].startswith(f'data/retail/{kind}/') and e['path'].endswith('.json')]
            print(kind, sum(pool.map(get, files)), flush=True)


def source(kind):
    for path in sorted((CACHE / 'data/retail' / kind).glob('*.json')):
        yield from json.loads(path.read_text())['records']


if __name__ == '__main__' and '--fetch' in sys.argv:
    download()


CREDIT = ('Data adapted by NSGo (selection, filtering, grouping, rounded map positions) '
          'from wow-completionist-data by Daniel Bates and contributors '
          'https://github.com/danielalanbates/wow-completionist-data/tree/' + REV +
          ' and Warcraft Wiki contributors https://warcraft.wiki.gg/ under CC BY-SA 4.0 '
          'https://creativecommons.org/licenses/by-sa/4.0/ . Includes Blizzard Entertainment client facts. '
          'Additional Midnight map positions checked against Method and Wowhead. See docs/data.md.')


def save(module, result):
    result['credit'] = CREDIT
    target = ROOT / 'addons' / ('NSGo'+module) / 'atlas.json'
    target.write_text(json.dumps(result, ensure_ascii=False, sort_keys=True, indent=1)+'\n')


def clean(value):
    return ' '.join((value or '').split()).replace('|','/').replace(';',',')


def coord(items):
    for item in items:
        if item.get('confidence') not in ('medium','high'):
            continue
        for pos in item.get('coords') or []:
            x, y = pos.get('x'), pos.get('y')
            if pos.get('map') and x and y and 0 < x < 100 and 0 < y < 100:
                return '%d,%.2f,%.2f' % (pos['map'], x, y)
    return ''


def quests():
    from collections import defaultdict
    result, zones, pages = {}, defaultdict(list), defaultdict(list)
    counts = [0]*4
    for q in source('quests'):
        key = q['id']
        start, end, goal = [coord(q[k]) for k in ('start','end','objectives')]
        if q['end_same_as_start'] and not end:
            end = start
        zone = q['zone_map'] or int((start or end or goal or '0').split(',')[0])
        zones[zone].append(str(key))
        req = ';'.join(','.join(str(x) for x in group) for group in q['prerequisites']['required'])
        links = ','.join(str(x) for x in q['next'])
        faction = {'Alliance':'A','Horde':'H'}.get(q['faction'],'')
        fields = [str(key),clean(q['name']),str(zone),faction,start,end,goal,req,links]
        pages[key//100].append('|'.join(fields))
        for i, value in enumerate([start,end,goal,req]):
            counts[i] += bool(value)
    for page, entries in pages.items():
        result['q'+str(page)] = '\n'+'\n'.join(entries)+'\n'
    for zone, ids in zones.items():
        result['m'+str(zone)] = ','.join(ids)
    result['zones'] = ','.join(map(str, sorted(zones)))
    result['pages'] = ','.join(map(str, sorted(pages)))
    result['count'] = str(sum(len(x) for x in pages.values()))
    print('quests',result['count'],'zones',len(zones),'positions and prerequisites',counts)
    save('Story', result)


def rares():
    from collections import defaultdict
    more = json.loads((ROOT/'tools/midnight.json').read_text())
    groups = defaultdict(list)
    seen = set()
    for a in source('achievements'):
        key = str(a['id'])
        if a['statistic'] or not a['category'] or 'Exploration' not in a['category']['path']:
            continue
        if key not in more and not a['name'].startswith(('Adventurer of ', 'Treasures of ')) and a['id'] not in (8714,10070,12078,15392,16496,41046,42761):
            continue
        if 'hidden copy' in a['name']:
            continue
        if key in more:
            assert len(a['criteria']) == len(more[key])
        for i, r in enumerate(a['criteria']):
            p = r['location']
            if key in more:
                zone,x,y = more[key][i]
            elif p and p.get('map') and p.get('x') and p.get('y'):
                zone,x,y = p['map'],p['x'],p['y']
            else:
                continue
            title = clean(r.get('text') or (p or {}).get('page'))
            if not title or (zone,title) in seen or not (0<x<100 and 0<y<100):
                continue
            seen.add((zone,title))
            kind = 'T' if a['name'].startswith('Treasures of ') else 'R'
            groups[zone].append('|'.join([key,str(i+1),title,str(x),str(y),kind,str(r['criteria'] or 0)]))
    result = {'m'+str(zone):'\n'.join(items)+'\n' for zone,items in groups.items()}
    result['zones'] = ','.join(map(str, sorted(groups,reverse=True)))
    result['count'] = str(len(seen))
    print('rare and treasure positions',len(seen),'maps',len(groups))
    save('Rare',result)


if __name__ == '__main__':
    quests()
    rares()
