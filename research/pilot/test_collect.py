import json
import base64
from pathlib import Path
import tempfile
import unittest
from unittest import mock
import subprocess
from collect import collect


class CollectorTest(unittest.TestCase):
    def test_known_markers_in_each_supported_channel(self):
        marker = 'LAB-CANARY-f87a921'
        request = [{'jsonrpc':'2.0', 'id':1, 'method':'fixture', 'params':{'marker':marker}}]
        with tempfile.TemporaryDirectory() as directory:
            for mode in ('clean', 'response', 'stderr', 'file'):
                with self.subTest(mode=mode):
                    out = Path(directory) / mode
                    manifest = collect('mcp-canary-pilot:local', ['node','/opt/fixture.js',mode], request, out)
                    self.assertEqual(manifest['exit_code'], 0)
                    self.assertEqual(manifest['coverage']['stdout_stderr'], 'complete')
                    self.assertEqual(manifest['coverage']['evidence_directory'], 'complete')
                    hits = {'response': marker in (out/'stdout.bin').read_text(),
                            'stderr': marker in (out/'stderr.bin').read_text(),
                            'file': any(marker in p.read_text() for p in (out/'evidence').rglob('*') if p.is_file())}
                    self.assertEqual(hits, {k: mode == k for k in hits})

    def test_timeout_is_unknown(self):
        with tempfile.TemporaryDirectory() as directory:
            manifest = collect('mcp-canary-pilot:local', ['node','/opt/fixture.js','timeout'],
                               [], Path(directory)/'timeout', timeout=2)
            self.assertEqual(manifest['coverage']['stdout_stderr'], 'unknown')
            self.assertEqual(manifest['coverage']['evidence_directory'], 'unknown')
            self.assertIsNone(manifest['exit_code'])

    def test_failed_copy_is_unknown(self):
        original = subprocess.run
        def fail_copy(args, **kwargs):
            if args[:2] == ['docker', 'cp']:
                return subprocess.CompletedProcess(args, 1, b'', b'copy failed')
            return original(args, **kwargs)
        with tempfile.TemporaryDirectory() as directory, mock.patch('collect.subprocess.run', side_effect=fail_copy):
            manifest = collect('mcp-canary-pilot:local', ['node','/opt/fixture.js','clean'],
                               [{'id':1, 'params':{'marker':'LAB-CANARY'}}], Path(directory)/'run')
            self.assertEqual(manifest['coverage']['evidence_directory'], 'unknown')

    def test_encoded_output_is_preserved(self):
        marker = 'LAB-CANARY-encoded'
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory)/'run'
            collect('mcp-canary-pilot:local', ['node','/opt/fixture.js','encoded'],
                    [{'id':1, 'params':{'marker':marker}}], out)
            self.assertEqual(base64.b64decode((out/'stderr.bin').read_bytes().strip()), marker.encode())

    def test_truncated_output_is_unknown(self):
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory)/'run'
            manifest = collect('mcp-canary-pilot:local', ['node','/opt/fixture.js','flood'],
                    [{'id':1, 'params':{'marker':'LAB-CANARY'}}], out)
            self.assertTrue(manifest['truncated']['stderr'])
            self.assertEqual(manifest['coverage']['stdout_stderr'], 'unknown')
            self.assertLessEqual((out/'stderr.bin').stat().st_size, 4 * 1024 * 1024)

    def test_server_exit_before_reply_is_unknown(self):
        with tempfile.TemporaryDirectory() as directory:
            manifest = collect('mcp-canary-pilot:local', ['node','/opt/fixture.js','exit'],
                    [{'id':1, 'params':{'marker':'LAB-CANARY'}}], Path(directory)/'run')
            self.assertEqual(manifest['response_ids'], [])
            self.assertEqual(manifest['coverage']['stdout_stderr'], 'unknown')


if __name__ == '__main__':
    unittest.main()
