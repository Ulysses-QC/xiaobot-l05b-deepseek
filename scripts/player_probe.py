# -*- coding: utf-8 -*-
"""只读探测：查看/操作小爱音箱播放器状态（通过 Mina ubus）。

设备 ID 不写死在脚本里：优先用环境变量 XIAOBOT_DEVICE_ID，否则从 device_list 自动获取第一台设备。
注意：player_play_operation 的 pause/stop 会暂停 MIoT TTS，调试时不要对正在播报的音箱执行。
"""
import json, io, os, sys, time, urllib.parse, urllib.request

XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')
tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
uid = tok.get('user_id', ''); st_mina = tok['sids']['micoapi']['service_token']
_MINA_UA = 'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103'

def _device_id():
    env = os.environ.get('XIAOBOT_DEVICE_ID')
    if env:
        return env
    url = 'https://api2.mina.mi.com/admin/v2/device_list?' + urllib.parse.urlencode({'master': 0})
    req = urllib.request.Request(url, headers={'User-Agent': _MINA_UA, 'Cookie': 'userId=%s; serviceToken=%s' % (uid, st_mina)})
    d = json.loads(urllib.request.urlopen(req, timeout=15).read().decode('utf-8', 'replace'))
    return d['data'][0]['deviceID']

devid = _device_id()

def ubus(method, path, message):
    d=urllib.parse.urlencode({'deviceId':devid,'method':method,'path':path,'message':json.dumps(message)}).encode()
    req=urllib.request.Request('https://api2.mina.mi.com/remote/ubus', data=d, method='POST', headers={'User-Agent':_MINA_UA,'Content-Type':'application/x-www-form-urlencoded','Cookie':'userId=%s; serviceToken=%s; deviceId=%s'%(uid,st_mina,devid)})
    return urllib.request.urlopen(req,timeout=10).read().decode('utf-8','replace')

def st():
    try:
        r=json.loads(ubus('player_get_play_status','mediaplayer',{'media':'app_ios'}))
        info=(r.get('data') or {}).get('info')
        j=json.loads(info) if info else {}
        return 'status=%s vol=%s media=%s pos=%s dur=%s tracks=%d' % (j.get('status'), j.get('volume'), j.get('media_type'), (j.get('play_song_detail') or {}).get('position'), (j.get('play_song_detail') or {}).get('duration'), len(j.get('track_list') or []))
    except Exception as e:
        return 'ERR '+str(e)

if __name__ == '__main__':
    cmd = sys.argv[1]
    if cmd == 'status':
        print(st())
    elif cmd == 'op':
        action = sys.argv[2]
        print('op', action, 'resp:', ubus('player_play_operation','mediaplayer',{'action':action,'media':'app_ios'})[:260])
        for i in range(3):
            time.sleep(1.2); print('  ', st())
