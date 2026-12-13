import requests
from fastapi import APIRouter, Depends, HTTPException, Query, status

from config import THE_CAT_API_KEY, THE_CAT_API_URL
from schemas import ImagenOut, RazaOut
from security import usuario_actual

# Todas las rutas de este archivo exigen sesión iniciada
router = APIRouter(
    prefix="/api/cats",
    tags=["Gatos (The Cat API)"],
    dependencies=[Depends(usuario_actual)],
)


def pedir_a_cat_api(ruta: str, params: dict | None = None):
    """Hace la petición a The Cat API y traduce los fallos a errores claros."""
    if not THE_CAT_API_KEY:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail="Falta configurar THE_CAT_API_KEY en el archivo .env",
        )
    try:
        respuesta = requests.get(
            f"{THE_CAT_API_URL}{ruta}",
            params=params,
            headers={"x-api-key": THE_CAT_API_KEY},
            timeout=10,
        )
        respuesta.raise_for_status()
        return respuesta.json()
    except requests.Timeout:
        raise HTTPException(status.HTTP_504_GATEWAY_TIMEOUT, "The Cat API tardó demasiado en responder")
    except requests.RequestException:
        raise HTTPException(status.HTTP_502_BAD_GATEWAY, "No se pudo obtener información de The Cat API")


def formatear_raza(raza: dict) -> dict:
    """Nos quedamos solo con los campos que usa nuestro frontend."""
    imagen = (raza.get("image") or {}).get("url")
    if not imagen and raza.get("reference_image_id"):
        imagen = f"https://cdn2.thecatapi.com/images/{raza['reference_image_id']}.jpg"
    return {
        "id": raza.get("id"),
        "nombre": raza.get("name"),
        "origen": raza.get("origin"),
        "temperamento": raza.get("temperament"),
        "descripcion": raza.get("description"),
        "esperanza_vida": raza.get("life_span"),
        "imagen": imagen,
    }


@router.get("/razas", response_model=list[RazaOut])
def buscar_razas(
    q: str | None = Query(None, max_length=50, description="Texto a buscar en el nombre de la raza"),
    limite: int = Query(12, ge=1, le=30),
):
    """Sin `q` devuelve las primeras razas; con `q` filtra por nombre."""
    if q and q.strip():
        razas = pedir_a_cat_api("/breeds/search", {"q": q.strip()})[:limite]
    else:
        razas = pedir_a_cat_api("/breeds", {"limit": limite, "page": 0})
    return [formatear_raza(r) for r in razas]


@router.get("/aleatorios", response_model=list[ImagenOut])
def gatos_aleatorios(cantidad: int = Query(6, ge=1, le=10)):
    imagenes = pedir_a_cat_api("/images/search", {"limit": cantidad})
    return [{"id": img["id"], "url": img["url"]} for img in imagenes]
