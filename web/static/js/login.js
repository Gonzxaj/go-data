// Si ya hay sesión (o el login por sesión no está activo), ir directo al panel.
fetch("/api/auth/me").then((r) => { if (r.ok) location.replace("/"); }).catch(() => {});

initI18n();
addPasswordToggles();

const form = document.getElementById("form");
const errorEl = document.getElementById("error");
const submit = document.getElementById("submit");

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  errorEl.textContent = "";
  submit.disabled = true;
  try {
    const res = await fetch("/api/auth/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username: form.username.value.trim(), password: form.password.value }),
    });
    if (res.ok) {
      location.replace("/");
      return;
    }
    const json = await res.json().catch(() => ({}));
    errorEl.textContent = tServer(json.error) || t("could not sign in");
    form.password.value = "";
    form.password.focus();
  } catch {
    errorEl.textContent = t("could not connect to the server");
  } finally {
    submit.disabled = false;
  }
});
