# Gerenciamento de Produtos

API REST desenvolvida em **Golang** com o objetivo de praticar a criação de endpoints HTTP e a integração com banco de dados MySQL utilizando os pacotes nativos `net/http` e `database/sql`.

O projeto implementa operações de cadastro, consulta, atualização e exclusão de produtos, além de consultas com filtros por nome e categoria.

O repositório também inclui uma interface web em **React** e **TypeScript**, na pasta `front/`, que consome a API.

No backend, a proposta foi trabalhar diretamente com os recursos disponibilizados pelo Go, sem utilizar frameworks web ou ORMs, permitindo entender melhor como funcionam as requisições HTTP, o tratamento das respostas e a execução de comandos SQL.

## Tecnologias utilizadas

- **Go (Golang):** linguagem utilizada no desenvolvimento da API.
- **net/http:** criação do servidor HTTP e gerenciamento dos endpoints.
- **database/sql:** comunicação e execução de comandos SQL no banco de dados.
- **MySQL:** banco de dados utilizado para persistência dos produtos.
- **go-sql-driver/mysql:** driver responsável pela comunicação entre Go e MySQL.
- **godotenv:** carregamento das variáveis de ambiente a partir do arquivo `.env`.
- **encoding/json:** conversão de dados entre JSON e structs do Go.

### Frontend

- **React + TypeScript:** construção da interface.
- **Vite:** servidor de desenvolvimento e build.
- **Tailwind CSS v4** e **shadcn/ui (Base UI):** estilização e componentes.
- **Lucide React:** ícones.
- **Zustand:** gerenciamento de estado.
- **React Hook Form** e **Zod:** formulário e validação.

## Funcionalidades

A API disponibiliza as seguintes operações:

- Cadastro de produtos.
- Listagem de todos os produtos.
- Consulta de produto por ID.
- Pesquisa de produtos pelo nome.
- Pesquisa de produtos por categoria.
- Pesquisa combinando nome e categoria.
- Atualização de produtos existentes.
- Exclusão de produtos.
- Suporte a CORS por meio de um middleware.

Também foram implementados tratamentos básicos de erros, validação de parâmetros recebidos nas rotas e utilização de códigos de status HTTP para indicar o resultado das operações.

### Interface web

![Tela de gestão de produtos com indicadores, formulário de cadastro e tabela de produtos](docs/images/front-produtos.png)

- Indicadores de total de produtos, valor do catálogo e categorias.
- Cadastro e edição com validação dos campos.
- Exclusão com diálogo de confirmação.
- Busca por nome ou categoria na lista carregada.

## Estrutura do frontend

```text
front/src/
├── components/   # formulário, tabela, indicadores e componentes ui/
├── domain/       # tipos, validação e formatação
├── services/     # comunicação com a API
├── stores/       # estado com Zustand
└── App.tsx       # composição da tela
```

## CORS

O middleware `corsMiddleware` permite que aplicações web de outras origens consumam a API. Ele envolve o handler HTTP e adiciona os seguintes cabeçalhos às respostas:

| Cabeçalho                      | Valor                             |
| ------------------------------ | --------------------------------- |
| `Access-Control-Allow-Origin`  | `*`                               |
| `Access-Control-Allow-Methods` | `GET, POST, PUT, DELETE, OPTIONS` |
| `Access-Control-Allow-Headers` | `Content-Type`                    |

Requisições `OPTIONS`, usadas no _preflight_ do navegador, recebem `204 No Content` sem chegar ao handler principal.

**Atenção:** a liberação de qualquer origem (`*`) é adequada para estudos. Em produção, restrinja às origens do seu frontend.

## Estrutura dos dados

Cada produto possui os seguintes campos:

| Campo     | Tipo    | Descrição                |
| --------- | ------- | ------------------------ |
| id        | uint    | Identificador do produto |
| nome      | string  | Nome do produto          |
| categoria | string  | Categoria do produto     |
| valor     | float64 | Valor do produto         |

## Endpoints disponíveis

A API utiliza o prefixo `/produtos` para as operações relacionadas ao gerenciamento de produtos.

| Método | Endpoint                                              | Descrição                          |
| ------ | ----------------------------------------------------- | ---------------------------------- |
| GET    | `/`                                                   | Verifica se a API está respondendo |
| POST   | `/produtos`                                           | Cadastra um produto                |
| GET    | `/produtos`                                           | Lista todos os produtos            |
| GET    | `/produtos/{id}`                                      | Consulta produto pelo ID           |
| GET    | `/produtos/nome?nome=valor`                           | Pesquisa pelo nome                 |
| GET    | `/produtos/categoria?categoria=valor`                 | Pesquisa pela categoria            |
| GET    | `/produtos/categoria-nome?categoria=valor&nome=valor` | Pesquisa por categoria e nome      |
| PUT    | `/produtos/{id}`                                      | Atualiza um produto                |
| DELETE | `/produtos/{id}`                                      | Exclui um produto                  |

## Executando o projeto

### Pré-requisitos

Antes de executar a aplicação, você precisará ter instalado:

- Go 1.22 ou superior.
- MySQL Server.
- Node.js 20.19+ ou 22.12+, com npm (para o frontend).
- Git.

### 1. Clone o repositório

```bash
git clone https://github.com/mfcbentes/go-http-mysql.git
```

Entre na pasta do projeto:

```bash
cd go-http-mysql
```

### 2. Configure o banco de dados

Crie um banco de dados no MySQL:

```sql
CREATE DATABASE db_produtos;
```

A tabela `produtos` é criada automaticamente pela aplicação durante a inicialização, caso ainda não exista.

### 3. Configure as variáveis de ambiente

Crie um arquivo `.env` na raiz do projeto:

```env
DB_USER=root
DB_PASSWORD=sua_senha
DB_HOST=localhost
DB_PORT=3306
DB_NAME=db_produtos
```

A aplicação utiliza essas variáveis para montar a string de conexão com o MySQL.

**Importante:** não compartilhe seu arquivo `.env` com credenciais reais. Mantenha-o fora do versionamento utilizando o `.gitignore`.

### 4. Instale as dependências

```bash
go mod download
```

### 5. Execute a aplicação

```bash
go run .
```

Após a inicialização, a API estará disponível em:

```text
http://localhost:8181
```

### 6. Execute o frontend

Com a API em execução, abra outro terminal na raiz do projeto:

```bash
cd front
npm install
npm run dev
```

Acesse o endereço exibido no terminal (normalmente `http://localhost:5173`).

A URL padrão da API é `http://localhost:8181`. Para usar outra, crie o arquivo `front/.env.local`:

```env
VITE_API_URL=http://localhost:8181
```

Variáveis `VITE_` são incluídas no código enviado ao navegador, portanto não guarde segredos nelas.

Para gerar o build de produção, execute `npm run build` dentro de `front/`.

## Exemplos de utilização

As requisições podem ser realizadas utilizando ferramentas como Postman, Insomnia ou cURL.

### Verificar a API

```http
GET http://localhost:8181/
```

Resposta:

```json
{
  "message": "Hello, World!"
}
```

### Cadastrar produto

```http
POST http://localhost:8181/produtos
Content-Type: application/json
```

Corpo da requisição:

```json
{
  "nome": "Notebook",
  "categoria": "Informática",
  "valor": 3500.0
}
```

### Listar produtos

```http
GET http://localhost:8181/produtos
```

### Consultar produto por ID

```http
GET http://localhost:8181/produtos/1
```

### Pesquisar por nome

```http
GET http://localhost:8181/produtos/nome?nome=Notebook
```

A pesquisa utiliza `LIKE`, permitindo localizar produtos que contenham o texto informado.

### Pesquisar por categoria

```http
GET http://localhost:8181/produtos/categoria?categoria=Informática
```

### Pesquisar por categoria e nome

```http
GET http://localhost:8181/produtos/categoria-nome?categoria=Informática&nome=Notebook
```

### Atualizar produto

```http
PUT http://localhost:8181/produtos/1
Content-Type: application/json
```

Corpo da requisição:

```json
{
  "nome": "Notebook Dell",
  "categoria": "Informática",
  "valor": 4200.0
}
```

### Excluir produto

```http
DELETE http://localhost:8181/produtos/1
```

Em caso de sucesso, a API retorna o status HTTP `204 No Content`.

## Tratamento de respostas HTTP

A aplicação utiliza códigos de status HTTP para representar os resultados das operações.

| Código | Significado                                   |
| ------ | --------------------------------------------- |
| 200    | Requisição realizada com sucesso              |
| 201    | Produto cadastrado                            |
| 204    | Produto excluído ou preflight CORS atendido   |
| 400    | Parâmetro ou JSON inválido                    |
| 404    | Produto não encontrado                        |
| 500    | Erro interno ou falha na operação com o banco |

## Objetivo do projeto

Este projeto faz parte dos meus estudos em Go e representa uma etapa prática no aprendizado de desenvolvimento de APIs REST.

Durante sua construção, trabalhei com conceitos importantes como:

- Criação e configuração de um servidor HTTP.
- Manipulação de requisições e respostas.
- Serialização e desserialização de JSON.
- Integração com banco de dados relacional.
- Execução de comandos SQL utilizando `database/sql`.
- Consultas parametrizadas.
- Tratamento de erros.
- Utilização de variáveis de ambiente.
- Operações CRUD e códigos de status HTTP.
- Middlewares e CORS.
- Integração entre um frontend React e uma API Go.

A ideia foi entender o funcionamento desses recursos diretamente, construindo uma API sem depender de frameworks ou ferramentas de abstração de banco de dados.

**O aprendizado adquirido neste projeto servirá de base para aplicações futuras, explorando frameworks, organização em camadas, testes e padrões de arquitetura no ecossistema Go.**
