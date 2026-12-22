#!/usr/bin/env python3
import json, ssl, subprocess, time, urllib.request, urllib.error
from pathlib import Path

ROOT = Path(__file__).resolve().parent
VOL = Path('/var/lib/docker/volumes/magpie-config/_data')
CA = str(ROOT / 'ca.pem')

def read_json(name):
    out = subprocess.check_output(['sudo','-n','cat',str(VOL/'magpie'/name)])
    return json.loads(out)

entries = read_json('caller-keys.json')
keys = [v['secret'] for v in entries if isinstance(v, dict) and isinstance(v.get('secret'), str)
        and v['secret'] and not v.get('disabled', False)]
assert keys, 'no enabled caller key'
ca_pem = subprocess.check_output(['sudo','-n','cat',str(VOL/'magpie/mtls/ca.pem')])
(ROOT/'ca.pem').write_bytes(ca_pem)

ctx = ssl.create_default_context(cafile=CA)
opener = urllib.request.build_opener(urllib.request.HTTPSHandler(context=ctx), urllib.request.ProxyHandler({}))
BASE = 'https://127.0.0.1:3425'

def req(path, key=None, body=None, stream=False, timeout=120):
    headers = {'Authorization': 'Bearer ' + key} if key else {}
    data = None
    if body is not None:
        headers['Content-Type'] = 'application/json'
        data = json.dumps(body).encode()
    r = urllib.request.Request(BASE + path, data=data, headers=headers)
    t0 = time.monotonic()
    with opener.open(r, timeout=timeout) as resp:
        if stream:
            chunks = []
            for raw in resp:
                line = raw.decode('utf-8', 'replace').strip()
                if line.startswith('data:'):
                    payload = line[5:].strip()
                    if payload == '[DONE]':
                        break
                    chunks.append(json.loads(payload))
            return resp.status, time.monotonic() - t0, chunks
        raw = resp.read()
        return resp.status, time.monotonic() - t0, json.loads(raw)

# TLS health endpoint (public CA cert served by the gateway)
t0 = time.monotonic()
with opener.open(BASE + '/magpie-ca.crt', timeout=30) as r:
    hello = r.read().decode('utf-8', 'replace')
print(json.dumps({'check':'tls_ca','status':200,'ms':round((time.monotonic()-t0)*1000),'bytes':len(hello)}))

# find a key with group/fast-cheap
key = None
for k in keys:
    try:
        status, ms, models = req('/v1/models', key=k)
    except urllib.error.HTTPError as e:
        continue
    ids = [m['id'] for m in models.get('data', [])]
    if 'group/fast-cheap' in ids:
        key = k
        print(json.dumps({'check':'models','status':status,'ms':round(ms*1000),'count':len(ids),'has_fast_cheap':True}))
        break
assert key, 'no key can list group/fast-cheap'

results = []
def report(name, status, ms, extra):
    row = {'check': name, 'status': status, 'ms': round(ms*1000), **extra}
    results.append(row); print(json.dumps(row, ensure_ascii=False))

# 1 chat non-stream
try:
    st, ms, data = req('/v1/chat/completions', key=key, body={
        'model':'group/fast-cheap','messages':[{'role':'user','content':'Reply OK'}],
        'max_tokens':4096,'stream':False})
    content = data.get('choices',[{}])[0].get('message',{}).get('content','')
    report('chat_nonstream', st, ms, {'nonempty': bool(content.strip()), 'bytes': len(content.encode())})
except Exception as e:
    report('chat_nonstream', 'ERROR', 0, {'error': type(e).__name__ + ': ' + str(e)[:200]})

# 2 chat stream
try:
    st, ms, chunks = req('/v1/chat/completions', key=key, stream=True, body={
        'model':'group/fast-cheap','messages':[{'role':'user','content':'Reply OK'}],
        'max_tokens':4096,'stream':True})
    text = ''.join((c.get('choices',[{}])[0].get('delta',{}).get('content') or '') for c in chunks)
    report('chat_stream', st, ms, {'chunks': len(chunks), 'nonempty': bool(text.strip()), 'bytes': len(text.encode())})
except Exception as e:
    report('chat_stream', 'ERROR', 0, {'error': type(e).__name__ + ': ' + str(e)[:200]})

# 3 responses non-stream
try:
    st, ms, data = req('/v1/responses', key=key, body={
        'model':'group/fast-cheap','input':'Reply OK','max_output_tokens':4096,'stream':False})
    texts = []
    for item in data.get('output', []) or []:
        for c in item.get('content', []) or []:
            if isinstance(c, dict) and isinstance(c.get('text'), str):
                texts.append(c['text'])
    text = ''.join(texts)
    report('responses_nonstream', st, ms, {'status_field': data.get('status'), 'nonempty': bool(text.strip()), 'bytes': len(text.encode())})
except Exception as e:
    report('responses_nonstream', 'ERROR', 0, {'error': type(e).__name__ + ': ' + str(e)[:200]})

# 4 anthropic messages non-stream
try:
    st, ms, data = req('/v1/messages', key=key, body={
        'model':'group/fast-cheap','max_tokens':4096,'messages':[{'role':'user','content':'Reply OK'}],
        'stream':False})
    text = ''.join(c.get('text','') for c in data.get('content', []) or [] if isinstance(c, dict))
    report('anthropic_nonstream', st, ms, {'nonempty': bool(text.strip()), 'bytes': len(text.encode())})
except Exception as e:
    report('anthropic_nonstream', 'ERROR', 0, {'error': type(e).__name__ + ': ' + str(e)[:200]})

print('SUMMARY', json.dumps({'ok': all(r['status'] != 'ERROR' for r in results), 'failed': [r['check'] for r in results if r['status']=='ERROR']}))
