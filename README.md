# Product CRUD - Sistema de Gerenciamento de Produtos

Este projeto é um sistema completo de CRUD (Create, Read, Update, Delete) para gerenciamento de produtos e categorias, desenvolvido em Go seguindo a arquitetura do projeto GoPhish como referência.

## 🏗️ Arquitetura

O projeto segue uma arquitetura em camadas bem definida:

```
product-crud/
├── main.go                 # Arquivo principal da aplicação
├── config.json            # Configuração da aplicação
├── go.mod                 # Dependências do Go
├── VERSION                # Versão da aplicação
├── README.md              # Documentação
│
├── config/                # 📁 Configuração
│   └── config.go         # Estruturas e carregamento de configuração
│
├── db/                    # 📁 Conexão com Banco de Dados
│   └── db.go             # Setup e gerenciamento da conexão
│
├── models/                # 📁 Models (Camada de Dados)
│   ├── models.go         # Setup geral e utilitários
│   ├── product.go        # Model de Produto
│   └── category.go       # Model de Categoria
│
├── services/              # 📁 Services (Lógica de Negócio)
│   ├── product_service.go # Serviços de produto
│   └── category_service.go # Serviços de categoria
│
├── controllers/           # 📁 Controllers (Camada de Apresentação)
│   ├── routes.go         # Configuração de rotas
│   ├── utils.go          # Utilitários HTTP
│   ├── product_controller.go # Controller de produtos
│   └── category_controller.go # Controller de categorias
│
├── validation/            # 📁 Validação
│   └── validator.go      # Sistema de validação de dados
│
├── templates/             # 📁 Views (Interface Web)
│   └── index.html        # Interface principal
│
└── static/                # 📁 Arquivos Estáticos
    └── app.js            # JavaScript da interface
```

## 🚀 Funcionalidades

### Produtos
- ✅ Listar produtos com filtros e paginação
- ✅ Criar novos produtos
- ✅ Visualizar detalhes de um produto
- ✅ Atualizar produtos existentes
- ✅ Excluir produtos (soft delete)
- ✅ Gerenciar estoque (adicionar/remover)
- ✅ Produtos com estoque baixo
- ✅ Filtros por categoria, preço, status e busca

### Categorias
- ✅ Listar categorias
- ✅ Criar novas categorias
- ✅ Visualizar detalhes de uma categoria
- ✅ Atualizar categorias existentes
- ✅ Excluir categorias (com validação)
- ✅ Listar produtos por categoria
- ✅ Contagem de produtos por categoria

### Interface Web
- ✅ Dashboard com estatísticas
- ✅ Interface responsiva com Bootstrap
- ✅ Gerenciamento completo via interface web
- ✅ Modais para criação/edição
- ✅ Alertas de feedback
- ✅ Paginação
- ✅ Filtros dinâmicos

## 🛠️ Tecnologias Utilizadas

- **Go 1.21+** - Linguagem principal
- **GORM** - ORM para banco de dados
- **SQLite/MySQL** - Banco de dados
- **Gorilla Mux** - Roteamento HTTP
- **Gorilla Sessions** - Gerenciamento de sessões
- **Sirupsen Logrus** - Sistema de logs
- **Go Playground Validator** - Validação de dados
- **Bootstrap 5** - Interface web responsiva
- **Font Awesome** - Ícones

## 📋 Pré-requisitos

- Go 1.21 ou superior
- SQLite (padrão) ou MySQL

## 🔧 Instalação e Execução

### 1. Clone o repositório
```bash
git clone <repository-url>
cd product-crud
```

### 2. Instale as dependências
```bash
go mod tidy
```

### 3. Configure a aplicação
Edite o arquivo `config.json` conforme necessário:

```json
{
    "admin_server": {
        "listen_url": "127.0.0.1:8080",
        "use_tls": false,
        "cert_path": "server.crt",
        "key_path": "server.key"
    },
    "db_name": "sqlite3",
    "db_path": "products.db",
    "logging": {
        "filename": "app.log",
        "level": "info"
    }
}
```

### 4. Execute a aplicação
```bash
go run main.go
```

### 5. Acesse a aplicação
- Interface Web: http://localhost:8080
- API: http://localhost:8080/api
- Health Check: http://localhost:8080/health

## 📚 API Endpoints

### Produtos
```
GET    /api/products                 # Listar produtos
POST   /api/products                 # Criar produto
GET    /api/products/{id}            # Obter produto por ID
PUT    /api/products/{id}            # Atualizar produto
DELETE /api/products/{id}            # Excluir produto
PATCH  /api/products/{id}/stock      # Atualizar estoque
GET    /api/products/low-stock       # Produtos com estoque baixo
```

### Categorias
```
GET    /api/categories               # Listar categorias
POST   /api/categories               # Criar categoria
GET    /api/categories/active        # Listar categorias ativas
GET    /api/categories/{id}          # Obter categoria por ID
PUT    /api/categories/{id}          # Atualizar categoria
DELETE /api/categories/{id}          # Excluir categoria
GET    /api/categories/{id}/products # Produtos da categoria
```

### Parâmetros de Query (Produtos)
- `category_id`: Filtrar por categoria
- `min_price`: Preço mínimo
- `max_price`: Preço máximo
- `active`: Status ativo (true/false)
- `search`: Buscar em nome e descrição
- `page`: Página (paginação)
- `limit`: Itens por página (max 100)

## 📊 Exemplos de Uso da API

### Criar um produto
```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Notebook Dell",
    "description": "Notebook para desenvolvimento",
    "price": 2500.00,
    "stock": 10,
    "category_id": 1,
    "active": true
  }'
```

### Listar produtos com filtros
```bash
curl "http://localhost:8080/api/products?category_id=1&min_price=100&max_price=5000&page=1&limit=20"
```

### Atualizar estoque
```bash
curl -X PATCH http://localhost:8080/api/products/1/stock \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 5,
    "reason": "Compra"
  }'
```

## 🔍 Validações

O sistema implementa validações robustas:

- **Produtos**: Nome obrigatório (2-100 caracteres), preço > 0, estoque ≥ 0, categoria válida
- **Categorias**: Nome obrigatório (2-50 caracteres), único, descrição opcional (max 200 caracteres)
- **Estoque**: Quantidade não pode ser zero, não pode resultar em estoque negativo

## 🗂️ Estrutura do Banco de Dados

### Tabela: products
```sql
CREATE TABLE products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    category_id INTEGER NOT NULL,
    active BOOLEAN DEFAULT TRUE,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME,
    FOREIGN KEY (category_id) REFERENCES categories(id)
);
```

### Tabela: categories
```sql
CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    active BOOLEAN DEFAULT TRUE,
    created_at DATETIME,
    updated_at DATETIME,
    deleted_at DATETIME
);
```

## 📝 Logs

A aplicação gera logs detalhados:
- Nível configurável (debug, info, warn, error)
- Logs estruturados com contexto
- Arquivo de log opcional
- Logs de auditoria para alterações de estoque

## 🔒 Segurança

- Headers CORS configurados
- Validação de Content-Type
- Sanitização de dados de entrada
- Soft delete para preservar dados
- Logs de auditoria

## 🚦 Status da Aplicação

- ✅ Conexão com banco de dados
- ✅ Configuração e validação
- ✅ Models e relacionamentos
- ✅ Services com lógica de negócio
- ✅ Controllers e rotas
- ✅ Validação de dados
- ✅ Interface web completa
- ✅ API RESTful
- ✅ Documentação

## 🤝 Contribuição

Este projeto foi desenvolvido como material de estudo baseado na arquitetura do GoPhish. Sinta-se livre para:

1. Fazer fork do projeto
2. Criar uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abrir um Pull Request

## 📄 Licença

Este projeto é open source e está disponível sob a [MIT License](LICENSE).

## 🎯 Próximos Passos

- [ ] Autenticação e autorização
- [ ] Relatórios e dashboards avançados
- [ ] Importação/exportação de dados
- [ ] Notificações de estoque baixo
- [ ] Histórico de movimentações
- [ ] API de integração com e-commerce
- [ ] Testes automatizados
- [ ] Docker e deploy

---

**Desenvolvido como material de estudo baseado na arquitetura do projeto GoPhish** 🐟
