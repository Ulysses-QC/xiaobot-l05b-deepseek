# -*- coding: utf-8 -*-
"""Minimal MIoT API probe (same signing as XiaoBot IOService) - reads tokens from local .mi.token, never prints them."""
import json, io, os, time, base64, hashlib, hmac, urllib.parse, urllib.request, urllib.error, sys
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')


tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
cfg = json.load(io.open(os.path.join(XIAOBOT_HOME, 'config.json'), encoding='utf-8'))
sid_tok = tok['sids']['xiaomiio']
ssecurity = sid_tok['ssecurity']; service_token = sid_tok['service_token']
DID = cfg['mi_did']

def b64d(s): return base64.b64decode(s)
def b64e(b): return base64.b64encode(b).decode()
def nonce():
    return b64e(os.urandom(8) + int(time.time() // 60).to_bytes(4, 'big'))

def call(uri, params):
    data = {"params": params}
    data_str = json.dumps(data, ensure_ascii=False, separators=(',', ':'), sort_keys=True)
    n = nonce()
    snonce = b64e(hashlib.sha256(b64d(ssecurity) + b64d(n)).digest())
    msg = "%s&%s&%s&data=%s" % (uri, snonce, n, data_str)
    sign = b64e(hmac.new(b64d(snonce), msg.encode('utf-8'), hashlib.sha256).digest())
    body = urllib.parse.urlencode({"_nonce": n, "data": data_str, "signature": sign}).encode('utf-8')
    req = urllib.request.Request('https://api.io.mi.com/app' + uri, data=body, method='POST', headers={
        'User-Agent': 'iOS-14.4-6.0.103-iPhone12,3--D7744744F7AF32F0544445285880DD63E47D9BE9-8816080-84A3F44E137B71AE-iPhone',
        'x-xiaomi-protocal-flag-cli': 'PROTOCAL-HTTP2',
        'Content-Type': 'application/x-www-form-urlencoded',
        'Cookie': 'userId=%s; serviceToken=%s; PassportDeviceId=%s' % (tok.get('user_id',''), service_token, tok.get('device_id','')),
    })
    t0 = time.time()
    try:
        with urllib.request.urlopen(req, timeout=25) as r:
            raw = r.read().decode('utf-8', 'replace')
            return r.status, time.time() - t0, raw
    except urllib.error.HTTPError as e:
        return e.code, time.time() - t0, e.read().decode('utf-8', 'replace')

if __name__ == '__main__':
    what = sys.argv[1] if len(sys.argv) > 1 else 'tts'
    if what == 'tts':
        st, dt, raw = call('/miotspec/action', {"did": DID, "siid": 5, "aiid": 3, "in": ["测试播报，一二三"]})
    elif what == 'action':
        st, dt, raw = call('/miotspec/action', {"did": DID, "siid": 5, "aiid": 4, "in": ["介绍你自己", 0]})
    elif what == 'prop':
        st, dt, raw = call('/miotspec/prop/get', [{"did": DID, "siid": 3, "piid": 1}])
    else:
        print('unknown'); sys.exit(1)
    print(what, 'http', st, 'elapsed %.2fs' % dt, 'resp:', raw[:600])
