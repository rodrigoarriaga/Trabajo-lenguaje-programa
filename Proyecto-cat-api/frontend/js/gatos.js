if (!obtenerToken()) window.location.href = "/login.html";

const inputBuscar = document.getElementById("buscar");
const resultados = document.getElementById("resultados");
const estado = document.getElementById("estado");

let temporizador = null;
let numeroDeBusqueda = 0; 

document.getElementById("salir").addEventListener("click", cerrarSesion);

async function mostrarSaludo() {
  const { ok, datos } = await pedir("/api/auth/me");
  if (ok) document.getElementById("saludo").textContent = "Hola, " + datos.nombre + " ";
}


function resumirDescripcion(markdown) {
  if (!markdown) return "";
  const texto = markdown.replace(/\[([^\]]+)\]\([^)]*\)/g, "$1").replace(/[`*_]/g, "");
  const primeraFrase = texto.split(". ")[0];
  return primeraFrase.length > 150 ? primeraFrase.slice(0, 150) + "..." : primeraFrase + ".";
}

function crearTarjeta(gato) {
  const tarjeta = document.createElement("article");
  tarjeta.className = "tarjeta";

  const img = document.createElement("img");
  img.src = gato.imagen;
  img.alt = "Gato del código HTTP " + gato.codigo;
  img.loading = "lazy";
  tarjeta.appendChild(img);

  const cuerpo = document.createElement("div");
  cuerpo.className = "tarjeta-cuerpo";

  const titulo = document.createElement("h3");
  titulo.textContent = gato.codigo + " " + gato.nombre;
  cuerpo.appendChild(titulo);

  const descripcion = resumirDescripcion(gato.descripcion);
  if (descripcion) {
    const p = document.createElement("p");
    p.textContent = descripcion;
    cuerpo.appendChild(p);
  }

  const enlace = document.createElement("a");
  enlace.href = gato.url;
  enlace.target = "_blank";
  enlace.rel = "noopener";
  enlace.textContent = "Ver en http.cat";
  cuerpo.appendChild(enlace);

  tarjeta.appendChild(cuerpo);
  return tarjeta;
}


async function cargar(url, comoLista, textoSinResultados) {
  const miBusqueda = ++numeroDeBusqueda;
  estado.className = "mensaje";
  estado.textContent = "Cargando...";

  const { ok, status, datos } = await pedir(url);
  if (miBusqueda !== numeroDeBusqueda) return; 

  if (status === 401) return cerrarSesion();
  if (status === 404) {
    resultados.replaceChildren();
    estado.textContent = textoSinResultados;
    return;
  }
  if (!ok) {
    resultados.replaceChildren();
    mostrarMensaje(estado, textoDeError(datos));
    return;
  }

  const gatos = comoLista(datos);
  resultados.replaceChildren(...gatos.map(crearTarjeta));
  estado.textContent = gatos.length ? "" : textoSinResultados;
}

function buscar() {
  const texto = inputBuscar.value.trim();


  if (/^\d{3}$/.test(texto)) {
    cargar("/api/httpcat/codigos/" + texto, (gato) => [gato], "No existe un gato para el código " + texto + " 😿");
    return;
  }

  const url = "/api/httpcat/codigos" + (texto ? "?q=" + encodeURIComponent(texto) : "");
  cargar(url, (lista) => lista, "No encontramos códigos con ese nombre");
}


inputBuscar.addEventListener("input", () => {
  clearTimeout(temporizador);
  temporizador = setTimeout(buscar, 400);
});


document.getElementById("aleatorios").addEventListener("click", () => {
  inputBuscar.value = "";
  cargar("/api/httpcat/aleatorio", (gato) => [gato], "No llegó ningún gato");
});

mostrarSaludo();
buscar();