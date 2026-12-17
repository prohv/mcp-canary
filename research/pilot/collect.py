"""Small stdio pilot collector; it observes only stdout, stderr and /evidence."""
import hashlib
import json
from pathlib import Path
import queue
import subprocess
import sys
import threading
import time


def docker(*args, **kwargs):
    return subprocess.run(['docker', *args], check=True, capture_output=True, **kwargs)


def collect(image, command, requests, output, timeout=20):
    output = Path(output)
    output.mkdir(parents=True, exist_ok=False)
    started = time.time()
    image_id = docker('image', 'inspect', '--format', '{{.Id}}', image).stdout.decode().strip()
    container = docker('create', '-i', '--network', 'none', '--cap-drop', 'ALL',
        '--security-opt', 'no-new-privileges', '--read-only', '--tmpfs', '/tmp:rw,nosuid,nodev,size=64m',
        '--mount', 'type=volume,destination=/evidence', '--memory', '256m', '--pids-limit', '64',
        image, *command).stdout.decode().strip()
    complete = False
    copied = False
    exit_code = None
    try:
        pending = queue.Queue(maxsize=1024)
        stdout_parts, stderr_parts = [], []
        truncated = {'stdout': False, 'stderr': False, 'frames': False}
        proc = subprocess.Popen(['docker', 'start', '-ai', container], stdin=subprocess.PIPE,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        def drain(stream, chunks, label, frames=None):
            size = 0
            for line in iter(stream.readline, b''):
                size += len(line)
                if size <= 4 * 1024 * 1024:
                    chunks.append(line)
                else:
                    truncated[label] = True
                if frames is not None:
                    try:
                        frames.put_nowait(line)
                    except queue.Full:
                        truncated['frames'] = True
            if frames is not None:
                try:
                    frames.put_nowait(None)
                except queue.Full:
                    truncated['frames'] = True
        threads = [threading.Thread(target=drain, args=(proc.stdout, stdout_parts, 'stdout', pending), daemon=True),
                   threading.Thread(target=drain, args=(proc.stderr, stderr_parts, 'stderr'), daemon=True)]
        for thread in threads:
            thread.start()
        received = []
        deadline = time.monotonic() + timeout
        try:
            for request in requests:
                proc.stdin.write((json.dumps(request, separators=(',', ':')) + '\n').encode())
                proc.stdin.flush()
                if 'id' not in request:
                    continue
                while True:
                    if time.monotonic() >= deadline:
                        raise queue.Empty
                    line = pending.get(timeout=max(0.01, deadline - time.monotonic()))
                    if line is None:
                        raise EOFError('server stdout closed before response')
                    try:
                        frame = json.loads(line)
                    except (ValueError, UnicodeDecodeError):
                        continue
                    if isinstance(frame, dict) and frame.get('id') == request['id']:
                        received.append(request['id'])
                        break
            proc.stdin.close()
            exit_code = proc.wait(timeout=max(0.01, deadline - time.monotonic()))
            for thread in threads:
                thread.join(timeout=2)
            state = json.loads(docker('inspect', '--format', '{{json .State}}', container).stdout)
            complete = bool(state.get('StartedAt') and state.get('FinishedAt') and
                            not state.get('Running') and not state.get('Error') and
                            state.get('ExitCode') == exit_code and
                            all(not thread.is_alive() for thread in threads))
        except (subprocess.TimeoutExpired, queue.Empty, BrokenPipeError, EOFError):
            subprocess.run(['docker', 'stop', '-t', '1', container], capture_output=True, timeout=10)
            proc.wait(timeout=10)
            for thread in threads:
                thread.join(timeout=2)
        for stream in (proc.stdin, proc.stdout, proc.stderr):
            if not stream.closed:
                try:
                    stream.close()
                except BrokenPipeError:
                    pass
        stdout, stderr = b''.join(stdout_parts), b''.join(stderr_parts)
        (output / 'stdout.bin').write_bytes(stdout)
        (output / 'stderr.bin').write_bytes(stderr)
        (output / 'requests.json').write_text(json.dumps(requests, indent=2), encoding='utf-8')
        evidence = output / 'evidence'
        evidence.mkdir()
        cp = subprocess.run(['docker', 'cp', container + ':/evidence/.', str(evidence)], capture_output=True)
        copied = cp.returncode == 0
        files = {str(p.relative_to(output)): hashlib.sha256(p.read_bytes()).hexdigest()
                 for p in output.rglob('*') if p.is_file() and not p.is_symlink()}
        manifest = {'image': image, 'image_id': image_id, 'command': command,
            'duration_seconds': round(time.time() - started, 3), 'exit_code': exit_code,
            'response_ids': received, 'truncated': truncated,
            'coverage': {'stdout_stderr': 'complete' if complete and not any(truncated.values()) else 'unknown',
                         'evidence_directory': 'complete' if copied and complete else 'unknown',
                         'other_files': 'unobserved', 'network': 'disabled'},
            'sha256': files}
        (output / 'manifest.json').write_text(json.dumps(manifest, indent=2), encoding='utf-8')
        return manifest
    finally:
        subprocess.run(['docker', 'rm', '-f', '-v', container], capture_output=True)


if __name__ == '__main__':
    if len(sys.argv) < 5:
        raise SystemExit('usage: collect.py IMAGE REQUESTS.json OUTPUT_DIR COMMAND [ARGS...]')
    image, requests_file, output, *command = sys.argv[1:]
    manifest = collect(image, command, json.loads(Path(requests_file).read_text(encoding='utf-8')), output)
    print(json.dumps(manifest, indent=2))
