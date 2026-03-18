# Golang API

## Português (PT-BR)

### Sobre

API RESTful desenvolvida em Go para gerenciar personalidades. Utiliza PostgreSQL como banco de dados e GORM como ORM.

### Estrutura de Diretórios

```
golang/
├── main.go              # ponto de entrada da aplicação
├── controllers/         # controladores HTTP
├── models/              # modelos de dados
├── database/            # configuração do banco de dados
├── routes/              # definições de rotas
└── middlewares/         # middlewares
```

### Endpoints da API

| Método | Endpoint                    | Descrição              |
|--------|-----------------------------|------------------------|
| GET    | /                           | Mensagem de saúde      |
| GET    | /api/personalitees          | Listar todas           |
| GET    | /api/personalitees/{id}     | Obter por ID           |
| POST   | /api/personalitee           | Criar nova             |
| PUT    | /api/personalitee/{id}      | Atualizar existente    |
| DELETE | /api/personalitee/{id}      | Deletar                  |

### Pré-requisitos

- Go 1.25 ou superior
- PostgreSQL instalado e rodando

### Configuração do Banco de Dados

Edite o arquivo `database/db.go` e configure as credenciais do PostgreSQL:

```go
dsn := "host=localhost user=root password=root dbname=root port=5432 sslmode=disable"
```

### Como Executar

1. Navegue até o diretório golang:
   ```bash
   cd golang
   ```

2. Instale as dependências:
   ```bash
   go mod tidy
   ```

3. Execute a API:
   ```bash
   go run main.go
   ```

4. A API estará disponível em `http://localhost:8000`

### Testando a API

```bash
# Listar todas as personalidades
curl http://localhost:8000/api/personalitees

# Criar nova personalidade
curl -X POST http://localhost:8000/api/personalitee \
  -H "Content-Type: application/json" \
  -d '{"name":"Nome","history":"História"}'
```

---

## English (EN)

### About

RESTful API developed in Go to manage personalities. Uses PostgreSQL as database and GORM as ORM.

### Directory Structure

```
golang/
├── main.go              # application entry point
├── controllers/         # HTTP controllers
├── models/              # data models
├── database/            # database configuration
├── routes/              # route definitions
└── middlewares/         # middlewares
```

### API Endpoints

| Method | Endpoint                  | Description            |
|--------|---------------------------|------------------------|
| GET    | /                         | Health message         |
| GET    | /api/personalitees        | List all               |
| GET    | /api/personalitees/{id}   | Get by ID              |
| POST   | /api/personalitee         | Create new             |
| PUT    | /api/personalitee/{id}    | Update existing        |
| DELETE | /api/personalitee/{id}    | Delete                 |

### Prerequisites

- Go 1.25 or higher
- PostgreSQL installed and running

### Database Configuration

Edit the `database/db.go` file and configure PostgreSQL credentials:

```go
dsn := "host=localhost user=root password=root dbname=root port=5432 sslmode=disable"
```

### How to Run

1. Navigate to the golang directory:
   ```bash
   cd golang
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the API:
   ```bash
   go run main.go
   ```

4. The API will be available at `http://localhost:8000`

### Testing the API

```bash
# List all personalities
curl http://localhost:8000/api/personalitees

# Create new personality
curl -X POST http://localhost:8000/api/personalitee \
  -H "Content-Type: application/json" \
  -d '{"name":"Name","history":"History"}'
```
