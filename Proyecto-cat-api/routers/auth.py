from fastapi import APIRouter, Depends, HTTPException, status

from database import buscar_usuario_por_correo, crear_usuario
from schemas import LoginIn, RegistroIn, TokenOut, UsuarioOut
from security import crear_token, hashear_password, usuario_actual, verificar_password

router = APIRouter(prefix="/api/auth", tags=["Autenticación"])


@router.post("/registro", response_model=UsuarioOut, status_code=status.HTTP_201_CREATED)
def registrar(datos: RegistroIn):
    # Las contraseñas iguales, el formato del correo, etc. ya los validó RegistroIn
    correo = datos.correo.lower()

    if buscar_usuario_por_correo(correo):
        raise HTTPException(
            status_code=status.HTTP_409_CONFLICT,
            detail="Ya existe una cuenta con ese correo",
        )

    usuario_id = crear_usuario(
        nombre=datos.nombre,
        apellido=datos.apellido,
        correo=correo,
        password_hash=hashear_password(datos.password),
    )
    return {
        "id": usuario_id,
        "nombre": datos.nombre,
        "apellido": datos.apellido,
        "correo": correo,
    }


@router.post("/login", response_model=TokenOut)
def iniciar_sesion(datos: LoginIn):
    usuario = buscar_usuario_por_correo(datos.correo.lower())

    # El mismo mensaje para "no existe" y "contraseña mala": no revelamos cuál falló
    if usuario is None or not verificar_password(datos.password, usuario["password_hash"]):
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Correo o contraseña incorrectos",
        )

    return {
        "access_token": crear_token(usuario["id"]),
        "token_type": "bearer",
        "usuario": dict(usuario),
    }


@router.get("/me", response_model=UsuarioOut)
def mi_perfil(usuario: dict = Depends(usuario_actual)):
    return usuario
