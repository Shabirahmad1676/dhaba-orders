import os
from fastapi import FastAPI

VERSION = os.getenv("APP_VERSION", "dev")
app = FastAPI(title="Dhaba Menu API", version=VERSION)

MENU = [
    {"id": 1, "name": "Chicken Karahi", "price_pkr": 1200},
    {"id": 2, "name": "Mutton Shinwari", "price_pkr": 2200},
    {"id": 3, "name": "Garlic Naan", "price_pkr": 80},
]


@app.get("/health")
def health():
    return {"status": "ok", "service": "menu-api", "version": VERSION}


@app.get("/api/menu")
def get_menu():
    return {"version": VERSION, "items": MENU}

# build v1 for ecr
