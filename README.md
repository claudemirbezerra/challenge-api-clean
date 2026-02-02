# Challenge API Clean

API limpa e minimalista em Go para desafios técnicos. Projeto pronto para ser usado como base em processos seletivos.

## 🚀 Características

- ✅ API HTTP com endpoint `/health`
- ✅ Documentação Swagger integrada
- ✅ Sistema de logging configurado (zap)
- ✅ Estrutura de exemplo (challenge)
- ✅ Testes unitários de exemplo
- ✅ Docker Compose para dependências
- ✅ Makefile com comandos essenciais
- ✅ Projeto limpo e sem complexidades desnecessárias

## 📋 Pré-requisitos

- Go 1.24 ou superior
- Make
- Docker e Docker Compose (opcional, para dependências)

## 🏃 Como executar

### 1. Instalar dependências

```bash
make deps
```

### 2. Subir dependências (se necessário)

```bash
make deps/up
```

### 3. Rodar a API

```bash
make run/api
```

Ou diretamente:

```bash
go run cmd/api/main.go
```

A API estará disponível em `http://localhost:8080`

## 📚 Endpoints

### Health Check

```bash
curl http://localhost:8080/health
```

Resposta:
```json
{
  "status": "ok"
}
```

### Swagger Documentation

Acesse a documentação Swagger em:
```
http://localhost:8080/swagger/index.html
```

## 🧪 Testes

Rodar todos os testes:

```bash
make test
```

Rodar testes com cobertura:

```bash
make test/coverage
```

## 📁 Estrutura do Projeto

```
challenge-api-clean/
├── cmd/
│   └── api/
│       └── main.go          # Ponto de entrada da API
├── internal/
│   ├── handler/             # Handlers HTTP
│   │   └── health_handler.go
│   ├── logger/              # Sistema de logging
│   │   └── logger.go
│   ├── service/             # Lógica de negócio
│   └── challenge/           # Exemplo de estrutura
│       ├── challenge_handler.go
│       ├── challenge_service.go
│       └── challenge_service_test.go
├── docs/                    # Documentação Swagger (gerada)
├── docker-compose.yml        # Dependências locais
├── Makefile                 # Comandos úteis
├── go.mod                   # Dependências Go
└── README.md                # Este arquivo
```

## 🎯 Exemplo de Uso

O projeto inclui um exemplo de estrutura em `internal/challenge/` com:

- **challenge_handler.go**: Modelo de domínio
- **challenge_service.go**: Lógica de negócio
- **challenge_service_test.go**: Testes unitários

Use esta estrutura como referência para criar novos desafios.

## 🛠️ Comandos Make

```bash
make help          # Mostra todos os comandos disponíveis
make deps          # Instala dependências
make deps/up       # Sobe dependências (Docker)
make deps/down     # Para dependências (Docker)
make run/api       # Roda a API
make test          # Roda os testes
make test/coverage # Roda testes com cobertura
make swagger       # Gera documentação Swagger
make build         # Compila o projeto
make clean         # Limpa arquivos gerados
```

## 📝 Variáveis de Ambiente

- `PORT`: Porta onde a API irá rodar (padrão: 8080)

Exemplo:

```bash
PORT=3000 make run/api
```

## 🔧 Desenvolvimento

### Adicionar novo endpoint

1. Crie o handler em `internal/handler/`
2. Adicione a rota em `cmd/api/main.go`
3. Adicione a documentação Swagger usando comentários

### Adicionar nova funcionalidade

1. Crie a estrutura em `internal/` seguindo o padrão:
   - Modelo em `domain/` ou diretamente no pacote
   - Lógica de negócio em `service/`
   - Handlers em `handler/`
2. Adicione testes em `*_test.go`

## 📄 Licença

Este projeto é livre para uso em desafios técnicos.
