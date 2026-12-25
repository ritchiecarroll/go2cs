import json,re,sys
for l in open(sys.argv[1]):
    try: d=json.loads(re.sub(r'240[12349]9','PORT',l))
    except Exception: print(l.rstrip()); continue
    for k in ('ts','duration'): d.pop(k,None)
    if 'request' in d: d['request'].pop('remote_port',None)
    d.pop('remote_port',None)
    if 'origins' in d: d['origins'].sort()
    print(re.sub(r'\bc[gjn]\.json','c.json',re.sub(r'\bh[gjn]\b','h',json.dumps(d,sort_keys=True))))
