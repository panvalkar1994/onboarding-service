initAuthPages();
redirectIfAuthed();

const alert = bindAlert();
const form = document.getElementById("login-form");

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  alert.clear();
  const fd = new FormData(form);

  try {
    const data = await api("/auth/login", {
      method: "POST",
      body: JSON.stringify(
        authRequestBody({
          email: fd.get("email"),
          password: fd.get("password"),
        })
      ),
    });
    completeAuth(data);
  } catch (err) {
    alert.show(err.message, "error");
  }
});
