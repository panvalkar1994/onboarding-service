if (!requireAuth()) {
  /* redirected to /login */
} else {
  async function loadProfile() {
    const data = await api("/profile");
    const user = data.user;

    document.getElementById("profile-name").textContent = user.name;
    document.getElementById("profile-meta").textContent = `@${user.username} · ${user.email}`;

    const rolesEl = document.getElementById("roles-list");
    rolesEl.innerHTML = "";
    (data.roles || []).forEach((role) => {
      const chip = document.createElement("span");
      chip.className = "chip";
      chip.textContent = role.name;
      rolesEl.appendChild(chip);
    });

    const permsEl = document.getElementById("perms-list");
    permsEl.innerHTML = "";
    (data.permissions || []).forEach((perm) => {
      const chip = document.createElement("span");
      chip.className = "chip chip--perm";
      chip.textContent = `${perm.entity}:${perm.action}`;
      permsEl.appendChild(chip);
    });
  }

  document.getElementById("logout-btn").addEventListener("click", async () => {
    try {
      await api("/auth/logout", { method: "POST" });
    } catch {
      /* ignore */
    }
    clearToken();
    window.location.href = "/login";
  });

  loadProfile().catch(() => {
    clearToken();
    window.location.href = "/login";
  });
}
