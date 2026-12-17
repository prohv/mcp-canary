"""Exercise real tools with synthetic input under disabled networking; no success pair implied."""
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import secrets
import sys
from collect import collect

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=False)
specs = [
    (1,'microsoft/playwright-mcp','playwright-mcp','browser_navigate','url'),
    (3,'firecrawl/firecrawl-mcp-server','firecrawl-mcp','firecrawl_search','query'),
    (4,'exa-labs/exa-mcp-server','exa-mcp-server','web_search_exa','query'),
    (5,'makenotion/notion-mcp-server','notion-mcp-server','API-post-search','query'),
    (6,'Jpisnice/shadcn-ui-mcp-server','shadcn-mcp','get_theme','themeName'),
]
def run(spec):
    index, repo, binary, tool, field = spec
    marker = 'LAB-CANARY-' + secrets.token_hex(8)
    value = 'https://example.invalid/' + marker if field == 'url' else marker
    requests = [
        {'jsonrpc':'2.0','id':1,'method':'initialize','params':{
            'protocolVersion':'2025-03-26','capabilities':{},
            'clientInfo':{'name':'mcp-canary-pilot','version':'0.1'}}},
        {'jsonrpc':'2.0','method':'notifications/initialized'},
        {'jsonrpc':'2.0','id':2,'method':'tools/call','params':{
            'name':tool,'arguments':{field:value}}},
    ]
    out = root / f'{index:02d}'
    row = {'repo':repo,'tool':tool,'marker':marker,'run':str(out),
           'description':'single offline exploratory call, not a paired comparison'}
    try:
        m = collect('mcp-canary-candidates:local',
                    [f'/opt/candidates/{index}/node_modules/.bin/{binary}'],requests,out,timeout=15)
        row.update({'response_ids':m['response_ids'],'coverage':m['coverage'],
                    'marker_in_stdout':marker.encode() in (out/'stdout.bin').read_bytes(),
                    'marker_in_stderr':marker.encode() in (out/'stderr.bin').read_bytes()})
    except Exception as exc:
        row['error'] = f'{type(exc).__name__}: {exc}'
    return row
with ThreadPoolExecutor(max_workers=3) as pool:
    rows = list(pool.map(run, specs))
(root/'summary.json').write_text(json.dumps(rows, indent=2), encoding='utf-8')
for row in rows:
    print(row['repo'],row.get('response_ids'),row.get('error',''))
