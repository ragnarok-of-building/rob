"""Fetch bROWiki's "Bônus Aleatórios" page (https://browiki.org), once and
cached, and extract its combiner tables: the items each combiner works on
and, per position, the random options it rolls with their value ranges.

    python -I tools/browiki/randomopts.py        # fetch if missing, parse
    python -I tools/browiki/randomopts.py -f     # fetch again

Output: data/browiki/bonus_aleatorios.json (raw wikitext cache) and
        data/browiki/randomopts.json (parsed), both gitignored. The import
        (clientimport.WikiItemOpts) maps the option texts to the client's
        random options.
"""
import json, os, re, sys, urllib.parse, urllib.request

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
OUT = os.path.join(ROOT, 'data', 'browiki')
API = 'https://browiki.org/api.php'
UA = 'ragnarok-of-building/0.1 (simulador de builds)'
PAGE = 'Bônus Aleatórios'


def fetch(force=False):
    path = os.path.join(OUT, 'bonus_aleatorios.json')
    if os.path.exists(path) and not force:
        return json.load(open(path, encoding='utf-8'))['wikitext']
    url = API + '?' + urllib.parse.urlencode({'action': 'parse', 'page': PAGE, 'prop': 'wikitext', 'redirects': 1, 'format': 'json'})
    req = urllib.request.Request(url, headers={'User-Agent': UA})
    with urllib.request.urlopen(req, timeout=30) as r:
        d = json.load(r)
    wt = d['parse']['wikitext']['*']
    os.makedirs(OUT, exist_ok=True)
    json.dump({'title': d['parse']['title'], 'wikitext': wt}, open(path, 'w', encoding='utf-8'), ensure_ascii=False)
    return wt


ITEM = re.compile(r'\{\{\s*item List\s*\|\s*id\s*=\s*(\d+)\s*\|\s*item\s*=\s*([^|}]*)', re.I)
NUM = r'\d[\d.]*'
RANGE = re.compile(r'(' + NUM + r')\s*~\s*(' + NUM + r')')
SINGLE = re.compile(r'[+-]\s*(' + NUM + r')')


def clean(cell):
    """The option text of a cell: no markup, placeholders kept ([PROP.])."""
    t = re.sub(r'<span[^>]*>|</span>', '', cell)
    t = t.replace("'''", '').replace("''", '')
    t = re.sub(r'\{\{[^}]*\}\}', '', t)
    t = re.sub(r'\s+', ' ', t).strip()
    return t


def num(s):
    return int(s.replace('.', ''))


def roll(cell):
    """A cell's option: {text, min, max}, or None (empty, struck out, no number)."""
    if '<strike>' in cell or '<s>' in cell:
        return None
    t = clean(cell)
    if not t:
        return None
    m = RANGE.search(t)
    if m:
        return {'text': t, 'min': num(m.group(1)), 'max': num(m.group(2))}
    m = SINGLE.search(t)
    if m:
        v = num(m.group(1))
        return {'text': t, 'min': v, 'max': v}
    return {'text': t, 'min': 0, 'max': 0}  # no value (indestructible, element...)


def parse(wt):
    tables = []
    combiner = None
    lines = wt.split('\n')
    i = 0
    while i < len(lines):
        line = lines[i].strip()
        if line.startswith('|') and '{{rh}}' in line and 'rowspan' not in line:
            m = ITEM.search(line)
            if m:
                combiner = m.group(2).strip()
        if line.startswith('!') and 'Bônus' in line:
            cols = [c.strip() for c in line.lstrip('!').split('!!')]
            bonus = [k for k, c in enumerate(cols) if 'Bônus' in c]
            items, rows, group = [], [], False
            i += 1
            while i < len(lines) and not lines[i].strip().startswith('|}'):
                l = lines[i].strip()
                if l.startswith('|-') or not l.startswith('|'):
                    i += 1
                    continue
                if '{{rh}}' in l:  # the items cell (rowspan)
                    for iid, name in ITEM.findall(l):
                        if name.strip() in ('', '&nbsp;'):
                            group = True
                        else:
                            items.append(int(iid))
                    i += 1
                    continue
                cells = [c for c in l[1:].split('||')]
                rows.append(cells)
                i += 1
            if items and not group:
                pos = [[] for _ in bonus]
                for cells in rows:
                    for p, k in enumerate(bonus):
                        if k - 1 < len(cells):  # the items column has no cell
                            r = roll(cells[k - 1])
                            if r:
                                pos[p].append(r)
                while pos and not pos[-1]:
                    pos.pop()
                tables.append({'combiner': combiner, 'items': items, 'positions': pos})
        i += 1
    return tables


def main():
    wt = fetch('-f' in sys.argv)
    tables = parse(wt)
    json.dump(tables, open(os.path.join(OUT, 'randomopts.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    print(f'{len(tables)} tables, {sum(len(t["items"]) for t in tables)} items')


if __name__ == '__main__':
    main()
