"""Local read-only statistics viewer for Codex. Python 3.9+."""
import bisect
import datetime
import hashlib
import json
import os
from pathlib import Path
import secrets
from http.server import BaseHTTPRequestHandler, HTTPServer
import sys
import time
import webbrowser

HERE = Path(__file__).resolve().parent
RES = HERE if (HERE / 'dashboard.html').exists() else HERE.parent / 'Sources/CodexAccountSwitcher/Resources'
HOME = Path(os.environ.get('CODEX_HOME') or Path.home() / '.codex')
if sys.platform == 'darwin':
    BASE = Path.home() / 'Library/Application Support'
elif os.name == 'nt':
    BASE = Path(os.environ.get('LOCALAPPDATA') or Path.home() / 'AppData/Local')
else:
    BASE = Path(os.environ.get('XDG_DATA_HOME') or Path.home() / '.local/share')
STORE = BASE / 'Codex Account Switcher'
KEYS = dict(tokens='total_tokens', input='input_tokens', output='output_tokens',
            cache='cached_input_tokens', reasoning='reasoning_output_tokens')


def key(account):
    return hashlib.sha256(account.encode()).hexdigest() if account else ''


def scan(home=HOME, store=STORE):
    def read(name):
        path = store / name
        return json.loads(path.read_text(encoding='utf-8-sig')) if path.is_file() else {}
    names = {key(a['accountID']): a.get('note') or a.get('email') or a.get('displayName') or '—'
             for a in read('accounts.json').get('accounts', []) if a.get('accountID')}
    changes = read('statistics-timeline.json').get('changes', [])
    times = [c['start'] + 978307200 for c in changes]
    events = []
    skipped = 0
    for folder in ('sessions', 'archived_sessions'):
        for file in (home / folder).rglob('*.jsonl'):
            previous = {}
            creator = ''
            model = project = '—'
            try:
                stream = file.open('rb')
            except OSError:
                skipped += 1
                continue
            with stream:
                for line in stream:
                    if not any(k in line[:200] for k in (b'session_meta', b'turn_context', b'token_count',
                                                         b'task_complete', b'task_started')):
                        continue
                    try:
                        row = json.loads(line)
                        p = row['payload']
                        if row['type'] in ('session_meta','turn_context'):
                            if row['type'] == 'session_meta':
                                creator = key(p.get('creator_account_id'))
                            model = p.get('model') or model
                            if p.get('cwd'):
                                project = p['cwd'].replace('\\','/').rstrip('/').split('/')[-1]
                            continue
                        if row['type'] != 'event_msg':
                            continue
                        date = datetime.datetime.fromisoformat(row['timestamp'].replace('Z','+00:00')).timestamp()
                        index = bisect.bisect_right(times,date)
                        owner = changes[index-1]['key'] if index else creator
                        e = dict.fromkeys(KEYS,0)
                        e.update(date=date, file=file.name, owner=owner, model=model, project=project, turns=0, seconds=0)
                        if p['type'] == 'task_started':
                            e['turns'] = 1
                        elif p['type'] == 'task_complete':
                            e['seconds'] = (p.get('duration_ms') or 0)/1000
                        elif p['type'] == 'token_count' and p.get('info'):
                            usage = p['info']['total_token_usage']
                            if usage['total_tokens'] < previous.get('total_tokens',0):
                                previous = {}
                            for dest, src in KEYS.items():
                                e[dest] = max(0,usage.get(src,0)-previous.get(src,0))
                            previous = usage
                            if not e['tokens']:
                                continue
                        else:
                            continue
                        events.append(e)
                    except (ValueError,TypeError,KeyError,AttributeError,OverflowError):
                        skipped += 1
    langs = [s.split('|') for s in (RES/'languages.txt').read_text(encoding='utf8').splitlines()]
    return dict(events=events, names=names, languages=langs, skipped=skipped)


def main():
    route = '/' + secrets.token_urlsafe(24) + '/'
    class Handler(BaseHTTPRequestHandler):
        def log_message(self,*args):
            pass

        def do_GET(self):
            if self.headers.get('Host') != host or self.path not in (route,route+'data'):
                self.send_error(404)
                return
            if self.path == route:
                content = (RES/'dashboard.html').read_bytes()
                mime = 'text/html'
            else:
                content = json.dumps(scan(),ensure_ascii=False).encode()
                mime = 'application/json'
            self.send_response(200)
            self.send_header('Content-Type',mime+'; charset=utf-8')
            self.send_header('Cache-Control','no-store')
            self.send_header('Referrer-Policy','no-referrer')
            self.send_header('X-Frame-Options','DENY')
            self.send_header('Content-Length',str(len(content)))
            self.end_headers()
            self.wfile.write(content)
            self.server.last = time.monotonic()

    with HTTPServer(('127.0.0.1',0),Handler) as server:
        host = '127.0.0.1:' + str(server.server_port)
        url = 'http://' + host + route
        print(url,flush=True)
        webbrowser.open(url)
        server.last = time.monotonic()
        server.timeout = 5
        while time.monotonic()-server.last < 1800:
            server.handle_request()


if __name__ == '__main__':
    main()
