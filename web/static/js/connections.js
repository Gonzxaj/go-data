// ---------- Conexiones (network monitor) ----------

function netCapabilityLabel(capability) {
  return capability === "conntrack" ? "" : t("limited visibility: TCP only");
}

async function tickNetwork() {
  const capTag = document.getElementById("netmon-capability");

  try {
    const summary = await fetchJSON("/api/network/summary");
    if (!summary.enabled) {
      capTag.hidden = true;
      for (const id of ["nm-active", "nm-unique", "nm-tcp", "nm-udp", "nm-inbound", "nm-outbound"]) {
        document.getElementById(id).textContent = "—";
      }
    } else {
      const label = netCapabilityLabel(summary.capability);
      capTag.hidden = !label;
      capTag.textContent = label;
      document.getElementById("nm-active").textContent = String(summary.active_total);
      document.getElementById("nm-unique").textContent = String(summary.unique_ips);
      document.getElementById("nm-tcp").textContent = String(summary.active_tcp);
      document.getElementById("nm-udp").textContent = String(summary.active_udp);
      document.getElementById("nm-inbound").textContent = String(summary.inbound);
      document.getElementById("nm-outbound").textContent = String(summary.outbound);
      document.getElementById("nm-outbound-card").hidden = !summary.outbound_enabled;
    }
  } catch { /* keep last known values */ }

  // netmon has its own /api/network/history (separate ring buffer/cadence
  // from /api/history), so it needs its own small fetch rather than reusing
  // fetchHistory(), which is hard-wired to /api/history.
  try {
    const qs = new URLSearchParams({ metric: "active_total", points: HISTORY_POINTS });
    const json = await fetchJSON(`/api/network/history?${qs}`);
    const values = (json.points || []).map((p) => p.value);
    const times = (json.points || []).map((p) => p.time);
    netmonChart.render(values, times, "var(--primary)", (v) => t("{n} active", { n: num(v, 0) }));
  } catch { /* leave the chart as-is */ }

  try {
    const conns = await fetchJSON("/api/network/connections");
    const tbody = document.getElementById("netmon-connections-body");
    tbody.replaceChildren();
    const rows = conns.enabled ? conns.connections : [];
    if (!rows.length) {
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = 7;
      td.className = "note";
      td.textContent = conns.enabled ? t("no active connections") : t("unavailable");
      tr.appendChild(td);
      tbody.appendChild(tr);
    } else {
      for (const c of rows) {
        const tr = document.createElement("tr");
        const cells = [c.remote_ip, String(c.remote_port), c.proto.toUpperCase(), String(c.local_port), t(c.direction), c.state, fmtEventTime(c.since)];
        for (const [index, text] of cells.entries()) {
          const td = document.createElement("td");
          td.textContent = text;
          if (index === cells.length - 1) td.title = fmtUTC(new Date(c.since));
          tr.appendChild(td);
        }
        tbody.appendChild(tr);
      }
    }
  } catch {
    const tbody = document.getElementById("netmon-connections-body");
    tbody.replaceChildren();
    const tr = document.createElement("tr");
    const td = document.createElement("td");
    td.colSpan = 7;
    td.className = "note";
    td.textContent = t("unavailable");
    tr.appendChild(td);
    tbody.appendChild(tr);
  }

  try {
    const top = await fetchJSON("/api/network/top?by=ip&n=10");
    setRows(document.getElementById("netmon-top-ips"),
      (top.enabled ? top.items : []).map((i) => ({ label: i.key, value: t(i.count === 1 ? "{n} connection" : "{n} connections", { n: i.count }) })),
      t("no data"));
  } catch {
    setRows(document.getElementById("netmon-top-ips"), [], t("unavailable"));
  }

  try {
    const top = await fetchJSON("/api/network/top?by=port&n=10");
    setRows(document.getElementById("netmon-top-ports"),
      (top.enabled ? top.items : []).map((i) => ({ label: i.key, value: t(i.count === 1 ? "{n} connection" : "{n} connections", { n: i.count }) })),
      t("no data"));
  } catch {
    setRows(document.getElementById("netmon-top-ports"), [], t("unavailable"));
  }

  try {
    const json = await fetchJSON("/api/network/events?n=50");
    const rows = (json.enabled ? json.events : []).map((e) => ({
      label: `${fmtEventTime(e.time)} · ${e.remote_ip} · ${e.proto.toUpperCase()} · :${e.local_port}`,
      value: t(e.direction),
    }));
    setConnRows(document.getElementById("netmon-events-list"), rows, t("no connections recorded yet"));
  } catch {
    setConnRows(document.getElementById("netmon-events-list"), [], t("unavailable"));
  }

  try {
    const json = await fetchJSON("/api/network/ip-history?n=100");
    const rows = (json.enabled ? json.entries : []).map((e) => ({
      label: e.ip,
      value: t("{conns} · since {first} · last {last}", { conns: t(e.connections === 1 ? "{n} connection" : "{n} connections", { n: e.connections }), first: fmtEventTime(e.first_seen), last: fmtEventTime(e.last_seen) }),
    }));
    setRows(document.getElementById("netmon-ip-history"), rows, t("no history yet"));
  } catch {
    setRows(document.getElementById("netmon-ip-history"), [], t("unavailable"));
  }
}
