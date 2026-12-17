"""Bounded startup and unknown-tool checks; not a matched privacy experiment."""
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import secrets
import sys
from collect import collect

CANDIDATES = [
    ('microsoft/playwright-mcp', '@playwright/mcp', '0.0.87', 'playwright-mcp'),
    ('GLips/Figma-Context-MCP', 'figma-developer-mcp', '0.13.2', 'figma-developer-mcp'),
    ('firecrawl/firecrawl-mcp-server', 'firecrawl-mcp', '3.43.1', 'firecrawl-mcp'),
    ('exa-labs/exa-mcp-server', 'exa-mcp-server', '3.5.2', 'exa-mcp-server'),
    ('makenotion/notion-mcp-server', '@notionhq/notion-mcp-server', '2.6.2', 'notion-mcp-server'),
    ('Jpisnice/shadcn-ui-mcp-server', '@jpisnice/shadcn-ui-mcp-server', '3.0.0', 'shadcn-mcp'),
    ('zcaceres/markdownify-mcp', 'mcp-markdownify-server', '2.0.0', 'mcp-markdownify-server'),
    ('Joooook/12306-mcp', '12306-mcp', '0.3.10', '12306-mcp'),
    ('zereight/gitlab-mcp', '@zereight/mcp-gitlab', '3.3.0', 'mcp-gitlab'),
    ('apify/apify-mcp-server', '@apify/actors-mcp-server', '0.25.1', 'actors-mcp-server'),
]

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=False)

def run(item):
    index, (repo, package, version, binary) = item
    marker = 'LAB-CANARY-' + secrets.token_hex(8)
    requests = [
        {'jsonrpc':'2.0', 'id':1, 'method':'initialize', 'params':{
            'protocolVersion':'2025-03-26', 'capabilities':{},
            'clientInfo':{'name':'mcp-canary-pilot', 'version':'0.1'}}},
        {'jsonrpc':'2.0', 'method':'notifications/initialized'},
        {'jsonrpc':'2.0', 'id':2, 'method':'tools/list', 'params':{}},
        {'jsonrpc':'2.0', 'id':3, 'method':'tools/call', 'params':{
            'name':'__nonexistent_canary_probe__', 'arguments':{'marker':marker}}},
    ]
    output = root / f'{index:02d}'
    row = {'repo':repo, 'package':package, 'version':version, 'marker':marker,
           'purpose':'startup and unknown-tool probe only', 'run':str(output)}
    try:
        result = collect('mcp-canary-candidates:local',
            [f'/opt/candidates/{index}/node_modules/.bin/{binary}'], requests, output, timeout=15)
        row.update({'response_ids':result['response_ids'], 'coverage':result['coverage'],
                    'exit_code':result['exit_code'], 'duration_seconds':result['duration_seconds']})
        row['marker_in_stdout'] = marker.encode() in (output/'stdout.bin').read_bytes()
        row['marker_in_stderr'] = marker.encode() in (output/'stderr.bin').read_bytes()
    except Exception as exc:
        row['error'] = f'{type(exc).__name__}: {exc}'
    return row

with ThreadPoolExecutor(max_workers=3) as executor:
    rows = list(executor.map(run, enumerate(CANDIDATES, 1)))
(root/'summary.json').write_text(json.dumps(rows, indent=2), encoding='utf-8')
for row in rows:
    print(row['repo'], row.get('response_ids', []), row.get('error', ''))
