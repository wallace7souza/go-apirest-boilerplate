# go-apirest-boilerplate

Boilerplate inicial para criar APIs REST em Go (Golang), usando somente a biblioteca padrão `net/http`, autenticação via JWT, acesso a banco MySQL e SQLC para consultas tipadas. Este repositório oferece uma base simples e direta para começar novos serviços.

Initial boilerplate to build REST APIs in Go (Golang), using only the standard `net/http` package, JWT authentication, MySQL database access, and SQLC for type‑safe queries. This repository provides a simple, no‑frills starting point for new services.

---

## 🇧🇷 Português (BR)

### Visão geral

Este projeto fornece uma estrutura mínima para iniciar rapidamente uma API REST em Go:

- `net/http` da stdlib (sem frameworks pesados)
- Autenticação via JWT (middleware)
- MySQL como banco de dados
- `sqlc` para gerar código tipado a partir de SQL
- Camadas separadas: handlers, services, repositories, middleware

### Stack e dependências

- Go (1.21+ recomendado)
- MySQL
- sqlc (gera o pacote `internal/db`)
- godotenv (carregamento de variáveis de ambiente)
- golang-jwt/jwt (emissão de tokens)

### Estrutura de pastas

```
internal/
  config/        # Carregamento de env e conexão com o banco (MySQL)
  db/            # Arquivos do sqlc: schema, queries e código gerado
  handlers/      # Endpoints HTTP (ex.: auth, user)
  middleware/    # Middleware de autenticação/autorização JWT
  models/        # Modelos de domínio (se necessário)
  repositories/  # Acesso a dados (camada de repositório)
  services/      # Regras de negócio
main.go          # Registro de rotas e inicialização do servidor
sqlc.yaml        # Configuração do sqlc
```

### Requisitos

- Go instalado
- Acesso a uma instância MySQL
- (Opcional) `sqlc` instalado para regenerar o código: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`

### Configuração do ambiente

1. Copie e ajuste o arquivo de ambiente:
   - Edite `.env.development` ou crie `.env` para produção.
2. Configure as variáveis:

```
PORT=8080
DB_NAME=
DB_USER=
DB_PASSWORD=
DB_HOST=
DB_PORT=
JWT_SECRET=
APP_NAME=
```

3. Crie o banco e rode o schema:
   - Execute o SQL em `internal/db/schema.sql` no MySQL.

4. (Opcional) Gere o código do sqlc:
   - `sqlc generate`

5. Rode a aplicação:
   - Desenvolvimento: `go run .`
   - Produção: `go run . ENV=production`

### Endpoints principais

- `GET /api-info`
  - Retorna informações básicas do servidor e status do banco.

- `POST /api/authenticate`
  - Body JSON: `{ "username": "<user>", "password": "<pass>" }`
  - Retorna `token` JWT quando credenciais são válidas.

- `POST /api/user/create` (protegido: Admin)
  - Requer header `Authorization: Bearer <token>` com usuário de role `ADMIN`.
  - Body JSON:
    ```json
    {
      "username": "john",
      "password": "secret",
      "email": "john@example.com",
      "role": "ADMIN" | "USER"
    }
    ```

### Observações de segurança

- `JWT_SECRET` deve ser definido fora do código (env) e mantido em sigilo.
- As senhas são verificadas com PBKDF2 (SHA1, 10000 iterações, 64 bytes). Em produção, considere algoritmos mais robustos como Argon2id/bcrypt/scrypt.
- Limite origens e headers conforme necessário (CORS) se for expor publicamente.

### Scripts úteis

- Testar build: `go build ./...`
- Rodar: `go run .`
- Gerar sqlc: `sqlc generate`

---

## 🇺🇸 English

### Overview

This project provides a minimal structure to quickly start a REST API in Go:

- Standard library `net/http` (no heavy frameworks)
- JWT authentication (middleware)
- MySQL as the database
- `sqlc` for type‑safe query code generation
- Layered design: handlers, services, repositories, middleware

### Stack and dependencies

- Go (1.21+ recommended)
- MySQL
- sqlc (generates the `internal/db` package)
- godotenv (environment variables loader)
- golang-jwt/jwt (token issuing)

### Project layout

```
internal/
  config/        # Env loading and DB connection (MySQL)
  db/            # sqlc artifacts: schema, queries and generated code
  handlers/      # HTTP endpoints (e.g., auth, user)
  middleware/    # JWT auth/authorization middleware
  models/        # Domain models (if needed)
  repositories/  # Data access layer
  services/      # Business logic layer
main.go          # Routes registration and server bootstrap
sqlc.yaml        # sqlc configuration
```

### Requirements

- Go installed
- Access to a MySQL instance
- (Optional) `sqlc` installed to regenerate code: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`

### Environment setup

1. Copy and adjust the env file:
   - Edit `.env.development` or create `.env` for production.
2. Set the variables:

```
PORT=8080
DB_NAME=
DB_USER=
DB_PASSWORD=
DB_HOST=
DB_PORT=
JWT_SECRET=
APP_NAME=
```

3. Create the database and run the schema:
   - Execute `internal/db/schema.sql` on your MySQL instance.

4. (Optional) Generate sqlc code:
   - `sqlc generate`

5. Run the application:
   - Development: `go run .`
   - Production: `go run . ENV=production`

### Key endpoints

- `GET /api-info`
  - Returns basic server information and DB status.

- `POST /api/authenticate`
  - JSON body: `{ "username": "<user>", "password": "<pass>" }`
  - Returns a JWT `token` for valid credentials.

- `POST /api/user/create` (protected: Admin)
  - Requires `Authorization: Bearer <token>` header with an `ADMIN` role user.
  - JSON body:
    ```json
    {
      "username": "john",
      "password": "secret",
      "email": "john@example.com",
      "role": "ADMIN" | "USER"
    }
    ```

### Security notes

- Keep `JWT_SECRET` outside the codebase (env) and never commit it.
- Password verification uses PBKDF2 (SHA1, 10000 iterations, 64 bytes). For production, consider stronger defaults like Argon2id/bcrypt/scrypt.
- Add CORS restrictions as required if exposing publicly.

### Useful commands

- Build: `go build ./...`
- Run: `go run .`
- Generate sqlc: `sqlc generate`

---

## Licença / License

Este projeto é fornecido como boilerplate; utilize e adapte conforme necessário no seu contexto. Unless otherwise stated, you may use this boilerplate freely within your projects.
