# GeoIP и GeoSite — исходные категории плюс ALL

Репозиторий автоматически загружает базы OpenCCK, сохраняет исходные категории и дополнительно создаёт общую категорию `ALL`, содержащую объединение всех записей. Пользовательские записи добавляются в `ALL`. Бинарные файлы и SHA-256 публикуются в ветку `gh-pages`.

## Источники

- GeoIP (IPv4 CIDR): `https://iplist.opencck.org/?format=geoip&data=cidr4`
- GeoSite (домены): `https://iplist.opencck.org/?format=geosite&data=domains`

## Структура результата

Обе базы содержат исходные категории OpenCCK без изменения и одну дополнительную категорию `ALL`. В `ALL` входят уникальные записи из всех исходных категорий, а также записи из соответствующего пользовательского файла. Пользовательские записи не добавляются в отдельные исходные категории.

Если во входной базе уже есть категория с кодом `ALL`, она не дублируется: её записи включаются в итоговую общую категорию.

## Пользовательские записи

### IP-адреса

Добавляйте IPv4-адреса и CIDR в `custom-ip.txt`: одна запись на строку. Пустые строки и комментарии с `#` игнорируются. Некорректная запись остановит сборку.

### Домены

Добавляйте правила в `custom-domains.txt`, по одному на строку. По умолчанию применяется тип `Domain` (совпадает домен и его поддомены). Доступны префиксы:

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

Пустые строки и комментарии с `#` игнорируются. Некорректные записи остановят сборку.

## Опубликованные файлы

| Назначение | Файл |
|---|---|
| GeoIP | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geoip_iplist.dat` |
| GeoIP SHA-256 | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geoip_iplist.dat.sha256` |
| GeoSite | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geosite_iplist.dat` |
| GeoSite SHA-256 | `https://raw.githubusercontent.com/ElectroZhuk/geoip-iplist-tunnel-all/gh-pages/geosite_iplist.dat.sha256` |

## Автоматическая сборка

GitHub Actions запускает сборку каждые 6 часов, при изменении исходников или пользовательских списков в `main`, а также вручную через **Actions → Build and publish GeoIP and GeoSite → Run workflow**.

Перед публикацией обе базы проходят проверку структуры, включая наличие ровно одной категории `ALL`. При ошибке предыдущие опубликованные файлы остаются нетронутыми.

## Использование в 3x-ui / Xray

Используйте нужную исходную категорию или общую категорию `ALL`. Например:

```json
{
  "type": "field",
  "outboundTag": "vpn",
  "domain": ["ext:geosite_iplist.dat:ALL"]
}
```

Для конкретной категории GeoSite замените `ALL` на её исходный код из OpenCCK, например `youtube`.

GeoIP:

```json
"ip": ["ext:geoip_iplist.dat:ALL"]
```

Для GeoIP можно также указать исходный код страны/категории. Имя файла в правиле должно совпадать с именем базы в каталоге geodata Xray.
