# Gatos API: registro, login y The Cat API

Aplicación web con backend en **FastAPI** y frontend en HTML/CSS/JS puro.
El usuario se registra, inicia sesión y consulta razas de gatos desde
[The Cat API](https://thecatapi.com/) con un buscador en tiempo real.

## Estructura

```
Proyecto-cat-api/
├── main.py            # crea la app, registra las rutas y sirve el frontend
├── config.py          # variables de entorno (.env)
├── database.py        # SQLite: tabla usuarios y consultas
├── schemas.py         # modelos Pydantic: validaciones de entrada y salida
├── security.py        # hash de contraseñas y tokens JWT
├── routers/
│   ├── auth.py        # registro, login y perfil
│   └── cats.py        # consumo de The Cat API (protegido)
└── frontend/          # login.html, registro.html, gatos.html, css/ y js/
```

## Cómo ejecutarlo

1. Crear y activar el entorno virtual:

   ```
   python -m venv venv
   venv\Scripts\activate        (Windows)
   source venv/bin/activate     (Mac/Linux)
   ```

2. Instalar dependencias:

   ```
   python -m pip install -r requirements.txt
   ```

3. Crear el archivo `.env` a partir de `.env.example` y pegar tu API key de
   [thecatapi.com/signup](https://thecatapi.com/signup).

4. Levantar el servidor:

   ```
   uvicorn main:app --reload
   ```

5. Abrir en el navegador:
   - Aplicación: http://127.0.0.1:8000
   - Documentación interactiva: http://127.0.0.1:8000/docs

## Endpoints

| Método | Ruta | Protegida | Qué hace |
|--------|------|-----------|----------|
| POST | `/api/auth/registro` | No | Crea una cuenta. Valida campos, contraseñas iguales y correo no repetido (409) |
| POST | `/api/auth/login` | No | Valida credenciales y devuelve un token JWT (401 si son incorrectas) |
| GET | `/api/auth/me` | Sí | Devuelve los datos del usuario con sesión |
| GET | `/api/cats/razas?q=` | Sí | Lista razas o busca por nombre en The Cat API |
| GET | `/api/cats/aleatorios?cantidad=` | Sí | Imágenes aleatorias de gatos |
| GET | `/api/salud` | No | Comprueba que el servidor está vivo |

Las rutas protegidas necesitan el header `Authorization: Bearer <token>`.

## Validaciones del registro

- Nombre y apellido: entre 2 y 50 caracteres.
- Correo con formato válido y sin duplicados (se guarda en minúsculas).
- Contraseña de 8 a 64 caracteres, con al menos una letra y un número.
- La confirmación debe coincidir con la contraseña.
- Las contraseñas se guardan con hash y sal, nunca en texto plano.
