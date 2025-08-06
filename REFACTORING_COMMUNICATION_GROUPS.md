# Refatoração dos CommunicationGroups

## Resumo da Refatoração

Esta refatoração foi realizada para separar as responsabilidades entre **Controller** e **Service**, seguindo o princípio da Arquitetura em Camadas e o Single Responsibility Principle (SRP).

## Arquivos Criados/Modificados

### 1. **models/communication_group.go** (NOVO)
- Definição do modelo `CommunicationGroup` e suas estruturas relacionadas
- Funções de acesso ao banco de dados (CRUD)
- Validações básicas do modelo

### 2. **models/user.go** (MODIFICADO)
- Adicionado campo `CompanyID` ao modelo `User` para suportar multi-tenancy

### 3. **services/communication_group_service.go** (NOVO)
- **Responsabilidade**: Contém toda a lógica de negócio
- **Funções**:
  - `GetAllCommunicationGroups()` - Lista grupos por empresa
  - `CreateCommunicationGroup()` - Cria novo grupo com validações
  - `GetCommunicationGroupSummaries()` - Retorna resumos dos grupos
  - `GetCommunicationGroupByID()` - Busca grupo específico
  - `DeleteCommunicationGroup()` - Exclui grupo
  - `UpdateCommunicationGroup()` - Atualiza grupo existente
  - `GetCommunicationGroupSummaryByID()` - Retorna resumo específico

### 4. **controllers/api/communication_group.go** (NOVO)
- **Responsabilidade**: Apenas gerenciar requisições HTTP
- **Funções**:
  - Extrair dados da requisição (headers, params, body)
  - Validar entrada básica (parsing de IDs, método HTTP)
  - Chamar o service apropriado
  - Formatar resposta HTTP

## Benefícios da Refatoração

### 1. **Separação de Responsabilidades**
- **Controller**: Apenas lida com HTTP (request/response)
- **Service**: Contém toda a lógica de negócio
- **Model**: Apenas estruturas de dados e acesso ao banco

### 2. **Testabilidade**
- Service pode ser testado independentemente do HTTP
- Mock do service pode ser usado nos testes do controller
- Lógica de negócio isolada facilita testes unitários

### 3. **Reutilização**
- Service pode ser usado por diferentes controllers
- Lógica de negócio centralizada em um local

### 4. **Manutenibilidade**
- Código mais limpo e organizado
- Mudanças na lógica de negócio ficam isoladas no service
- Mudanças na API ficam isoladas no controller

## Comparação: Antes vs Depois

### ANTES (Código Original)
```go
func (as *Server) CommunicationGroups(w http.ResponseWriter, r *http.Request) {
    user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
    // ... lógica de negócio misturada com HTTP
    switch {
    case r.Method == "GET":
        gs, err := models.GetCommunicationGroups(user.CompanyID)
        // ... mais lógica de negócio
    case r.Method == "POST":
        g := models.CommunicationGroup{}
        err := json.NewDecoder(r.Body).Decode(&g)
        // ... validações e regras de negócio
        _, err = models.GetCommunicationGroupByName(g.Name, user.CompanyID)
        // ... mais lógica
    }
}
```

### DEPOIS (Código Refatorado)
```go
// CONTROLLER - Apenas HTTP
func (as *Server) CommunicationGroups(w http.ResponseWriter, r *http.Request) {
    user, err := models.GetUser(ctx.Get(r, "user_id").(int64))
    service := services.NewCommunicationGroupService()
    
    switch r.Method {
    case "GET":
        as.handleGetCommunicationGroups(w, service, user.CompanyID)
    case "POST":
        as.handleCreateCommunicationGroup(w, r, service, user)
    }
}

// SERVICE - Apenas lógica de negócio
func (s *CommunicationGroupService) CreateCommunicationGroup(body io.Reader, userID, companyID int64) (*models.CommunicationGroup, error) {
    var group models.CommunicationGroup
    if err := json.NewDecoder(body).Decode(&group); err != nil {
        return nil, errors.New("Invalid JSON structure")
    }
    // ... toda a lógica de negócio aqui
}
```

## Estrutura de Pastas

```
/workspace/
├── controllers/
│   └── api/
│       └── communication_group.go    # HTTP handlers
├── services/
│   └── communication_group_service.go # Business logic
└── models/
    ├── communication_group.go         # Data structures & DB access
    └── user.go                        # Updated with CompanyID
```

## Como Usar

### 1. No Controller
```go
service := services.NewCommunicationGroupService()
groups, err := service.GetAllCommunicationGroups(companyID)
```

### 2. Em Testes
```go
// Pode mockar o service facilmente
mockService := &MockCommunicationGroupService{}
mockService.On("GetAllCommunicationGroups", companyID).Return(expectedGroups, nil)
```

## Próximos Passos Sugeridos

1. **Implementar testes unitários** para o service
2. **Criar interfaces** para facilitar mocking
3. **Adicionar validações mais robustas** no service
4. **Implementar logging estruturado** no service
5. **Considerar usar dependency injection** para o service