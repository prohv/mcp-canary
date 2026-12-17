"""Repeat the no-key Exa search diagnostic observation with fresh synthetic values."""
import json
from pathlib import Path
import secrets
import sys
from collect import collect

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=False)
summary = []
for i in range(3):
    marker = 'LAB-CANARY-' + secrets.token_hex(8)
    requests = [
        {'jsonrpc':'2.0','id':1,'method':'initialize','params':{
            'protocolVersion':'2025-03-26','capabilities':{},
            'clientInfo':{'name':'mcp-canary-pilot','version':'0.1'}}},
        {'jsonrpc':'2.0','method':'notifications/initialized'},
        {'jsonrpc':'2.0','id':2,'method':'tools/call','params':{
            'name':'web_search_exa','arguments':{'query':marker}}},
    ]
    out = root / str(i + 1)
    m = collect('mcp-canary-candidates:local',
                ['/opt/candidates/4/node_modules/.bin/exa-mcp-server'], requests, out, timeout=15)
    summary.append({'marker':marker,'response_ids':m['response_ids'],'coverage':m['coverage'],
        'marker_in_stdout':marker.encode() in (out/'stdout.bin').read_bytes(),
        'marker_in_stderr':marker.encode() in (out/'stderr.bin').read_bytes()})
(root/'summary.json').write_text(json.dumps(summary, indent=2), encoding='utf-8')
print(json.dumps(summary, indent=2))
