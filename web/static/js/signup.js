initAuthPages();
redirectIfAuthed();

const alert = bindAlert();
const form = document.getElementById("signup-form");

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  alert.clear();
  const fd = new FormData(form);

  try {
    const data = await api("/auth/signup", {
      method: "POST",
      body: JSON.stringify(
        authRequestBody({
          name: fd.get("name"),
          email: fd.get("email"),
          username: fd.get("username"),
          password: fd.get("password"),
        })
      ),
    });
    completeAuth(data);
  } catch (err) {
    alert.show(err.message, "error");
  }
});
