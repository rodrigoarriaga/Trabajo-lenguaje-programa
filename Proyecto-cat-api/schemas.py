from pydantic import BaseModel, EmailStr, Field, field_validator, model_validator


class RegistroIn(BaseModel):
    nombre: str = Field(min_length=2, max_length=50)
    apellido: str = Field(min_length=2, max_length=50)
    correo: EmailStr
    password: str = Field(min_length=8, max_length=64)
    confirmar_password: str

    @field_validator("nombre", "apellido")
    @classmethod
    def limpiar_texto(cls, valor: str) -> str:
        valor = valor.strip()
        if len(valor) < 2:
            raise ValueError("Debe tener al menos 2 caracteres")
        return valor

    @field_validator("password")
    @classmethod
    def password_segura(cls, valor: str) -> str:
        if not any(c.isalpha() for c in valor) or not any(c.isdigit() for c in valor):
            raise ValueError("La contraseña debe tener al menos una letra y un número")
        
        if not any(not c.isalnum() and not c.isspace() for c in valor):
            raise ValueError("La contraseña debe tener al menos un carácter especial")
        return valor

    @model_validator(mode="after")
    def passwords_iguales(self):
        if self.password != self.confirmar_password:
            raise ValueError("Las contraseñas no coinciden")
        return self


class LoginIn(BaseModel):
    correo: EmailStr
    password: str


class UsuarioOut(BaseModel):
    id: int
    nombre: str
    apellido: str
    correo: str


class TokenOut(BaseModel):
    access_token: str
    token_type: str = "bearer"
    usuario: UsuarioOut


class RazaOut(BaseModel):
    id: str | None = None
    nombre: str | None = None
    origen: str | None = None
    temperamento: str | None = None
    descripcion: str | None = None
    esperanza_vida: str | None = None
    imagen: str | None = None


class ImagenOut(BaseModel):
    id: str
    url: str
