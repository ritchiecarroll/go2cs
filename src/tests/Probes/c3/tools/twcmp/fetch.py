"""Fetches the published packages of the library and keeps their dlls: fetch.py <tree> <version> <folder>

<tree> is a checkout of go2cs: src/go2cs-stdlib.slnx names the packages. The result is the <packages> folder that twcmp reads."""
import concurrent.futures, io, os, re, sys, urllib.error, urllib.request, zipfile

tree, version, folder = sys.argv[1:4]
text = open(os.path.join(tree, 'src', 'go2cs-stdlib.slnx'), encoding='utf-8-sig').read()
names = sorted({os.path.basename(p.replace('\\', '/'))[:-7].lower() for p in re.findall(r'Path="([^"]+\.csproj)"', text)})


def fetch(name):
    package = 'go.' + name
    target = os.path.join(folder, package, version)
    if os.path.isdir(target):
        return None
    try:
        data = urllib.request.urlopen(f'https://api.nuget.org/v3-flatcontainer/{package}/{version}/{package}.{version}.nupkg', timeout=120).read()
    except urllib.error.HTTPError as error:
        return f'{package}: {error.code}'
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        for member in archive.namelist():
            if re.fullmatch(r'(lib|runtimes)/[A-Za-z0-9./_-]+\.dll', member) and '..' not in member:
                path = os.path.join(target, *member.split('/'))
                os.makedirs(os.path.dirname(path), exist_ok=True)
                with open(path, 'wb') as out:
                    out.write(archive.read(member))
    return None


with concurrent.futures.ThreadPoolExecutor(6) as pool:
    missing = [m for m in pool.map(fetch, names) if m]
print(len(names) - len(missing), 'packages in', folder, '| not published:', ', '.join(missing) or 'none')
