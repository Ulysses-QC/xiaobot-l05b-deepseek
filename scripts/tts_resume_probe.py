# -*- coding: utf-8 -*-
"""诊断：暂停的喜马拉雅队列与 MIoT TTS 的相互影响"""
import json, io, sys, time, base64, os, hashlib, hmac, urllib.parse, urllib.request
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')

sys.path.insert(0, 'scripts')
from player_probe import ubus, st

tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
cfg = json.load(io.open(os.path.join(XIAOBOT_HOME, 'config.json'), encoding='utf-8'))
sid = tok['sids']['xiaomiio']; ssecurity = sid['ssecurity']; st_io = sid['service_token']
DID = cfg['mi_did']; device_id = tok.get('device_id', ''); uid = tok.get('user_id', '')

def b64d(s): return base64.b64decode(s)
def b64e(b): return base64.b64encode(b).decode()
def nonce(): return b64e(os.urandom(8) + int(time.time() // 60).to_bytes(4, 'big'))

def mi_tts(text, tries=3):
    uri = '/miotspec/action'
    data_str = json.dumps({"params": {"did": DID, "siid": 5, "aiid": 3, "in": [text]}}, ensure_ascii=False, separators=(',', ':'), sort_keys=True)
    for t in range(tries):
        try:
            n = nonce(); snonce = b64e(hashlib.sha256(b64d(ssecurity) + b64d(n)).digest())
            msg = "%s&%s&%s&data=%s" % (uri, snonce, n, data_str)
            sign = b64e(hmac.new(b64d(snonce), msg.encode(), hashlib.sha256).digest())
            body = urllib.parse.urlencode({"_nonce": n, "data": data_str, "signature": sign}).encode()
            req = urllib.request.Request('https://api.io.mi.com/app' + uri, data=body, method='POST', headers={
                'User-Agent': 'Android-7.1.1-1.0.0-ONEPLUS A3010-136-%s APP/xiaomi.smarthome APPV/62830' % device_id,
                'x-xiaomi-protocal-flag-cli': 'PROTOCAL-HTTP2',
                'Content-Type': 'application/x-www-form-urlencoded',
                'Cookie': 'userId=%s; serviceToken=%s; PassportDeviceId=%s' % (uid, st_io, device_id),
            })
            return urllib.request.urlopen(req, timeout=30).read().decode()
        except Exception as e:
            print('  tts attempt %d failed: %s' % (t + 1, e))

def snap():
    try:
        r = json.loads(ubus('player_get_play_status', 'mediaplayer', {'media': 'app_ios'}))
        info = (r.get('data') or {}).get('info')
        j = json.loads(info) if info else {}
        psd = j.get('play_song_detail') or {}
        return 'status=%s pos=%s dur=%s tracks=%d title=%s' % (j.get('status'), psd.get('position'), psd.get('duration'), len(j.get('track_list') or []), str((psd.get('title') or ''))[:20])
    except Exception as e:
        return 'ERR ' + str(e)

if __name__ == '__main__':
    mode = sys.argv[1] if len(sys.argv) > 1 else 'A'
    t0 = time.time()
    print('BEFORE', snap())
    if mode == 'A':
        print('send TTS (natural finish watch)')
        r = mi_tts('一加一等于二，二加二等于四，三加三等于六，四加四等于八，五加五等于十。')
        print('tts resp at %.1fs: %s' % (time.time() - t0, r[:80]))
        for i in range(20):
            time.sleep(0.8)
            print('  %.1fs' % (time.time() - t0), snap())
    elif mode == 'B':
        print('send TTS then pause at 3.0s')
        r = mi_tts('测试暂停影响，甲乙丙丁戊己庚辛壬癸，子丑寅卯辰巳午未申酉。')
        print('tts resp at %.1fs: %s' % (time.time() - t0, r[:80]))
        paused = False
        for i in range(20):
            time.sleep(0.7)
            el = time.time() - t0
            print('  %.1fs' % el, snap())
            if not paused and el > 3.2:
                paused = True
                try: print('   pause resp:', ubus('player_play_operation', 'mediaplayer', {'action': 'pause', 'media': 'app_ios'})[:80])
                except Exception as e: print('   pause err', e)
    elif mode == 'C':
        act = sys.argv[2]
        print('op', act, 'resp:', ubus('player_play_operation', 'mediaplayer', {'action': act, 'media': 'app_ios'})[:200])
        for i in range(4):
            time.sleep(1.0); print('  ', snap())
