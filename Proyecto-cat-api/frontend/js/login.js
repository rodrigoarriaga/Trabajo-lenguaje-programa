// Si ya hay sesión, no tiene sentido ver el login
if (obtenerToken()) window.location.href = "/gatos.html";

const form = document.getElementById("form-login");
const mensaje = document.getElementById("mensaje");
const boton = document.getElementById("boton");

form.addEventListener("submit", async (evento) => {
  evento.preventDefault();

  const correo = document.getElementById("correo").value.trim();
  const password = document.getElementById("password").value;

  if (!correo || !password) {
    mostrarMensaje(mensaje, "Escribe tu correo y tu contraseña");
    return;
  }

  boton.disabled = true;
  const { ok, datos } = await pedir("/api/auth/login", {
    method: "POST",
    body: JSON.stringify({ correo, password }),
  });
  boton.disabled = false;

  if (!ok) {
    mostrarMensaje(mensaje, textoDeError(datos));
    return;
  }

  guardarSesion(datos.access_token, datos.usuario);
  window.location.href = "/gatos.html";
});
