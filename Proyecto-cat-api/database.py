import sqlite3
from pathlib import Path

DB_PATH = Path(__file__).parent / "usuarios.db"


def get_connection():
    conn = sqlite3.connect(DB_PATH)
    conn.row_factory = sqlite3.Row  
    return conn


def crear_tablas():
    conn = get_connection()
    try:
        conn.execute(
            """
            CREATE TABLE IF NOT EXISTS usuarios (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                nombre TEXT NOT NULL,
                apellido TEXT NOT NULL,
                correo TEXT NOT NULL UNIQUE,
                password_hash TEXT NOT NULL
            )
            """
        )
        conn.commit()
    finally:
        conn.close()


def buscar_usuario_por_correo(correo: str):
    conn = get_connection()
    try:
        return conn.execute(
            "SELECT * FROM usuarios WHERE correo = ?", (correo,)
        ).fetchone()
    finally:
        conn.close()


def buscar_usuario_por_id(usuario_id: int):
    conn = get_connection()
    try:
        return conn.execute(
            "SELECT * FROM usuarios WHERE id = ?", (usuario_id,)
        ).fetchone()
    finally:
        conn.close()


def crear_usuario(nombre: str, apellido: str, correo: str, password_hash: str) -> int:
    conn = get_connection()
    try:
        cursor = conn.execute(
            "INSERT INTO usuarios (nombre, apellido, correo, password_hash) VALUES (?, ?, ?, ?)",
            (nombre, apellido, correo, password_hash),
        )
        conn.commit()
        return cursor.lastrowid
    finally:
        conn.close()
