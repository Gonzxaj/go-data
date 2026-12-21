// ---------- Seguridad ----------

const SSH_ACTION_LABEL = {
  accepted: "✔ login accepted",
  failed: "✖ wrong password",
  invalid_user: "✖ invalid user",
  closed: "◦ connection closed",
};

async function tickSSH() {
  const icon = document.getElementById("ssh-status-icon");
  const title = document.getElementById("ssh-status-title");
  const note = document.getElementById("ssh-status-note");
  try {
    const json = await fetchJSON("/api/security/ssh");
    if (!json.enabled) {
      icon.style.color = "var(--muted)";
      title.textContent = t("SSH watch disabled");
      note.textContent = t("enable ssh_watch_enabled in config.json");
      setConnRows(document.getElementById("ssh-list"), [], t("disabled (enable ssh_watch_enabled in config.json)"));
      return;
    }
    const events = json.events || [];
    if (!events.length) {
      icon.style.color = "";
      title.textContent = t("No suspicious attempts");
      note.textContent = t("Latest recorded connections");
    } else {
      icon.style.color = "var(--warning)";
      title.textContent = t(events.length === 1 ? "{n} attempt recorded" : "{n} attempts recorded", { n: events.length });
      note.textContent = t("see the details on the right");
    }
    const rows = events.map((e) => ({ label: `${fmtEventTime(e.time)} · ${e.ip}${e.user ? " · " + e.user : ""}`, value: SSH_ACTION_LABEL[e.action] ? t(SSH_ACTION_LABEL[e.action]) : e.action }));
    setConnRows(document.getElementById("ssh-list"), rows, t("no attempts recorded yet"));
  } catch {
    icon.style.color = "var(--muted)";
    title.textContent = t("Unavailable");
    note.textContent = t("could not query SSH status");
    setConnRows(document.getElementById("ssh-list"), [], t("unavailable"));
  }
}

async function tickConnections() {
  try {
    const json = await fetchJSON("/api/security/connections");
    if (!json.enabled) {
      setConnRows(document.getElementById("conn-list"), [], t("disabled (enable conn_watch_enabled and conn_watch_ports in config.json)"));
      return;
    }
    const rows = (json.events || []).map((e) => ({ label: `${fmtEventTime(e.time)} · ${t("port {port}", { port: e.local_port })}`, value: e.ip }));
    setConnRows(document.getElementById("conn-list"), rows, t("no connections recorded yet"));
  } catch {
    setConnRows(document.getElementById("conn-list"), [], t("unavailable"));
  }
}
