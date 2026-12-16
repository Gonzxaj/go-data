# Rendimiento de Go-Data

## 1. Consumo inicial · 6e61c99

| Métrica | Reposo | 3 clientes | InfluxDB caído |
|---|---:|---:|---:|
| RSS a 2 min (kB) | 51416 | 55620 | 52920 |
| RSS a 5 min (kB) | 105960 | 113580 | 106516 |
| RSS a 10 min (kB) | 193440 | 138188 | 151876 |
| RSS máximo (kB) | 193440 | 198572 | 199820 |
| CPU a 10 min (%) | 3.05 | 4.87 | 2.97 |
| HeapAlloc tras GC (B) | 68445920 | 68847936 | — |
| HeapSys (B) | 179404800 | 187105280 | — |
| NextGC (B) | 130550138 | 130569146 | — |
| Sys (B) | 192624936 | 199444792 | — |
| Goroutines | 12 | 12 | — |

Mediciones de `measurements.md`. Ejecución nativa, fuera de Docker, en un escritorio Linux x86_64 con Go 1.26.11, 12 CPU, unos 500 PID o más y otras cargas activas, incluidas compilaciones. Docker habilitado sin contenedores, netmon en `proc_tcp` sin `NET_ADMIN` y `AUTH_MODE=none`.

- Cada cliente reprodujo con curl las 42 solicitudes originales cada 2 s en ambas versiones. La comparación excluye el ahorro del frontend. Para simular la caída se usó `USE_INFLUX=true` con `INFLUX_URL=http://127.0.0.1:1` (conexión rechazada).
- RSS muestreado cada 5 s durante 10 min; el máximo es sobre todas las muestras. CPU media acumulada desde el arranque sobre un núcleo, según `utime + stime` de `/proc/<pid>/stat`.
- MemStats tras GC forzado y recuento de goroutines en capturas independientes de pprof. «—» indica que falta la captura. Los threads del CSV son hilos del sistema operativo.

## 2. Cómo interpretar la memoria

| Medida | Qué incluye |
|---|---|
| RSS | Páginas residentes del proceso, incluidas pilas, código y mapeos compartidos. |
| HeapAlloc | Bytes de objetos asignados. Tras GC aproxima el heap vivo. |
| HeapInuse | Spans con objetos, incluido el espacio libre dentro de esos spans. |
| HeapIdle / HeapReleased | Spans sin uso y, dentro de ellos, bytes devueltos al sistema operativo. |
| HeapSys / Sys | Espacio virtual del heap (`HeapInuse + HeapIdle`) y total obtenido por el runtime, incluidas pilas y estructuras internas, respectivamente. |
| NextGC | Objetivo de tamaño del heap para el próximo GC. |
| cgroup / docker stats | El cgroup también contabiliza page cache y páginas respaldadas por archivos. En Linux la CLI descuenta caché inactiva. Evitar restarla dos veces. Para aislar memoria anónima, consultar `anon` en `memory.stat` de cgroup v2. |

Los ~100 MB reportados en Docker son compatibles con el patrón de dientes de sierra inicial. En reposo, pprof estimó 63.59 MiB vivos y MemStats registró un objetivo de ~130 MB. Entre ciclos se acumulan asignaciones temporales y el runtime puede conservar páginas libres. Con 3 clientes el RSS pasó de 187456 a 138188 kB entre los minutos 9 y 10. La serie nativa no permite atribuir el consumo exacto del contenedor ni identificar cada GC.

## 3. Problemas detectados

Rutas relativas a `internal/` salvo el frontend. Los porcentajes de funciones son acumulados dentro de cada perfil y pueden solaparse.

| Código | Causa | Evidencia inicial |
|---|---|---|
| `collector/process.go`, `storage/memory.go` | El subslice del top conservaba el array de todos los PID. Los nombres apuntaban al texto completo de cada `stat` en hasta 300 snapshots. | Heap en reposo de 63.59 MiB. `readProcStat` retenía 53.01 MiB (83 %) y `Top` 3.56 MiB. |
| `collector/process.go`, `app/app.go` | Enumeración, lectura, parseo y ordenamiento de procesos cada segundo. | `Top` consumía el 79 % de CPU perfilada en reposo y el 49.9 % con 3 clientes. |
| `netmon/proctcp.go`, `security/connections.go` | Lecturas independientes de las tablas TCP. | `procnet.ReadEntries` representaba el 10.4 % en reposo. |
| `api/handler_stats.go`, `api/handler.go`, `web/static/js/main.js` | Copia superficial de todo el historial por consulta, series repetidas y JSON por cliente. | Con 3 clientes, `http.conn.serve` 24.9 %, `History` 7.4 % y `writeJSON` 7.7 %. |
| `collector/docker.go`, `collector/docker_ports.go` | `size=true` recorría sistemas de archivos cada 2 s. Stats secuenciales, respuestas completas en memoria y doble deduplicación de puertos. | Auditoría y benchmark de puertos. Sin carga real del Engine. |
| `storage/influx.go` | Los canales sin buffer de WriteAPI podían bloquear la recolección durante envíos o reintentos. | Inspección del cliente v2.12.0. La prueba con conexión rechazada no mide latencia de un servidor lento. |

## 4. Cambios implementados

### 285b969 · Formato

Solo gofmt en collector y domain. Sin benchmark aplicable.

### 6e61c99 · Instrumentación

Listener y mux independientes para pprof, desactivados por defecto. Es la referencia inicial, sin medición aislada del costo de instrumentación.

### f6f3119 · Retención de procesos

Se copian los ganadores a un slice de tamaño exacto y se clonan sus nombres. Con 500 PID simulados, la capacidad retenida bajó de 575 a 6 posiciones por snapshot.

### 16105df · Historial circular

`Latest()` sirve el snapshot completo. Las consultas recorren el buffer bajo bloqueo de lectura y los snapshots anteriores descartan campos sin selector histórico. Con 300 entradas, stats pasó de 126509 a 3204 B/op e history de 146880 a 9906 B/op.

### 2751551 · Refresco del dashboard

Se reutiliza la promesa de cada serie durante el tick y se impiden refrescos simultáneos. Las consultas de historial bajaron de 30 a 23 y el total habitual de 42 a 35 por refresco.

### e52eed9 · Docker

Caché de tamaños durante 15 s, stats one-shot cuando hay soporte, decodificación desde el body y timestamp por muestra de cada contenedor para calcular tasas. Deduplicar puertos una sola vez redujo el costo de 37031 a 18555 B/op.

### a034e18 · Escritura en InfluxDB

Un worker consume una cola acotada para aislar al collector de esperas HTTP. Lotes pequeños permiten limitar los reintentos. `Close()` drena y hace flush. Solo se midió la cola nueva, disponible y llena.

### 3d307af · Intervalos configurables

Un ticker de 1 s reemplaza la espera posterior al trabajo. CPU, RAM, red, E/S de disco y sockets mantienen 1 s. El resto reutiliza la última muestra hasta su vencimiento. Las tasas usan tiempo real transcurrido. Para load, temperatura y uso de disco, el benchmark conjunto pasó de 495262 a 209305 ns/op.

### aec1717 · Tablas de sockets compartidas

netmon releía `/proc/net/tcp{,6}` para los puertos en escucha justo después de leerlas para los flujos (los puertos se calculan en cada poll, también en modo conntrack), y ConnWatcher volvía a leerlas cuando su tick de 5 s coincidía con el de 10 s de netmon. Cada tabla parseada se cachea 1 s detrás de un mutex. Benchmark de un poll coincidente con 300 filas: 677178 → 231409 B/op, 635 → 217 µs/op.

### 5833581 · Escaneo de procesos más barato

Lectura de cada `/proc/<pid>/stat` en un buffer reutilizado en lugar de `os.ReadFile` y parseo solo hasta `stime`. Salida idéntica, verificada con un test de equivalencia contra la implementación anterior. Benchmark sobre el `/proc` real (631 PID): 9.4 → 7.5 ms por escaneo, 2.14 MB → 355 KB asignados.

## 5. Benchmarks comparativos

Valores registrados en los commits (`commits.md`).

| Caso | Unidad | Antes | Después |
|---|---|---:|---:|
| Top | slots/op retenidos | 575 | 6 |
| StatsHandler | B/op | 126509 | 3204 |
| HistoryHandler | B/op | 146880 | 9906 |
| DockerPorts | B/op | 37031 | 18555 |

Corrida local de `go test -run '^$' -bench . -benchmem ./internal/...` en Linux/amd64, AMD Ryzen 5 7530U.

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| StatsHandler | 7073 | 3204 | 11 |
| HistoryHandler | 23619 | 9905 | 26 |
| DockerPorts/before | 27132 | 37030 | 43 |
| DockerPorts/after | 14206 | 18555 | 24 |
| Top | 6244923 | 773977 | 5443 |
| SystemIntervals/EverySecond | 495262 | 77375 | 189 |
| SystemIntervals/Defaults | 209305 | 69741 | 166 |
| InfluxWritePoint/available | 191.2 | 160 | 4 |
| InfluxWritePoint/full | 165.8 | 160 | 4 |

`Top` retuvo 6 slots/op. B/op mide asignaciones durante el escaneo. `SystemIntervals` ejecuta ticks consecutivos sobre `/proc`, sin esperar ni incluir el escaneo de procesos. `InfluxWritePoint` mide la operación local sin red. Solo `DockerPorts` reproduce ambas implementaciones en esta corrida.

## 6. Consumo final · 3d307af

Entre paréntesis, reducción relativa calculada como `100 × (inicial − final) / inicial`. Para CPU se comparan promedios acumulados. Los máximos se toman de todas las muestras de 5 s.

| Métrica | Reposo | 3 clientes | InfluxDB caído |
|---|---:|---:|---:|
| RSS a 2 min (kB) | 19504 (62.1 %) | 20044 (64.0 %) | 19612 (62.9 %) |
| RSS a 5 min (kB) | 20840 (80.3 %) | 21896 (80.7 %) | 20828 (80.4 %) |
| RSS a 10 min (kB) | 21116 (89.1 %) | 22380 (83.8 %) | 20672 (86.4 %) |
| RSS máximo (kB) | 21676 (88.8 %) | 22988 (88.4 %) | 22240 (88.9 %) |
| CPU a 10 min (%) | 1.24 (59.3 %) | 2.76 (43.3 %) | 1.30 (56.2 %) |
| HeapAlloc tras GC (B) | 3539896 (94.8 %) | 3674800 (94.7 %) | — |
| HeapSys (B) | 15826944 (91.2 %) | 15269888 (91.8 %) | — |
| NextGC (B) | 7265250 (94.4 %) | 7517362 (94.2 %) | — |
| Sys (B) | 24811784 (87.1 %) | 24828168 (87.6 %) | — |
| Goroutines | 12 (0.0 %) | 12 (0.0 %) | — |

En las ventanas de CPU de pprof, el tiempo muestreado bajó de 2.11 a 0.91 s en reposo y de 3.53 a 2.03 s con 3 clientes. Estas ventanas cubren solo parte de cada corrida.

### A/B tras aec1717 y 5833581

Ambos binarios corriendo en simultáneo 10 min, sin clientes, para que el ruido de la máquina los afecte por igual. La máquina estaba menos cargada que en la tabla anterior, por eso los valores absolutos son menores.

| Métrica | 3d307af | 5833581 |
|---|---:|---:|
| CPU media a 10 min (%) | 0.81 | 0.62 (−23 %) |
| RSS máximo (kB) | 21372 | 20816 |
| Goroutines | 12 | 12 |

## 7. GOGC, GOMEMLIMIT y GOMAXPROCS

Se mantuvieron los valores por defecto. En reposo quedaron ~3.5 MB de heap vivo frente a ~21 MB de RSS y ~24.8 MB de Sys. Reducir `GOGC` o imponer un `GOMEMLIMIT` ajustado deja poco margen de ahorro y puede aumentar el trabajo del GC. Desde Go 1.25, `GOMAXPROCS` considera la cuota de CPU del contenedor. Conviene medir con la cuota real antes de fijarlo.

## 8. Optimizaciones pendientes

| Prioridad | Trabajo | Evidencia final o motivo |
|---|---|---|
| Alta con clientes | Agregar un endpoint batch de history que conserve los buckets. Cachear JSON por generación de snapshot con claves acotadas y autenticación externa a la caché. | Con 3 clientes, HTTP representa el 42 %, `History` el 14.8 % y `writeJSON` el 13.3 %. |
| Media | Precalcular summary y top de netmon por generación. Copiar ip-history bajo lock y ordenar fuera. | Se repiten agregaciones y el ordenamiento bloquea actualizaciones en `netmon/ipstore.go`. |
| Media | En `auth/session.go` y `users/store.go`, consultar el vencimiento junto con la sesión y ejecutar UPDATE solo cuando corresponda. | SELECT y UPDATE por petición sobre una única conexión SQLite. Sin medir en modo session. |
| Media | Detener productores antes de llamar a `InfluxStore.Close()` durante el graceful shutdown en `app/app.go`. | El cierre existe pero falta integrarlo para vaciar pendientes. |
| Según carga | Copiar cadenas retenidas por `security/ssh.go` y evitar reescribir todo el JSONL bajo lock en `eventlog/eventlog.go`. | Un evento puede retener el buffer de lectura completo. Cada lote reescribe el historial. |
| Según carga | Acotar el limiter de `auth/session.go` sin debilitar los límites de acceso. | La limpieza recorre el mapa y conserva todas las entradas vigentes. |

## 9. Posibles regresiones y cambios de comportamiento

| Área | Efecto con los valores por defecto |
|---|---|
| Docker | Refresco cada 5 s en lugar de 2 s. Un contenedor nuevo puede mostrar `SizeRw` en cero hasta 15 s. One-shot depende de que docker-socket-proxy transmita la cabecera `API-Version` de `/_ping` con versión ≥ 1.41. Sin ella se usa el modo anterior. |
| Procesos | Top vacío durante los primeros ~5 s hasta poder calcular deltas. Se actualiza cada 5 s y puede omitir procesos breves. |
| Historial | En los snapshots de 1 s se repiten load (5 s), temperatura (10 s) y uso de disco (30 s) entre lecturas. Pueden perderse picos breves. |
| InfluxDB | Con 32 puntos pendientes se descartan los nuevos. El buffer de reintentos admite hasta 600 puntos (~10 min de entrada), con expulsión de los lotes más antiguos. La expiración por defecto de 180 s o el límite de reintentos pueden provocar pérdidas antes. |
| Frontend | Si el refresco anterior sigue activo se omite el tick siguiente. |
| Sockets | netmon y ConnWatcher pueden ver una tabla de `/proc/net/tcp{,6}` de hasta 1 s de antigüedad. |

## 10. Validación pendiente

Repetir los escenarios durante 1 h y 24 h. Comparar con Docker en producción, contenedores activos, conntrack confirmado e InfluxDB operativo. Verificar recepción de puntos, estabilidad del RSS y del heap tras GC, goroutines y continuidad de las muestras. Probar también el dashboard actualizado con sesiones reales.

Para una corrida nativa desde la raíz, activar pprof solo en loopback (`PPROF_ADDR` por defecto).

```bash
PPROF_ENABLED=true PPROF_ADDR=127.0.0.1:6060 go run ./cmd/server
```

Para Docker, usar un entorno de prueba con las variables de Compose configuradas y sin otra instancia en los mismos puertos. El servicio app usa la red del host. Ejecutar desde el host Linux con cgroup v2.

```bash
docker compose build app
docker compose up -d influx docker-proxy
docker compose run -d --name go-data-perf -e PPROF_ENABLED=true app
docker logs go-data-perf
docker stats --no-stream go-data-perf
docker exec go-data-perf cat /sys/fs/cgroup/memory.stat
docker exec go-data-perf grep '^anon ' /sys/fs/cgroup/memory.stat
```

Tras llenar el historial, tomar perfiles desde el host en cada corrida. Registrar el RSS antes de forzar GC.

```bash
p=http://127.0.0.1:6060/debug/pprof
go tool pprof -top -cum "$p/profile?seconds=60"
go tool pprof -top -inuse_space "$p/heap?gc=1"
go tool pprof -top -alloc_space "$p/allocs"
go tool pprof -top "$p/goroutine"
curl -fsS "$p/heap?debug=1&gc=1"
```

Muestreo por minuto en Docker. Ejecutar con `duracion=1h` y repetir con `duracion=24h`.

```bash
duracion=1h
timeout "$duracion" bash -c '
while true; do
  date -Is
  docker stats --no-stream go-data-perf
  docker exec go-data-perf grep "^VmRSS:" /proc/1/status
  docker exec go-data-perf grep "^anon " /sys/fs/cgroup/memory.stat
  sleep 60
done'
```
