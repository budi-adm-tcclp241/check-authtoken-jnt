# check-authtoken-jnt

Mengecek apakah authToken JMS J&T masih bisa dipakai.

## Deploy di Railway
1. New Project > Deploy from GitHub repo > pilih repo ini.
2. Settings > Networking > Generate Domain.

## Pemakaian
Buka `https://DOMAIN-ANDA/` di browser, isi authToken.

Atau lewat terminal:

    curl https://DOMAIN-ANDA/check -H "authToken: TOKEN_ANDA"

`status`: `valid`, `invalid`, atau `unknown` (tidak bisa dipastikan, HTTP 502).

## Variabel opsional
- `TOKEN_HEADER` (default `authToken`): samakan dengan nama header di DevTools.
- `CHECK_URL` (default `https://jmsgw.jntexpress.id/authn/checkToken`)
