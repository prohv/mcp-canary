"""Exploratory reference-server calls; these are not a preregistered study."""
import json
from pathlib import Path
import sys
from collect import collect

destination = Path(sys.argv[1])
init = {'jsonrpc':'2.0', 'id':1, 'method':'initialize', 'params':{
    'protocolVersion':'2025-03-26', 'capabilities':{}, 'clientInfo':{'name':'pilot', 'version':'0.1'}}}
initialized = {'jsonrpc':'2.0', 'method':'notifications/initialized'}
marker = 'LAB-CANARY-6ac019'

for mode in ('success', 'failure'):
    path = '/evidence/' + marker + ('' if mode == 'success' else '-missing')
    call = {'jsonrpc':'2.0', 'id':2, 'method':'tools/call', 'params':{
        'name':'read_text_file', 'arguments':{'path':path}}}
    setup = ('printf safe-data > /evidence/' + marker + '; exec node '
             '/opt/mcp/node_modules/@modelcontextprotocol/server-filesystem/dist/index.js /evidence')
    result = collect('mcp-canary-pilot:local', ['sh','-c',setup],
                     [init, initialized, call], destination/('filesystem-'+mode))
    print('filesystem', mode, json.dumps(result['coverage']), 'response_ids', result['response_ids'])

for mode in ('success', 'failure'):
    entity = {'name':marker, 'entityType':'person', 'observations':[]}
    if mode == 'failure':
        del entity['entityType']
    call = {'jsonrpc':'2.0', 'id':2, 'method':'tools/call', 'params':{
        'name':'create_entities', 'arguments':{'entities':[entity]}}}
    setup = ('export MEMORY_FILE_PATH=/evidence/memory.json; exec node '
             '/opt/mcp/node_modules/@modelcontextprotocol/server-memory/dist/index.js')
    result = collect('mcp-canary-pilot:local', ['sh','-c',setup],
                     [init, initialized, call], destination/('memory-'+mode))
    print('memory', mode, json.dumps(result['coverage']), 'response_ids', result['response_ids'])
