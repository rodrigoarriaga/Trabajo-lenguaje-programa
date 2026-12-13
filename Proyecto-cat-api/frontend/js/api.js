// Funciones compartidas por todas las páginas

const CLAVE_TOKEN = "token";
const CLAVE_USUARIO = "usuario";

function guardarSesion(token, usuario) {
  localStorage.setItem(CLAVE_TOKEN, token);
  localStorage.setItem(CLAVE_USUARIO, JSON.stringify(usuario));
}

function obtenerToken() {
  return localStorage.getItem(CLAVE_TOKEN);
}

function cerrarSesion() {
  localStorage.removeItem(CLAVE_TOKEN);
  localStorage.removeItem(CLAVE_USUARIO);
  window.location.href = "/login.html";
}

// Hace un fetch al backend. Si hay sesión, manda el token en el header.
async function pedir(url, opciones = {}) {
  const headers = { "Content-Type": "application/json", ...(opciones.headers || {}) };
  const token = obtenerToken();
  if (token) headers["Authorization"] = "Bearer " + token;

  const respuesta = await fetch(url, { ...opciones, headers });
  let datos = null;
  try {
    datos = await respuesta.json();
  } catch (e) {
    // la respuesta no traía JSON
  }
  return { ok: respuesta.ok, status: respuesta.status, datos };
}

const ETIQUETAS = {
  nombre: "El nombre",
  apellido: "El apellido",
  correo: "El correo",
  password: "La contraseña",
  confirmar_password: "La confirmación",
};

// Convierte los errores de FastAPI en un texto en español para mostrar
function textoDeError(datos) {
  if (!datos || !datos.detail) return "Ocurrió un error inesperado";
  if (typeof datos.detail === "string") return datos.detail;

  const mensajes = datos.detail.map((e) => {
    const campo = e.loc[e.loc.length - 1];
    const etiqueta = ETIQUETAS[campo] || "El dato";
    if (campo === "correo" && e.type !== "missing") return "El correo no es válido";
    if (e.type === "missing") return etiqueta + " es obligatorio";
    if (e.type === "string_too_short") return etiqueta + " es demasiado corto";
    if (e.type === "string_too_long") return etiqueta + " es demasiado largo";
    return e.msg.replace("Value error, ", "");
  });
  return [...new Set(mensajes)].join(". ");
}

function mostrarMensaje(elemento, texto, esExito = false) {
  elemento.textContent = texto;
  elemento.className = "mensaje " + (esExito ? "ok" : "error");
}
