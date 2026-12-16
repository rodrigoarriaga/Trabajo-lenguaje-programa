from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI
from fastapi.staticfiles import StaticFiles

from database import crear_tablas
from routers import auth, httpcat


@asynccontextmanager
async def lifespan(app: FastAPI):
    crear_tablas()
    yield


app = FastAPI(
    title="Gatos API",
    description="Registro, login y consulta de The Cat API",
    version="1.0.0",
    lifespan=lifespan,
)

app.include_router(auth.router)
app.include_router(httpcat.router)


@app.get("/api/salud", tags=["General"])
def salud():
    return {"estado": "OK"}


FRONTEND = Path(__file__).parent / "frontend"
app.mount("/", StaticFiles(directory=FRONTEND, html=True), name="frontend")
