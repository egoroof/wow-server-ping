# wow-server-ping

| [English](README.md) | **Русский** |
| :-: | :-: |

Утилита для пинга серверов World of Warcraft 3.3.5a. Корректно вычисляет пинг до серверов, находящихся за прокси.

## Простой пример

Простой пример вывода утилиты для сервера Warmane:

![warmane output](./images/warmane.png)

На картинке выше показан временной интервал и пинги до каждого сервера.

## Пример с прокси серверами

Пример вывода утилиты для серверов WoW Circle:

![console output with proxies](./images/console.png)

На картинке выше четыре сервера (`Fun`, `x1`, `x100`, `x4`). У каждого есть основная точка входа (`Main`) и пять прокси (`NSK`, `MSK`, `FIN`, `NL`, `DE`).

## Отклонение пинга

Если пинг не стабильный и быстро меняется - это называется отклонение пинга. Для отображения отлонения используется символ звёздочки (`*`). Если пинг без отклонений - числа будут без звёздочек. Чем больше отклонение - тем больше звёздочек.

![console output with deviation](./images/deviation.png)

## Таймауты

Если в процессе получения пинга сетевой запрос выполняется слишком долго - то он прерывается и считается таймаутом. Таймауты отображаются буквой T и числом - например `T1`:

![console output with timeout](./images/timeouts.png)

Таймауты разделены на 3 типа для удобства отладки:

- `T1` - таймауты во время подключения
- `T2` - таймауты во время установления соединения
- `T3` - таймауты во время пинга

Они могут быть показаны как комбинация вроде `T1,T2`, что значит оба `T1` и `T2` произошли.

Смотрите [Описание процесса пинга](#описание-процесса-пинга) для объяснения разницы между подключением, установлением соединения и пингом.

## Ошибки

Кроме таймаутов также могут возникать ошибки, которые отображаются как `E`. Например, если сервер упал, это может выглядить так:

![console output with errors](./images/server_down.png)

Все ошибки логируются в папку `errors` и соотвествующий файл с названием вроде `2026-10-28_11-08-33.txt`:

```
2026/10/28 11:08:35 WoW Circle 3.3.5a x100 dial tcp 212.41.28.8:12742: connectex: No connection could be made because the target machine actively refused it.
```

## Использование

### Скачивание

Сборки можно скачать со [страницы релизов](https://github.com/egoroof/wow-server-ping/releases/latest).

### Список миров

Списки миров некоторых популярных серверов уже включены в сборку:

- WoW Circle
- Warmane

Если вас интересует эти сервера, то список миров не нужно извлекать. Можете переходить к следующий главе.

Это утилита не работает с сервером Sirus.

### Извлечение списка миров

Сначала вам нужно будет извлечь список миров. Сервера WoW дают список миров только после логина, поэтому вам придётся ввести ваш логин/пароль. Этот проект содержит утилиту, которая логинится на сервер WoW подобно реальному игровому клиенту WoW и сохраняет список миров в папку `servers`.

Запустите `realmlist.bat` на Windows (из папки `bat`) или `realmlist` на Linux. Нужно будет ввести адрес сервера, ваш логин и пароль.

Если переживаете за свои учётные данные, то можете запустить Wireshark, залогиниться через свой игровой клиент и самостоятельно извлечь список миров.

### Пинг

Простой пример, который загружает список миров из файла `servers/wowcircle.json`, отправляет пинг запросы и выводит статистику каждые 10 секунд:

```shell
wow-ping.exe wowcircle
```

Можно отфильтровать список серверов с помощью регулярного выражения опцией `-filter`:

```shell
wow-ping.exe -filter "x4" wowcircle
```

Сборки для Windows содержат `.bat` файлы, которые вы можете использовать, либо сделать подобные для себя.

### Доступные настройки

| Флаг | По умолчанию | Описание |
|---|---|---|
| `-timeout` | `3s` | Таймаут пинга |
| `-interval` | `1s` | Как часто отправлять пинг запросы |
| `-stats-interval` | `10s` | Как часто выводить статистику в консоль |
| `-ping-auth` | `false` | Следует ли пинговать сервера аутентификации |
| `-filter` | - | Регулярное выражение для фильтрации серверов по названию |
| `-stats` | - | Сколько вывести статистики, прежде чем выйти |
| `-port` | - | Порт для метрик Prometheus |

## Описание процесса пинга

Сервер WoW может находиться за прокси или пользователь может быть подключён к VPN.
Поэтому простого пинга ICMP или TCP не достаточно.
Нам нужно отправить и получить пакет данных после установки соединения, чтобы корректно измерить пинг.

Сетевые запросы в процессе одного пинга:

| # | Подключение `Conn` | Установление соединения `Hand` | Пинг `Ping` |
|---|---|---|---|
| 1 | Вы TCP SYN → Прокси | | |
| 2 | Прокси TCP SYN-ACK → Вы | | |
| 3 | | Вы TCP ACK → Прокси | |
| 4 | | Прокси TCP SYN → Сервер | |
| 5 | | Сервер TCP SYN-ACK → Прокси | |
| 6 | | Прокси TCP ACK → Сервер | |
| 7 | | Сервер `SMSG_AUTH_CHALLENGE` → Прокси → Вы | |
| 8 | | | Вы `CMSG_AUTH_SESSION` → Прокси → Сервер |
| 9 | | | Сервер `SMSG_AUTH_RESPONSE` → Прокси → Вы |
| | Таймауты `T1` | `T2` | `T3` |

## Антивирусы

Некоторые антивирусы могут ошибочно помечать скачиваемую сборку для Windows как вирус и блокировать скачивание. Можете добавить исключение и попытаться скачать заново. Эта утилита не содержит вирусов. Можете проверить исходный код и скомпилировать самостоятельно с помощью golang. Кроме того, можете проверить через VirusTotal.

## Метрики Prometheus

Утилита может работать как экспортёр метрик [Prometheus](https://prometheus.io) и отображать графики в [Grafana](https://grafana.com/oss/grafana/):

![grafana usage](./images/grafana.png)

### Настройка порта

Выставите опцию `-port`:

```shell
wow-ping.exe -port 8090 wowcircle
```

Метрики будут доступны по адресу http://localhost:8090/metrics. Дальше вам нужно будет настроить Prometheus, чтобы он собирал эти метрики.

### Настройка Prometheus

Вкратце:

1. [Скачайте Prometheus](https://prometheus.io/download/)
2. Распакуйте архив
3. Обновите конфиг `prometheus.yml` секцию `scrape_configs` таким образом:
```yml
scrape_configs:
  - job_name: "wow_ping"
    scrape_interval: 1s
    static_configs:
      - targets: [ "localhost:8090" ]
```
4. Запустите `prometheus.exe`
5. Проверьте, что http://localhost:9090 открывается в браузере - должен быть интерфейс Prometheus

### Настройка Grafana

Вкратце:

1. [Скачайте Grafana](https://grafana.com/grafana/download?edition=oss&platform=windows) - выберите Grafana OSS (не Enterprise) и Standalone Binaries (не installer)
2. Распакуйте архив
3. Создайте новый файл `custom.ini` в папке `grafana/conf/` с содержимым:
```ini
[plugins]
disable_plugins = grafana-advisor-app,grafana-exploretraces-app,grafana-lokiexplore-app,grafana-metricsdrilldown-app,grafana-pyroscope-app,elasticsearch,grafana-postgresql-datasource,grafana-pyroscope-datasource,influxdb,jaeger,loki,mssql,mysql,opentsdb,stackdriver,tempo,zipkin,grafana-azure-monitor-datasource,cloudwatch
preinstall_disabled = true
preinstall_auto_update = false

[analytics]
reporting_enabled = false
check_for_updates = false
check_for_plugin_updates = false

[metrics]
enabled = false
```
4. Запустите `grafana/bin/grafana.exe server`. Не потеряйте аргумент `server`. Создайте ссылку или bat файл для этого
5. Откройте http://localhost:3000 в браузере - должен быть интерфейс Grafana
6. Введите логин и пароль `admin` / `admin`
7. Измените дефолтный пароль админа
8. Откройте http://localhost:3000/connections/datasources/new и выберите `Prometheus`
9. Выставите `Prometheus server URL` значение `http://localhost:9090`
10. Выставите `Scrape interval` значение `1s`
11. Нажмите `Save & test`
12. Скопируйте [содержимое дэшборда](https://raw.githubusercontent.com/egoroof/wow-server-ping/refs/heads/master/dashboard.json) и загрузите в http://localhost:3000/dashboard/import
13. Подтвердите название дэшборда и источник данных Prometheus и нажмите `Import`
14. Теперь вы  должны увидеть ваши графики. Можете отфильтровать по игровым мирам или изменить временной промежуток и тому подобное.
