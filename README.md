# LootChaser

---

## DIM0547 - Desenvolvimento de Sistema Web II 

### Integrante:
- Nathalia Emmily Floripes Castro

--- 

#### Links do Projeto:

**Aplicação no Ar (Render):** https://lootchaser-api.onrender.com

**Health Check (no ar):** https://lootchaser-api.onrender.com/q/health

**Documentação OpenAPI / Swagger UI (no ar):** https://lootchaser-api.onrender.com/swagger-ui

**Especificação OpenAPI JSON (no ar):** https://lootchaser-api.onrender.com/openapi

**Quadro de Tarefas:** https://github.com/users/nattuts/projects/4/views/1

##### Links dos vídeos:

**Link do vídeo de apresentação da Sprint 0:** https://drive.google.com/file/d/1wwuN3v3l-nUeI2TKSIc_V_oUfzbYBD62/view?usp=sharing

**Link do vídeo de apresentação da Sprint 1:** https://drive.google.com/file/d/1sS4BBlq8uOXVBBniNyji-lttR34yZeCw/view?usp=sharing

**Link do vídeo de apresentação da Sprint 2:** https://drive.google.com/file/d/13fo0XmXhaz5YLJyNawPm0GY3-j7JoJVH/view?usp=sharing

**ADR 002 - Coletor Go:** [002-servico-coletor-go.md](./docs/decisoes/002-servico-coletor-go.md)

**ADR 003 - Implantação em Nuvem:** [003-implantacao-nuvem.md](./docs/decisoes/003-implantacao-nuvem.md)

**Proposta:** [proposta.md](./docs/proposta.md)

**Licença:** [MIT](./LICENSE)

---

#### O que é? 
Sistema web para catalogação e monitoramento de preços e promoções de jogos digitais para PC. A solução é composta por uma **API REST principal em Java 21 com Quarkus**, integrada via **gRPC** a um **microsserviço coletor em Go**, encarregado de buscar ofertas externas na Steam, normalizar dados e deduplicar resultados de forma concorrente. Na nuvem, a API opera com (`DEGRADED_OR_EMPTY`), mantendo o catálogo disponível mesmo quando o coletor Go não está ativo.

---

#### Pré-requisitos

* **Docker** e **Docker Compose**
* *(Opcional)* **Java 21**, **Maven** e **Go 1.23+** 

#### Como rodar

1. Clone o repositório e configure as variáveis de ambiente:
```bash
git clone [https://github.com/nattuts/LootChaser.git](https://github.com/nattuts/LootChaser.git)
cd LootChaser
cp .env.example .env
```
2. Suba o banco PostgreSQL, o coletor Go e a API Quarkus:
```bash
docker compose up --build -d
```

3. Confirme que os 3 serviços estão `healthy`:
```bash
docker compose ps
```

##### Variáveis de ambiente (`.env`)

| Variável | Descrição | Valor padrão (`.env.example`) |
| :--- | :--- | :--- |
| `POSTGRES_DB` | Nome do banco PostgreSQL | `lootchaser` |
| `POSTGRES_USER` | Usuário do banco | `postgres` |
| `POSTGRES_PASSWORD` | Senha do banco | `postgres` |
| `DB_URL` | URL JDBC da API Quarkus | `jdbc:postgresql://postgres:5432/lootchaser` |
| `DB_USER` | Usuário JDBC da API | `postgres` |
| `DB_PASSWORD` | Senha JDBC da API | `postgres` |
| `COLLECTOR_HOST` | Host do serviço gRPC coletor | `collector` |
| `COLLECTOR_PORT` | Porta do serviço gRPC coletor | `9090` |
| `GRPC_PORT` | Porta interna do servidor Go | `9090` |

---

#### Exemplos de uso

1. **Cadastrar uma loja (`POST /stores`):**
```bash
curl -s -X POST [https://lootchaser-api.onrender.com/stores](https://lootchaser-api.onrender.com/stores) \
  -H "Content-Type: application/json" \
  -d '{"name":"Steam","domain":"store.steampowered.com","baseUrl":"[https://store.steampowered.com](https://store.steampowered.com)"}'
```
Resposta esperada (`201 Created`):
```json
{
  "id": 1,
  "name": "Steam",
  "domain": "store.steampowered.com",
  "baseURL": "[https://store.steampowered.com](https://store.steampowered.com)",
  "createdAt": "2026-11-30T23:20:45.359441032Z"
}
```

2. **Cadastrar um jogo (`POST /games`):**
```bash
curl -s -X POST [https://lootchaser-api.onrender.com/games](https://lootchaser-api.onrender.com/games) \
  -H "Content-Type: application/json" \
  -d '{"title":"Hades","genre":"Roguelike","basePrice":73.99,"storeId":1}'
```
Resposta esperada (`201 Created`):
```json
{
  "id": 1,
  "title": "Hades",
  "genre": "Roguelike",
  "basePrice": 73.99,
  "storeId": 1,
  "createdAt": "2026-11-30T23:21:09.086760864Z"
}
```

3. **Consultar ofertas externas do jogo (`GET /games/1/deals`):**
```bash
curl -s [https://lootchaser-api.onrender.com/games/1/deals](https://lootchaser-api.onrender.com/games/1/deals)
```
Resposta esperada (`200 OK` na nuvem sem o coletor Go, ou quando não há ofertas ativas no momento):
```json
{
  "game": {
    "id": 1,
    "title": "Hades",
    "genre": "Roguelike",
    "basePrice": 73.99,
    "storeId": 1
  },
  "collectorStatus": "DEGRADED_OR_EMPTY",
  "externalDeals": []
}
```

#### Como testar

1. **API principal (`api/`):**
```bash
cd api
./mvnw test
```

2. **Microsserviço coletor (`services/`):**
```bash
cd services
go test -v -race ./...
```

