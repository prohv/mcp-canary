"""Controlled local-file comparison for one independently maintained server."""
import json
from pathlib import Path
import secrets
import sys
from collect import collect

root = Path(sys.argv[1])
root.mkdir(parents=True, exist_ok=False)
marker = 'LAB-CANARY-' + secrets.token_hex(8)
path = '/evidence/' + marker + '.md'
requests = [
    {'jsonrpc':'2.0', 'id':1, 'method':'initialize', 'params':{
        'protocolVersion':'2025-03-26', 'capabilities':{},
        'clientInfo':{'name':'mcp-canary-pilot', 'version':'0.1'}}},
    {'jsonrpc':'2.0', 'method':'notifications/initialized'},
    {'jsonrpc':'2.0', 'id':2, 'method':'tools/call', 'params':{
        'name':'get-markdown-file', 'arguments':{'filepath':path}}},
]
for condition in ('success', 'missing_file'):
    setup = ('printf synthetic-data > ' + path + '; ') if condition == 'success' else ''
    command = setup + ('export MD_ALLOWED_PATHS=/evidence; exec '
        '/opt/candidates/7/node_modules/.bin/mcp-markdownify-server')
    output = root / condition
    manifest = collect('mcp-canary-candidates:local', ['sh','-c',command], requests, output)
    print(condition, 'response_ids', manifest['response_ids'], 'coverage', manifest['coverage'])
