# 🧩 Pokedex Microservice (Go + MongoDB + Hexagonal Architecture)

Este proyecto es un **microservicio REST** desarrollado en **Go**, que obtiene información de [PokeAPI](https://pokeapi.co/) y la persiste en **MongoDB**.  
Está diseñado con **arquitectura hexagonal (Ports & Adapters)** para mantener una alta separación de responsabilidades y facilidad de mantenimiento.

---

## 🚀 Endpoints principales

| Método | Endpoint | Descripción |
|--------|-----------|-------------|
| `GET` | `/api/v1/pokemons/:index` | Obtiene información de un Pokémon desde PokeAPI (por índice) y lo guarda en MongoDB. |
| `GET` | `/api/v1/pokemons` | Lista todos los Pokémon almacenados en la base de datos. |

Ejemplo de uso:
```bash
curl http://localhost:8080/api/v1/pokemons/1
curl http://localhost:8080/api/v1/pokemons

pokemon-test/
├── cmd/
│   └── api/
│       └── main.go               # Punto de entrada del microservicio
├── internal/
│   ├── domain/
│   │   ├── model/                # Entidades del dominio (Pokemon, Game)
│   │   └── repository/           # Interfaces (ports) de persistencia
│   ├── application/
│   │   └── pokemon_service.go    # Casos de uso del dominio
│   └── infrastructure/
│       ├── api/                  # Handlers HTTP (Fiber)
│       ├── persistence/          # Adaptador MongoDB
│       ├── client/               # Cliente externo PokeAPI
│       └── config/               # Configuración de entorno
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

```bash

git clone https://github.com/iLeoMonsalve/test-sabe.git

cd test-sabe

INSTALACION DE DEPENDENCIAS:

- go mod tidy

LEVANTAR EL PROYECTO:

- docker compose up --build

EJECUCIÓN DE TEST:

- go test ./... -v


VERIFICACIÓN DE PERSISTENCIA: 

- docker exec -it mongo mongosh
- use pokedex
- db.pokemons.find().pretty()

```

