import hashlib
import hmac
import secrets
from datetime import datetime, timedelta, timezone

import jwt
from fastapi import Depends, HTTPException, status
from fastapi.security import HTTPAuthorizationCredentials, HTTPBearer

from config import SECRET_KEY
from database import buscar_usuario_por_id

ALGORITMO = "HS256"
MINUTOS_DE_SESION = 60
ITERACIONES = 200_000

# Lee el header "Authorization: Bearer <token>"
esquema_bearer = HTTPBearer(auto_error=False)


def hashear_password(password: str) -> str:
    """Nunca se guarda la contraseña real, solo un hash con sal."""
    sal = secrets.token_hex(16)
    hash_bytes = hashlib.pbkdf2_hmac(
        "sha256", password.encode(), bytes.fromhex(sal), ITERACIONES
    )
    return f"{sal}${hash_bytes.hex()}"


def verificar_password(password: str, guardado: str) -> bool:
    sal, hash_guardado = guardado.split("$")
    hash_nuevo = hashlib.pbkdf2_hmac(
        "sha256", password.encode(), bytes.fromhex(sal), ITERACIONES
    )
    return hmac.compare_digest(hash_nuevo.hex(), hash_guardado)


def crear_token(usuario_id: int) -> str:
    expira = datetime.now(timezone.utc) + timedelta(minutes=MINUTOS_DE_SESION)
    datos = {"sub": str(usuario_id), "exp": expira}
    return jwt.encode(datos, SECRET_KEY, algorithm=ALGORITMO)


def usuario_actual(credenciales: HTTPAuthorizationCredentials = Depends(esquema_bearer)):
    """Dependencia: se usa en las rutas que requieren haber iniciado sesión."""
    error = HTTPException(
        status_code=status.HTTP_401_UNAUTHORIZED,
        detail="Sesión no válida o expirada. Inicia sesión de nuevo.",
    )
    if credenciales is None:
        raise error
    try:
        datos = jwt.decode(credenciales.credentials, SECRET_KEY, algorithms=[ALGORITMO])
        usuario = buscar_usuario_por_id(int(datos["sub"]))
    except (jwt.PyJWTError, KeyError, ValueError):
        raise error
    if usuario is None:
        raise error
    return dict(usuario)
