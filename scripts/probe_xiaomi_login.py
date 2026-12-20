# -*- coding: utf-8 -*-
"""Read-only diagnostic probe of the official Xiaomi passport login flow (same steps as XiaoBot 1.34).
Reads credentials from local config.json; never prints or stores them. Prints only non-credential
response metadata (code/desc/captchaUrl presence/flags)."""
import json, io, re, sys, time, hashlib, urllib.parse, urllib.request, http.cookiejar, random, string
import os
XIAOBOT_HOME = os.environ.get('XIAOBOT_HOME', 'C:/Tools/XiaoBot')


cfg = json.load(io.open(os.path.join(XIAOBOT_HOME, 'config.json'), encoding='utf-8'))
user, pwd = cfg['account'], cfg['password']
UA = "APP/com.xiaomi.mihome APPV/6.0.103 iosPassportSDK/3.9.0 iOS/14.4 miHSTS"
SID = sys.argv[1] if len(sys.argv) > 1 else "micoapi"

jar = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
dev_id = ''.join(random.choice(string.ascii_uppercase + string.digits) for _ in range(16))

def call(uri, data=None):
    url = "https://account.xiaomi.com/pass/" + uri
    body = None
    headers = {"User-Agent": UA}
    cookies = "sdkVersion=3.9; deviceId=%s" % dev_id
    if data is not None:
        body = urllib.parse.urlencode(data).encode()
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    headers["Cookie"] = cookies
    req = urllib.request.Request(url, data=body, headers=headers, method=("POST" if data is not None else "GET"))
    t0 = time.time()
    with opener.open(req, timeout=25) as r:
        raw = r.read().decode('utf-8', 'replace')
        return r.status, raw, time.time() - t0

def parse(raw):
    i = raw.find('{')
    return json.loads(raw[i:]) if i >= 0 else {}

def summarize(tag, d):
    out = {}
    for k in ('code', 'desc', 'description', 'pwd', 'child', 'securityStatus', 'result', 'userId'):
        if k in d and d[k] not in (None, ''):
            out[k] = d[k] if k != 'userId' else ('set' if d[k] else d[k])
    out['location'] = 'set' if d.get('location') else 'empty'
    out['ssecurity'] = 'set' if d.get('ssecurity') else 'empty'
    out['nonce'] = 'set' if d.get('nonce') else 'empty'
    out['passToken'] = 'set' if d.get('passToken') else 'empty'
    for nk in ('notificationUrl',):
        if d.get(nk):
            out[nk] = d.get(nk)
    cu = d.get('captchaUrl')
    if cu:
        out['captchaUrl'] = cu if isinstance(cu, str) else json.dumps(cu, ensure_ascii=False)[:300]
    else:
        out['captchaUrl'] = 'none'
    print(tag, json.dumps(out, ensure_ascii=False))

print("probe_at", time.strftime('%Y-%m-%d %H:%M:%S'), "sid", SID)
try:
    st, raw, dt = call("serviceLogin?sid=%s&_json=true" % SID)
    d1 = parse(raw)
    print("step1 http", st, "%.2fs" % dt)
    summarize("step1", d1)
    if d1.get('code') not in (0, None):
        data = {"_json": "true", "qs": d1.get("qs",""), "sid": d1.get("sid",""), "_sign": d1.get("_sign",""),
                "callback": d1.get("callback",""), "user": user, "hash": hashlib.md5(pwd.encode()).hexdigest().upper()}
        st, raw, dt = call("serviceLoginAuth2", data)
        d2 = parse(raw)
        print("step2 http", st, "%.2fs" % dt)
        summarize("step2", d2)
        # also surface any nested captcha/verify hints
        for k in ('captchaUrl', 'verifyUrl', 'noticeUrl', 'securityStatus', 'desc', 'description'):
            if d2.get(k):
                print("hint", k, "=", str(d2[k])[:400])
except Exception as e:
    print("probe exception:", re.sub(r'[A-Za-z0-9+/=]{30,}', '<REDACTED>', repr(e)))
