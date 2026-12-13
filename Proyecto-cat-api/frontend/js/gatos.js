// Esta página es solo para usuarios con sesión iniciada
if (!obtenerToken()) window.location.href = "/login.html";

const inputBuscar = document.getElementById("buscar");
const resultados = document.getElementById("resultados");
const estado = document.getElementById("estado");

let temporizador = null;
let numeroDeBusqueda = 0; // para ignorar respuestas viejas que llegan tarde

document.getElementById("salir").addEventListener("click", cerrarSesion);

async function mostrarSaludo() {
  const { ok, datos } = await pedir("/api/auth/me");
  if (ok) document.getElementById("saludo").textContent = "Hola, " + datos.nombre + " ";
}

function crearTarjetaRaza(raza) {
  const tarjeta = document.createElement("article");
  tarjeta.className = "tarjeta";

  if (raza.imagen) {
    const img = document.createElement("img");
    img.src = raza.imagen;
    img.alt = "Gato de raza " + raza.nombre;
    img.loading = "lazy";
    tarjeta.appendChild(img);
  }

  const cuerpo = document.createElement("div");
  cuerpo.className = "tarjeta-cuerpo";

  const titulo = document.createElement("h3");
  titulo.textContent = raza.nombre;
  cuerpo.appendChild(titulo);

  const detalles = [
    ["Origen", raza.origen],
    ["Temperamento", raza.temperamento],
    ["Vida", raza.esperanza_vida ? raza.esperanza_vida + " años" : null],
  ];
  for (const [nombre, valor] of detalles) {
    if (!valor) continue;
    const p = document.createElement("p");
    const negrita = document.createElement("strong");
    negrita.textContent = nombre + ": ";
    p.appendChild(negrita);
    p.appendChild(document.createTextNode(valor));
    cuerpo.appendChild(p);
  }

  tarjeta.appendChild(cuerpo);
  return tarjeta;
}

function crearTarjetaImagen(imagen) {
  const tarjeta = document.createElement("article");
  tarjeta.className = "tarjeta";
  const img = document.createElement("img");
  img.src = imagen.url;
  img.alt = "Gato aleatorio";
  img.loading = "lazy";
  tarjeta.appendChild(img);
  return tarjeta;
}

async function cargar(url, crearTarjeta, textoSinResultados) {
  const miBusqueda = ++numeroDeBusqueda;
  estado.className = "mensaje";
  estado.textContent = "Cargando...";

  const { ok, status, datos } = await pedir(url);
  if (miBusqueda !== numeroDeBusqueda) return; // llegó una búsqueda más nueva

  if (status === 401) return cerrarSesion();
  if (!ok) {
    resultados.replaceChildren();
    mostrarMensaje(estado, textoDeError(datos));
    return;
  }

  resultados.replaceChildren(...datos.map(crearTarjeta));
  estado.textContent = datos.length ? "" : textoSinResultados;
}

function buscarRazas() {
  const texto = inputBuscar.value.trim();
  const url = "/api/cats/razas?limite=12" + (texto ? "&q=" + encodeURIComponent(texto) : "");
  cargar(url, crearTarjetaRaza, "No encontramos razas con ese nombre 😿");
}

// Búsqueda en tiempo real: espera 400 ms después de la última tecla
inputBuscar.addEventListener("input", () => {
  clearTimeout(temporizador);
  temporizador = setTimeout(buscarRazas, 400);
});

document.getElementById("aleatorios").addEventListener("click", () => {
  inputBuscar.value = "";
  cargar("/api/cats/aleatorios?cantidad=6", crearTarjetaImagen, "No llegaron gatos 😿");
});

mostrarSaludo();
buscarRazas();
