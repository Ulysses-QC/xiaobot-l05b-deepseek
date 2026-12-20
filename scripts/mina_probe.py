# -*- coding: utf-8 -*-
import json, io, time, random, string, urllib.parse, urllib.request, urllib.error, sys
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')


tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
cfg = json.load(io.open(os.path.join(XIAOBOT_HOME, 'config.json'), encoding='utf-8'))
sid = tok['sids']['micoapi']
COOKIE = 'userId=%s; serviceToken=%s' % (tok.get('user_id',''), sid['service_token'])
UA = 'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103'

def rid():
    return 'app_ios_' + ''.join(random.choice(string.ascii_letters + string.digits) for _ in range(30))

def get(uri):
    url = 'https://api2.mina.mi.com' + uri + ('&' if '?' in uri else '?') + 'requestId=' + rid()
    req = urllib.request.Request(url, headers={'Cookie': COOKIE, 'User-Agent': UA})
    with urllib.request.urlopen(req, timeout=25) as r:
        return r.status, r.read().decode('utf-8', 'replace')

def post_ubus(device_id, method, path, message):
    data = urllib.parse.urlencode({
        'deviceId': device_id, 'message': json.dumps(message, ensure_ascii=False, separators=(',', ':')),
        'method': method, 'path': path, 'requestId': rid()
    }).encode('utf-8')
    req = urllib.request.Request('https://api2.mina.mi.com/remote/ubus', data=data, method='POST',
        headers={'Cookie': COOKIE, 'User-Agent': UA, 'Content-Type': 'application/x-www-form-urlencoded'})
    with urllib.request.urlopen(req, timeout=25) as r:
        return r.status, r.read().decode('utf-8', 'replace')

if __name__ == '__main__':
    what = sys.argv[1] if len(sys.argv) > 1 else 'list'
    try:
        if what == 'list':
            st, raw = get('/admin/v2/device_list?master=0')
            d = json.loads(raw)
            print('list http', st, 'code', d.get('code'), d.get('message'))
            for x in d.get('data', []):
                print(' - name=%s hardware=%s deviceID=%s... miotDID=%s' % (x.get('name'), x.get('hardware'), str(x.get('deviceID'))[:8], x.get('miotDID')))
        elif what == 'tts':
            st, raw = get('/admin/v2/device_list?master=0')
            dev = [x for x in json.loads(raw).get('data', []) if x.get('miotDID') == cfg['mi_did']][0]
            did = dev['deviceID']
            t0 = time.time()
            st, raw = post_ubus(did, 'text_to_speech', 'mibrain', {'text': '测试播报，一二三'})
            print('tts http', st, 'elapsed %.2fs' % (time.time()-t0), 'resp', raw[:300])
    except urllib.error.HTTPError as e:
        print('http', e.code, e.read().decode('utf-8','replace')[:300])
    except Exception as e:
        print('err', repr(e)[:300])
