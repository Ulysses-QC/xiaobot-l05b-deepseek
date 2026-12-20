# -*- coding: utf-8 -*-
"""发送 MIoT 指令到 L05B 并回读对话记录（只打印 query/answer，不打印 token）"""
import json, io, os, time, base64, hashlib, hmac, urllib.parse, urllib.request, urllib.error, sys
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')


tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
cfg = json.load(io.open(os.path.join(XIAOBOT_HOME, 'config.json'), encoding='utf-8'))
sid_tok = tok['sids']['xiaomiio']
ssecurity = sid_tok['ssecurity']; service_token = sid_tok['service_token']
DID = cfg['mi_did']; device_id = tok.get('device_id', '')

def _device_id():
    env = os.environ.get('XIAOBOT_DEVICE_ID')
    if env:
        return env
    uid = tok.get('user_id', ''); st = tok['sids']['micoapi']['service_token']
    url = 'https://api2.mina.mi.com/admin/v2/device_list?' + urllib.parse.urlencode({'master': 0})
    req = urllib.request.Request(url, headers={'User-Agent': 'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103', 'Cookie': 'userId=%s; serviceToken=%s' % (uid, st)})
    d = json.loads(urllib.request.urlopen(req, timeout=15).read().decode('utf-8', 'replace'))
    return d['data'][0]['deviceID']

def b64d(s): return base64.b64decode(s)
def b64e(b): return base64.b64encode(b).decode()
def nonce(): return b64e(os.urandom(8) + int(time.time() // 60).to_bytes(4, 'big'))

def mi_call(uri, params):
    data = {"params": params}
    data_str = json.dumps(data, ensure_ascii=False, separators=(',', ':'), sort_keys=True)
    n = nonce(); snonce = b64e(hashlib.sha256(b64d(ssecurity) + b64d(n)).digest())
    msg = "%s&%s&%s&data=%s" % (uri, snonce, n, data_str)
    sign = b64e(hmac.new(b64d(snonce), msg.encode(), hashlib.sha256).digest())
    body = urllib.parse.urlencode({"_nonce": n, "data": data_str, "signature": sign}).encode()
    req = urllib.request.Request('https://api.io.mi.com/app' + uri, data=body, method='POST', headers={
        'User-Agent': 'Android-7.1.1-1.0.0-ONEPLUS A3010-136-%s APP/xiaomi.smarthome APPV/62830' % device_id,
        'x-xiaomi-protocal-flag-cli': 'PROTOCAL-HTTP2',
        'Content-Type': 'application/x-www-form-urlencoded',
        'Cookie': 'userId=%s; serviceToken=%s; PassportDeviceId=%s' % (tok.get('user_id',''), service_token, device_id),
    })
    with urllib.request.urlopen(req, timeout=25) as r:
        return r.read().decode('utf-8', 'replace')

def latest_records(limit=3):
    uid = tok.get('user_id', ''); st = tok['sids']['micoapi']['service_token']
    did = _device_id()
    url = 'https://userprofile.mina.mi.com/device_profile/v2/conversation?' + urllib.parse.urlencode({'source':'dialogu','hardware':'L05B','timestamp':int(time.time()*1000),'limit':limit})
    req = urllib.request.Request(url, headers={'User-Agent':'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103','Cookie':'userId=%s; serviceToken=%s; deviceId=%s' % (uid, st, did)})
    raw = urllib.request.urlopen(req, timeout=15).read().decode('utf-8','replace')
    return json.loads(json.loads(raw)['data']).get('records', [])

def show(records, n=3):
    for r in records[:n]:
        ts = time.strftime('%H:%M:%S', time.localtime(r['time']/1000))
        print('  [%s] query=%r' % (ts, r.get('query')))
        for a in r.get('answers', []):
            print('      %s: %s' % (a.get('type'), ((a.get('tts') or {}).get('text') or '')[:70]))

if __name__ == '__main__':
    mode = sys.argv[1]
    if mode == 'action':
        text = sys.argv[2]
        print('action:', text)
        print(' resp:', mi_call('/miotspec/action', {"did": DID, "siid": 5, "aiid": 4, "in": [text, 0]})[:300])
        for i in range(4):
            time.sleep(1.5)
            try:
                recs = latest_records(2)
                show(recs, 1)
            except Exception as e:
                print('  err', e)
    elif mode == 'list':
        show(latest_records(4), 4)
