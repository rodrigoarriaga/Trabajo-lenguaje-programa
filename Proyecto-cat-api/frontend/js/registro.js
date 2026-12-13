const form = document.getElementById("form-registro");
const mensaje = document.getElementById("mensaje");
const boton = document.getElementById("boton");

form.addEventListener("submit", async (evento) => {
  evento.preventDefault();

  const datosForm = {
    nombre: document.getElementById("nombre").value.trim(),
    apellido: document.getElementById("apellido").value.trim(),
    correo: document.getElementById("correo").value.trim(),
    password: document.getElementById("password").value,
    confirmar_password: document.getElementById("confirmar").value,
  };

  // Validación rápida en el navegador (el backend vuelve a validar todo)
  if (Object.values(datosForm).some((valor) => !valor)) {
    mostrarMensaje(mensaje, "Completa todos los campos");
    return;
  }
  if (datosForm.password !== datosForm.confirmar_password) {
    mostrarMensaje(mensaje, "Las contraseñas no coinciden");
    return;
  }

  boton.disabled = true;
  const { ok, datos } = await pedir("/api/auth/registro", {
    method: "POST",
    body: JSON.stringify(datosForm),
  });
  boton.disabled = false;

  if (!ok) {
    mostrarMensaje(mensaje, textoDeError(datos));
    return;
  }

  mostrarMensaje(mensaje, "¡Cuenta creada! Te llevamos al inicio de sesión...", true);
  setTimeout(() => (window.location.href = "/login.html"), 1500);
});
