import os
from dotenv import load_dotenv

load_dotenv()

SECRET_KEY = os.getenv("SECRET_KEY", "clave-solo-para-desarrollo")

THE_CAT_API_KEY = os.getenv("THE_CAT_API_KEY", "")
THE_CAT_API_URL = "https://api.thecatapi.com/v1"
