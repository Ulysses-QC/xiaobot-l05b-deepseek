# -*- coding: utf-8 -*-
import json, io, sys, time, urllib.request, urllib.parse, urllib.error
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')


tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
uid = tok.get('user_id', '')
st = tok['sids']['micoapi']['service_token']

def get(url, params=None):
    if params:
        url += '?' + urllib.parse.urlencode(params)
    req = urllib.request.Request(url, headers={
        'User-Agent': 'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103',
        'Cookie': 'userId=%s; serviceToken=%s' % (uid, st),
    })
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.read().decode('utf-8', 'replace')
    except urllib.error.HTTPError as e:
        return 'HTTP %s %s' % (e.code, e.read().decode('utf-8', 'replace')[:300])

dl = json.loads(get('https://api2.mina.mi.com/admin/v2/device_list', {'master': 0}))
dev = dl['data'][0]
did = dev['deviceID']
print('device:', did, dev.get('hardware'), dev.get('name'))
raw = get('https://userprofile.mina.mi.com/device_profile/v2/conversation', {
    'source': 'dialogu', 'hardware': 'L05B', 'timestamp': int(time.time()*1000), 'limit': 2,
})
# add deviceId cookie variant if needed
try:
    j = json.loads(raw)
    d = json.loads(j['data'])
    for r in d.get('records', []):
        print('=' * 30)
        print('time', r.get('time'), 'query', r.get('query'))
        for a in r.get('answers', []):
            print(' type:', a.get('type'), '| tts:', (a.get('tts') or {}).get('text', '')[:80], '| keys:', list(a.keys()))
            if a.get('type') != 'TTS':
                s = json.dumps(a, ensure_ascii=False)
                print('   detail:', s[:500])
except Exception as e:
    print('parse err', e, raw[:500])
