# -*- coding: utf-8 -*-
import json, io, time, urllib.request, urllib.parse
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')

tok = json.load(io.open(os.path.join(XIAOBOT_HOME, '.mi.token'), encoding='utf-8'))
uid = tok.get('user_id',''); st = tok['sids']['micoapi']['service_token']
url = 'https://api2.mina.mi.com/admin/v2/device_list?' + urllib.parse.urlencode({'master': 0, 'timestamp': int(time.time()*1000)})
req = urllib.request.Request(url, headers={'User-Agent':'MiHome/6.0.103 (com.xiaomi.mihome; build:6.0.103.1; iOS 14.4.0) Alamofire/6.0.103 MICO/iOSApp/appStore/6.0.103','Cookie':'userId=%s; serviceToken=%s' % (uid, st)})
r = urllib.request.urlopen(req, timeout=20).read().decode('utf-8','replace')
d = json.loads(r)
for dev in d.get('data', []) or []:
    print('name=%s hardware=%s deviceID=%s' % (dev.get('name'), dev.get('hardware'), dev.get('deviceID')))
    print('  online=%r presence=%r alias=%r' % (dev.get('online'), dev.get('presence'), dev.get('alias')))
