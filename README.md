# GeoIP и GeoSite — объединение всех групп в ALL

Репозиторий автоматически загружает базы OpenCCK, объединяет записи исходных групп в одну категорию Xray/V2Ray `ALL` и публикует бинарные файлы и SHA-256 в ветку `gh-pages`.

## Источники

- GeoIP (IPv4 CIDR): `https://iplist.opencck.org/?format=geoip&data=cidr4`
- GeoSite (домены): `https://iplist.opencck.org/?format=geosite&data=domains`

GeoIP-источник предоставляет IPv4-диапазоны. GeoSite-источник — доменные правила в бинарном формате v2rayGeoSiteDat.

## Пользовательские записи

### IP-адреса

Добавляйте IPv4-адреса и CIDR в `custom-ip.txt`: одна запись на строку. Пустые строки и комментарии с `#` игнорируются. Некорректная запись остановит сборку.

### Домены

Добавляйте правила в `custom-domains.txt`, по одному на строку. По умолчанию применяется тип `Domain` (совпадает домен и его поддомены). Доступны явные префиксы:

- `full:` — точное совпадение;
- `keyword:` или `substr:` — поиск подстроки;
- `regex:` — регулярное выражение.

Пример:

```text
example.com
full:exact.example.org
keyword:example
regex:^([a-z0-9-]+\.)?example\.net$
```

Пустые строки и строки с `#` игнорируются. Некорректные записи остановят сборку. Оба пользовательских файла хранятся в `main` и не перезаписываются публикацией.

## Опубликованные файлы

После успешного запуска workflow:

| Назначение | Файл |
|---|---|
| GeoIP | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geoip_iplist.dat` |
| GeoIP SHA-256 | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geoip_iplist.dat.sha256` |
| GeoSite | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geosite_iplist.dat` |
| GeoSite SHA-256 | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geosite_iplist.dat.sha256` |

## Автоматическая сборка

GitHub Actions запускает сборку каждые 6 часов, при изменении исходников или пользовательских списков в `main`, а также вручную через **Actions → Build and publish GeoIP and GeoSite → Run workflow**.

Обе базы проверяются до публикации. Если скачивание, обработка или проверка завершаются ошибкой, публикация не выполняется, а предыдущие файлы в `gh-pages` остаются доступными.

## Использование в 3x-ui / Xray

Добавьте GeoSite как пользовательскую GeoSite-базу с alias `iplist` и URL:

`https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geosite_iplist.dat`

Пример правила маршрутизации:

```json
{
  "type": "field",
  "outboundTag": "vpn",
  "domain": ["ext:geosite_iplist.dat:ALL"]
}
```

Существующая GeoIP-база остаётся доступна по прежнему URL и используется без изменений:

```json
"ip": ["ext:geoip_iplist.dat:ALL"]
```

Убедитесь, что оба файла находятся в каталоге geodata, который использует Xray, и что имена в правилах совпадают с именами файлов.
