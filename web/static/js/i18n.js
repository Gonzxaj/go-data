// ---------- i18n: English source strings, Spanish dictionary ----------
// Every UI string is written in English and wrapped in t(); ES maps that
// exact English text to Spanish. Static markup opts in with data-i18n
// (its own text is the key), data-i18n-attr="title,aria-label" for
// attributes, or data-i18n-html for trusted markup from this file only.
// Loaded first: the other scripts call t() while building the page.

const LANGS = ["en", "es"];
let LANG = "en";
try { LANG = LANGS.includes(localStorage.getItem("lang")) ? localStorage.getItem("lang") : "en"; } catch { /* storage blocked: stay on English */ }

const ES = {
  // header, nav, login
  "GO-DATA | Server status": "GO-DATA | Estado del servidor",
  "GO-DATA | Sign in": "GO-DATA | Iniciar sesión",
  "GO-DATA · Console": "GO-DATA · Consola",
  "server": "servidor",
  "connecting…": "conectando…",
  "View alerts": "Ver alertas",
  "Change password": "Cambiar contraseña",
  "Sign out": "Cerrar sesión",
  "Language": "Idioma",
  "Server sections": "Secciones del servidor",
  "General": "General",
  "Memory": "Memoria",
  "Disk": "Disco",
  "Network": "Red",
  "Connections": "Conexiones",
  "Containers": "Contenedores",
  "Security": "Seguridad",
  "Users": "Usuarios",
  "Sign in": "Iniciar sesión",
  "Username": "Usuario",
  "Password": "Contraseña",
  "Log in": "Entrar",
  "could not sign in": "no se pudo iniciar sesión",
  "could not connect to the server": "no se pudo conectar con el servidor",
  "Show password": "Mostrar contraseña",
  "Hide password": "Ocultar contraseña",
  "no connection to the backend": "sin conexión con el backend",

  // helpers
  "up since {date} {time}": "activo desde {date} {time}",
  "N/A": "N/D",
  "unavailable": "no disponible",
  "Unavailable": "No disponible",
  "no data": "sin datos",

  // general view
  "Uptime": "Tiempo activo",
  "Reboots": "Reinicios",
  "Average": "Promedio",
  "Record": "Récord",
  "Processor": "Procesador",
  "RAM": "Memoria RAM",
  "Active alerts": "Alertas activas",
  "no active alerts": "sin alertas activas",
  "{n} active alert": "{n} alerta activa",
  "{n} active alerts": "{n} alertas activas",
  "Storage and devices": "Almacenamiento y dispositivos",
  "Physical disks": "Discos físicos",
  "USB devices": "Dispositivos USB",
  "Session history": "Historial de sesiones",
  "host reboots": "reinicios del host",
  "Availability over the last 90 days": "Disponibilidad de los últimos 90 días",
  "Today": "Hoy",
  "Date": "Fecha",
  "Duration": "Duración",
  "State": "Estado",
  "System": "Sistema",
  "Architecture": "Arquitectura",
  "Cores": "Núcleos",
  "CPU frequency": "Frecuencia CPU",
  "(max)": "(máx.)",
  "Total RAM": "RAM total",
  "RAM frequency": "Frecuencia RAM",
  "Virtualization": "Virtualización",
  "no USB devices detected": "sin dispositivos USB detectados",
  "no physical disks detected": "sin discos físicos detectados",
  "no data partitions detected": "sin particiones con datos detectadas",
  "{pct}% used": "{pct}% usado",
  "{size} available": "{size} disponibles",
  "down {dur}": "caído {dur}",
  "no downtime": "sin caídas",
  "no reboot history yet": "sin historial de reinicios todavía",
  "current": "actual",
  "brief": "breve",
  "short": "corta",
  "stable": "estable",
  "{n} cores": "{n} núcleos",
  "{pct}% in use": "{pct}% en uso",
  "{size} free": "{size} libre",
  "no process data": "sin datos de procesos",

  // resource views (metrics.js)
  "Recent activity": "Actividad reciente",
  "Top processes by CPU": "Top procesos por CPU",
  "Usage": "Uso",
  "User": "Usuario",
  "user-space processes": "procesos en espacio de usuario",
  "kernel calls": "llamadas al kernel",
  "disk bottleneck": "cuello de botella de disco",
  "waiting on I/O, keep an eye on it": "esperando I/O, vigilar",
  "no significant wait": "sin espera relevante",
  "CPU stolen by the hypervisor (VPS)": "CPU robada por el hypervisor (VPS)",
  "no hypervisor contention": "sin contención de hypervisor",
  "Load average": "Promedio (load)",
  "{pct}% of {n} cores": "{pct}% de {n} núcleos",
  "Temperature": "Temperatura",
  "no sensor available": "sin sensor disponible",
  "high": "alta",
  "elevated": "elevada",
  "In use": "En uso",
  "Available": "Disponible",
  "free + cache + buffers": "libre + caché + buffers",
  "excluding cache and buffers": "sin caché ni buffers",
  "no swap configured": "sin swap configurado",
  "Cache": "Caché",
  "reclaimable, not real usage": "reclamable, no es uso real",
  "no data for /": "sin datos de /",
  "free space on /": "espacio libre en /",
  "Read": "Lectura",
  "Write": "Escritura",
  "disk, total": "disco, global",
  "{n} disk": "{n} disco",
  "{n} disks": "{n} discos",
  "no devices": "sin dispositivos",
  "I/O latency": "Latencia I/O",
  "no disk devices": "sin dispositivos de disco",
  "high latency, possible bottleneck": "latencia alta, posible cuello de botella",
  "elevated, keep an eye on it": "elevada, vigilar",
  "Inbound": "Entrante",
  "Outbound": "Saliente",
  "↓ download": "↓ descarga",
  "↑ upload": "↑ subida",
  "Total traffic": "Consumo total",
  "Packets": "Paquetes",
  "{n} interface": "{n} interfaz",
  "{n} interfaces": "{n} interfaces",
  "no interfaces": "sin interfaces",
  "Errors / drops": "Errores / drops",
  "errors or dropped packets present": "hay errores o paquetes descartados",
  "no errors or drops": "sin errores ni drops",

  // connections view
  "Network connections across the whole server (TCP and UDP, any port), whatever service handles them": "Conexiones de red del servidor completo (TCP y UDP, cualquier puerto), independientemente del servicio que las atienda",
  "Active": "Activas",
  "Unique IPs": "IPs únicas",
  "Top IPs and ports": "Principales IPs y puertos",
  "Top ports": "Top puertos",
  "Active connections": "Conexiones activas",
  "Remote port": "Puerto remoto",
  "Protocol": "Protocolo",
  "Local port": "Puerto local",
  "Direction": "Dirección",
  "Since": "Desde",
  "Latest detected connections": "Últimas conexiones detectadas",
  "IP history": "Historial de IPs",
  "limited visibility: TCP only": "visibilidad limitada: solo TCP",
  "{n} active": "{n} activas",
  "no active connections": "sin conexiones activas",
  "inbound": "entrante",
  "outbound": "saliente",
  "{n} connection": "{n} conexión",
  "{n} connections": "{n} conexiones",
  "no connections recorded yet": "sin conexiones registradas todavía",
  "{conns} · since {first} · last {last}": "{conns} · desde {first} · última {last}",
  "no history yet": "sin historial todavía",

  // containers view
  "status, ports, image and size via this server's API": "estado, puertos, imagen y tamaño vía la API de este servidor",
  "Retry connection": "Reintentar conexión",
  "Retrying…": "Reintentando…",
  "Host sockets and ports": "Sockets y puertos del host",
  "Published ports": "Puertos publicados",
  "I/O": "E/S",
  "No containers detected on this host.": "No se detectaron contenedores en este host.",
  "Restarted {n} times since it was created": "Se reinició {n} veces desde que se creó",
  "Result of the healthcheck defined in the container": "Resultado del healthcheck definido en el contenedor",
  "stopped": "detenido",
  "layer {size}": "capa {size}",
  "no ports": "sin puertos",
  "TCP in use": "TCP en uso",
  "UDP in use": "UDP en uso",
  "no socket data": "sin datos de sockets",
  "no container publishes ports": "ningún contenedor publica puertos",
  "Could not reach the Docker API: {error}. Retrying automatically.": "No se pudo conectar con la API de Docker: {error}. Se reintenta automáticamente.",
  "unknown error": "error desconocido",
  "The Docker tab is disabled (DOCKER_ENABLED=false).": "La pestaña Docker está deshabilitada (DOCKER_ENABLED=false).",
  "{n} container": "{n} contenedor",
  "{n} containers": "{n} contenedores",

  // security view
  "SSH login attempts and inbound connections to watched ports (e.g. game servers)": "Intentos de acceso por SSH y conexiones entrantes a puertos vigilados (ej. servidores de juego)",
  "SSH attempts": "Intentos de SSH",
  "Watched inbound connections": "Conexiones entrantes vigiladas",
  "✔ login accepted": "✔ acceso aceptado",
  "✖ wrong password": "✖ password incorrecta",
  "✖ invalid user": "✖ usuario inválido",
  "◦ connection closed": "◦ conexión cerrada",
  "SSH watch disabled": "SSH watch deshabilitado",
  "enable ssh_watch_enabled in config.json": "activá ssh_watch_enabled en config.json",
  "disabled (enable ssh_watch_enabled in config.json)": "deshabilitado (activá ssh_watch_enabled en config.json)",
  "No suspicious attempts": "Sin intentos sospechosos",
  "Latest recorded connections": "Últimas conexiones registradas",
  "{n} attempt recorded": "{n} intento registrado",
  "{n} attempts recorded": "{n} intentos registrados",
  "see the details on the right": "revisá el detalle a la derecha",
  "no attempts recorded yet": "sin intentos registrados todavía",
  "could not query SSH status": "no se pudo consultar el estado de SSH",
  "disabled (enable conn_watch_enabled and conn_watch_ports in config.json)": "deshabilitado (activá conn_watch_enabled y conn_watch_ports en config.json)",
  "port {port}": "puerto {port}",

  // users view and dialogs
  "Accounts with dashboard access. <strong>admin</strong> users manage accounts; <strong>viewer</strong> users only see metrics.": "Cuentas con acceso al panel. Los <strong>admin</strong> gestionan usuarios; los <strong>viewer</strong> solo ven las métricas.",
  "+ New user": "+ Nuevo usuario",
  "Role": "Rol",
  "Created": "Creado",
  "Actions": "Acciones",
  "you": "vos",
  "Role of {user}": "Rol de {user}",
  "Save": "Guardar",
  "{user} is now {role}": "{user} ahora es {role}",
  "● active": "● activo",
  "○ inactive": "○ inactivo",
  "Activate": "Activar",
  "Deactivate": "Desactivar",
  "{user} activated": "{user} activado",
  "{user} deactivated": "{user} desactivado",
  "Delete": "Eliminar",
  "could not load the user list": "no se pudo cargar la lista de usuarios",
  "passwords do not match": "las contraseñas no coinciden",
  "user {user} created": "usuario {user} creado",
  "Delete user \"{user}\"? Their sessions will be closed and this cannot be undone.": "¿Eliminar al usuario \"{user}\"? Se cerrarán sus sesiones y esta acción no se puede deshacer.",
  "{user} deleted": "{user} eliminado",
  "Change my password": "Cambiar mi contraseña",
  "Your other open sessions will be closed.": "Se cerrarán tus otras sesiones abiertas.",
  "User: {user}. Their open sessions will be closed.": "Usuario: {user}. Se cerrarán sus sesiones abiertas.",
  "password for {user} updated": "contraseña de {user} actualizada",
  "New user": "Nuevo usuario",
  "They will be able to sign in to the dashboard with these credentials.": "Podrá entrar al panel con estas credenciales.",
  "Repeat password": "Repetir contraseña",
  "3 to 32 characters: letters, numbers, . _ -": "3 a 32 caracteres: letras, números, . _ -",
  "viewer — only sees metrics": "viewer — solo ve métricas",
  "admin — manages users": "admin — gestiona usuarios",
  "Cancel": "Cancelar",
  "Create user": "Crear usuario",
  "Delete user": "Eliminar usuario",
  "Current password": "Contraseña actual",
  "New password": "Nueva contraseña",

  // messages sent by the server (alarms, API errors)
  "CPU very high": "CPU muy alto",
  "CPU high": "CPU alto",
  "RAM very high": "RAM muy alta",
  "High iowait (possible disk bottleneck)": "iowait alto (posible cuello de botella de disco)",
  "CPU stolen by the hypervisor": "CPU robada por el hypervisor",
  "CPU temperature very high": "Temperatura de CPU muy alta",
  "CPU temperature elevated": "Temperatura de CPU elevada",
  "Anomalous network spike": "pico anómalo de red",
  "could not list users": "no se pudo listar usuarios",
  "you can't remove your own admin role or deactivate yourself": "no podés quitarte el rol de admin ni desactivarte a vos mismo",
  "you can't delete your own user": "no podés eliminar tu propio usuario",
  "invalid id": "id inválido",
  "invalid request": "petición inválida",
  "internal error": "error interno",
  "origin not allowed": "origen no permitido",
  "session required": "sesión requerida",
  "admins only": "solo para administradores",
  "wrong username or password": "usuario o contraseña incorrectos",
  "too many attempts, try again in a few minutes": "demasiados intentos, probá de nuevo en unos minutos",
  "current password is incorrect": "la contraseña actual no es correcta",
  "could not change password": "no se pudo cambiar la contraseña",
  "user not found": "usuario no encontrado",
  "username already exists": "el nombre de usuario ya existe",
  "at least one active admin must remain": "debe quedar al menos un admin activo",
  "invalid username: 3 to 32 characters (letters, numbers, . _ -)": "usuario inválido: 3 a 32 caracteres (letras, números, . _ -)",
  "password must be 8 to 72 characters": "la contraseña debe tener entre 8 y 72 caracteres",
  "invalid role: admin or viewer": "rol inválido: admin o viewer",
};

// Server messages that embed a value (disk mount, device name).
const ES_PATTERNS = [
  [/^Disk (.+) almost full$/, "Disco $1 casi lleno"],
  [/^Disk (.+) high$/, "Disco $1 alto"],
  [/^High disk latency on (.+)$/, "Latencia de disco alta en $1"],
];

function t(text, vars) {
  let out = LANG === "es" ? ES[text] ?? text : text;
  if (vars) out = out.replace(/\{(\w+)\}/g, (m, k) => (k in vars ? String(vars[k]) : m));
  return out;
}

// tServer translates a message the backend sent (always English).
function tServer(msg) {
  if (!msg || LANG !== "es") return msg;
  if (msg in ES) return ES[msg];
  for (const [re, es] of ES_PATTERNS) if (re.test(msg)) return msg.replace(re, es);
  return msg;
}

function applyI18n(root = document) {
  root.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.textContent.trim()); });
  // trusted: keys and values come from ES above, never from the API
  root.querySelectorAll("[data-i18n-html]").forEach((el) => { el.innerHTML = t(el.innerHTML.trim()); });
  root.querySelectorAll("[data-i18n-attr]").forEach((el) => {
    for (const attr of el.dataset.i18nAttr.split(",")) {
      if (el.hasAttribute(attr)) el.setAttribute(attr, t(el.getAttribute(attr)));
    }
  });
}

function initI18n() {
  document.documentElement.lang = LANG;
  document.title = t(document.title);
  applyI18n();
  const select = document.getElementById("lang-select");
  if (!select) return;
  select.value = LANG;
  select.addEventListener("change", () => {
    try { localStorage.setItem("lang", select.value); } catch { /* storage blocked */ }
    location.reload(); // every script rebuilds its strings with the new language
  });
}
