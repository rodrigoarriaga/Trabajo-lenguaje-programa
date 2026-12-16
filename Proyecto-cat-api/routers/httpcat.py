import random
from concurrent.futures import ThreadPoolExecutor

import requests
from fastapi import APIRouter, Depends, HTTPException, Path, Query, status

from schemas import CodigoHttpOut
from security import usuario_actual

HTTP_CAT_URL = "https://http.cat"

router = APIRouter(
    prefix="/api/httpcat",
    tags=["HTTP Cat"],
    dependencies=[Depends(usuario_actual)],
)


CODIGOS_CONOCIDOS = [
    100, 101, 102, 103,
    200, 201, 202, 203, 204, 205, 206, 207, 208, 226,
    300, 301, 302, 303, 304, 305, 307, 308,
    400, 401, 402, 403, 404, 405, 406, 407, 408, 409, 410, 411, 412, 413,
    414, 415, 416, 417, 418, 421, 422, 423, 424, 425, 426, 428, 429, 431, 451,
    500, 501, 502, 503, 504, 505, 506, 507, 508, 510, 511,
]

POPULARES = [200, 201, 204, 301, 400, 401, 403, 404, 418, 500, 502, 503]

catalogo: dict[int, dict] = {}
sin_gato: set[int] = set()


def formatear(datos: dict, codigo: int) -> dict:
    """Nos quedamos solo con los campos que usa nuestro frontend."""
    return {
        "codigo": datos.get("status", codigo),
        "nombre": datos.get("name", str(codigo)),
        "descripcion": datos.get("description"),
        "imagen": datos.get("image") or f"{HTTP_CAT_URL}/{codigo}",
        "url": datos.get("url") or f"{HTTP_CAT_URL}/status/{codigo}",
    }


def consultar_codigo(codigo: int) -> dict | None:
    """Le pide a http.cat los datos de un código. Devuelve None si no tiene gato para ese código."""
    try:
        respuesta = requests.get(f"{HTTP_CAT_URL}/{codigo}.json", timeout=8)
    except requests.Timeout:
        raise HTTPException(status.HTTP_504_GATEWAY_TIMEOUT, "http.cat tardó demasiado en responder")
    except requests.RequestException:
        raise HTTPException(status.HTTP_502_BAD_GATEWAY, "No se pudo conectar con http.cat")

    if respuesta.status_code == 404:
        return None
    if not respuesta.ok:
        raise HTTPException(status.HTTP_502_BAD_GATEWAY, f"http.cat respondió con error {respuesta.status_code}")

    try:
        return formatear(respuesta.json(), codigo)
    except ValueError:
        raise HTTPException(status.HTTP_502_BAD_GATEWAY, "http.cat devolvió una respuesta que no se pudo leer")


def _intentar(codigo: int):
    """Igual que consultar_codigo, pero sin lanzar error: sirve para cargar muchos códigos a la vez."""
    try:
        return codigo, consultar_codigo(codigo), True
    except HTTPException:
        return codigo, None, False


def cargar_catalogo():
    """Consulta (una sola vez) los códigos conocidos y los guarda en memoria."""
    pendientes = [c for c in CODIGOS_CONOCIDOS if c not in catalogo and c not in sin_gato]
    if pendientes:
        with ThreadPoolExecutor(max_workers=10) as pool:
            resultados = list(pool.map(_intentar, pendientes))
        for codigo, gato, respondio in resultados:
            if gato:
                catalogo[codigo] = gato
            elif respondio:
                sin_gato.add(codigo)  # http.cat dijo que no existe, no insistimos

    if not catalogo:
        raise HTTPException(status.HTTP_502_BAD_GATEWAY, "No se pudo cargar la lista de http.cat")


@router.get("/codigos", response_model=list[CodigoHttpOut])
def buscar_codigos(
    q: str | None = Query(None, max_length=40, description="Código (404, 40...) o parte del nombre (not found)"),
    limite: int = Query(12, ge=1, le=60),
):
    """Sin `q` devuelve los códigos más comunes; con `q` filtra por código o por nombre."""
    cargar_catalogo()
    texto = (q or "").strip().lower()

    if not texto:
        gatos = [catalogo[c] for c in POPULARES if c in catalogo]
    elif texto.isdigit():
        gatos = [catalogo[c] for c in sorted(catalogo) if str(c).startswith(texto)]
    else:
        gatos = [catalogo[c] for c in sorted(catalogo) if texto in catalogo[c]["nombre"].lower()]

    return gatos[:limite]


@router.get("/codigos/{codigo}", response_model=CodigoHttpOut)
def ver_codigo(codigo: int = Path(ge=100, le=599)):
    """Consulta directamente a http.cat un código concreto."""
    gato = catalogo.get(codigo) or consultar_codigo(codigo)
    if gato is None:
        raise HTTPException(status.HTTP_404_NOT_FOUND, f"http.cat no tiene un gato para el código {codigo}")
    catalogo[codigo] = gato
    return gato


@router.get("/aleatorio", response_model=CodigoHttpOut)
def gato_aleatorio():
    cargar_catalogo()
    return random.choice(list(catalogo.values()))