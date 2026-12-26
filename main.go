package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// Struct do produto
type Produto struct {
	ID        uint    `json:"id"`
	Nome      string  `json:"nome"`
	Categoria string  `json:"categoria"`
	Valor     float64 `json:"valor"`
}

func main() {

	// Carrega as variáveis de ambiente do arquivo .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Erro ao carregar arquivo .env: ", err)
	}

	// Conecta ao banco de dados MySQL
	db := Conexao()
	defer db.Close()

	// Endpoints HTTP
	http.HandleFunc("GET /", HelloWorld)
	http.HandleFunc("POST /produtos", cadastrarProdutoHandler(db))
	http.HandleFunc("GET /produtos", listarProdutosHandler(db))
	http.HandleFunc("GET /produtos/{id}", listarProdutoPorIDHandler(db))
	http.HandleFunc("GET /produtos/nome", listarProdutoPorNomeHandler(db))
	http.HandleFunc("GET /produtos/categoria", listarProdutosPorCategoriaHandler(db))
	http.HandleFunc("GET /produtos/categoria-nome", listarProdutosPorCategoriaEPorNomeHandler(db))
	http.HandleFunc("PUT /produtos/{id}", alterarProdutoHandler(db))
	http.HandleFunc("DELETE /produtos/{id}", excluirProdutoHandler(db))

	// Inicia o servidor HTTP na porta 8181
	log.Println("Servidor iniciado na porta 8181")
	if err := http.ListenAndServe(":8181", corsMiddleware(http.DefaultServeMux)); err != nil {
		log.Fatal("Erro ao iniciar o servidor:", err)
	}
}

// corsMiddleware adiciona os cabeçalhos CORS às respostas HTTP e permite requisições de diferentes origens.
// Ele deve ser usado como um middleware envolvendo os handlers HTTP.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Adiciona os cabeçalhos CORS à resposta HTTP
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// Permite requisições de diferentes métodos HTTP (GET, POST, PUT, DELETE, OPTIONS)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// Permite requisições com o cabeçalho "Content-Type"
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		// Se a requisição for do tipo OPTIONS, retorna No Content sem processar o handler principal
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func Conexao() *sql.DB {
	// Configuração da conexão com o banco de dados MySQL a partir das variáveis de ambiente carregadas do arquivo .env
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// Abre a conexão com o banco de dados MySQL usando o driver "mysql" e a string de conexão (DSN) configurada
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Erro ao abrir conexão: ", err)
		return nil
	}

	// Verifica se a conexão com o banco de dados MySQL foi estabelecida corretamente
	if err := db.Ping(); err != nil {
		log.Fatal("Erro ao conectar ao MySQL: ", err)
		return nil
	}

	// Cria a tabela "produtos" no banco de dados MySQL, caso ela não exista, com os campos id, nome, categoria e valor
	query := `CREATE TABLE IF NOT EXISTS produtos (
		id INT AUTO_INCREMENT PRIMARY KEY,
		nome VARCHAR(255) NOT NULL,
		categoria VARCHAR(255) NOT NULL,
		valor DECIMAL(10, 2) NOT NULL
	)`

	// Executa a query para criar a tabela "produtos" no banco de dados MySQL
	_, err = db.Exec(query)
	if err != nil {
		log.Fatal("Erro ao criar tabela: ", err)
		return nil
	}

	fmt.Println("Conexão efetuada com sucesso!")
	return db
}

func HelloWorld(w http.ResponseWriter, r *http.Request) {
	// Configuração do cabeçalho da resposta
	w.Header().Set("Content-Type", "application/json")

	// Retorna uma resposta JSON com a mensagem "Hello, World!". Coloquei as duas formas de escrever a resposta, mas comentei a primeira para usar a segunda.
	w.WriteHeader(http.StatusOK)
	//w.Write([]byte(`{"message": "Hello, World!"}`))
	fmt.Fprint(w, `{"message": "Hello, World!"}`)
}

// Função para cadastrar um produto no banco de dados MySQL
func cadastrarProdutoDB(db *sql.DB, produto Produto) (uint, error) {

	query := "INSERT INTO produtos (nome, categoria, valor) VALUES (?, ?, ?)"

	// Executa a query de inserção no banco de dados MySQL usando os valores do produto fornecido
	result, err := db.Exec(query, produto.Nome, produto.Categoria, produto.Valor)
	if err != nil {
		return 0, err
	}

	// Obtém o ID do último registro inserido no banco de dados MySQL
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint(id), nil
}

// Função para lidar com a requisição HTTP de cadastro de produto
func cadastrarProdutoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		var produto Produto

		// Decodifica o corpo da requisição JSON para a struct Produto
		if err := json.NewDecoder(r.Body).Decode(&produto); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			//http.Error(w, "Erro ao decodificar JSON: "+err.Error(), http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "Erro ao decodificar JSON"}`)
			return
		}

		// Chama a função cadastrarProdutoDB para inserir o produto no banco de dados MySQL
		id, err := cadastrarProdutoDB(db, produto)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			//http.Error(w, "Erro ao cadastrar produto: "+err.Error(), http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao cadastrar produto"}`)
			return
		}

		// Atualiza o ID do produto com o valor retornado pelo banco de dados MySQL
		produto.ID = id

		// Retorna uma resposta JSON com o produto cadastrado e o status HTTP 201 (Created)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(produto)
	}
}

// Função para listar todos os produtos cadastrados no banco de dados MySQL
func listarProdutosDB(db *sql.DB) ([]Produto, error) {
	query := "SELECT id, nome, categoria, valor FROM produtos"

	var produtos []Produto

	// Executa a query para selecionar todos os produtos cadastrados no banco de dados MySQL
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// Itera sobre os resultados da query e adiciona cada produto à lista de produtos
	for rows.Next() {
		var produto Produto
		if err := rows.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor); err != nil {
			return nil, err
		}
		produtos = append(produtos, produto)
	}

	// Verifica se ocorreu algum erro durante a iteração
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return produtos, nil
}

// Função para lidar com a requisição HTTP de listagem de produtos
func listarProdutosHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		// Chama a função listarProdutosDB para obter a lista de produtos cadastrados no banco de dados MySQL
		produtos, err := listarProdutosDB(db)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			//http.Error(w, "Erro ao listar produtos: "+err.Error(), http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao listar produtos"}`)
			return
		}

		// Retorna uma resposta JSON com a lista de produtos e o status HTTP 200 (OK)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produtos)
	}
}

// Função para listar um produto específico pelo ID no banco de dados MySQL
func listarProdutoPorID(db *sql.DB, id uint) (*Produto, error) {
	query := "SELECT id, nome, categoria, valor FROM produtos WHERE id = ?"

	var produto Produto

	// Executa a query para selecionar o produto com o ID fornecido no banco de dados MySQL
	row := db.QueryRow(query, id)
	if err := row.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Produto não encontrado
		}
		return nil, err // Outro erro ocorreu
	}
	return &produto, nil
}

// Função para lidar com a requisição HTTP de listagem de produto por ID
func listarProdutoPorIDHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		// Obtém o ID do produto a partir da URL da requisição
		idStr := r.PathValue("id")

		// Converte o ID de string para inteiro
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "Falha ao converter ID para inteiro"}`)
			return
		}

		// Chama a função listarProdutoPorID para obter o produto com o ID fornecido no banco de dados MySQL
		produto, err := listarProdutoPorID(db, uint(id))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao listar produto por ID"}`)
			return
		}

		if produto == nil {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"error": "Produto não encontrado"}`)
			return
		}

		// Retorna uma resposta JSON com o produto e o status HTTP 200 (OK)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produto)
	}
}

// Função para listar produtos por nome no banco de dados MySQL
func listarProdutoPorNomeDB(db *sql.DB, nome string) ([]Produto, error) {
	query := "SELECT id, nome, categoria, valor FROM produtos WHERE nome LIKE ?"

	var produtos []Produto

	// Executa a query para selecionar os produtos com o nome fornecido no banco de dados MySQL
	rows, err := db.Query(query, "%"+nome+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Itera sobre os resultados da query e adiciona cada produto à lista de produtos
	for rows.Next() {
		var produto Produto
		if err := rows.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor); err != nil {
			return nil, err
		}
		produtos = append(produtos, produto)
	}
	// Verifica se ocorreu algum erro durante a iteração
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return produtos, nil
}

// Função para lidar com a requisição HTTP de listagem de produtos por nome
func listarProdutoPorNomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		// Obtém o nome do produto a partir da URL da requisição
		nome := r.URL.Query().Get("nome")

		// Chama a função listarProdutoPorNomeDB para obter os produtos com o nome fornecido no banco de dados MySQL
		produtos, err := listarProdutoPorNomeDB(db, nome)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao listar produtos por nome"}`)
			return
		}

		// Retorna uma resposta JSON com a lista de produtos e o status HTTP 200 (OK)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produtos)
	}
}

// Função para listar produtos por categoria no banco de dados MySQL
func listarProdutosPorCategoriaDB(db *sql.DB, categoria string) ([]Produto, error) {
	query := "SELECT id, nome, categoria, valor FROM produtos WHERE categoria = ?"

	var produtos []Produto

	// Executa a query para selecionar os produtos com a categoria fornecida no banco de dados MySQL
	rows, err := db.Query(query, categoria)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// Itera sobre os resultados da query e adiciona cada produto à lista de produtos
	for rows.Next() {
		var produto Produto
		if err := rows.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor); err != nil {
			return nil, err
		}
		produtos = append(produtos, produto)
	}

	// Verifica se ocorreu algum erro durante a iteração
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return produtos, nil
}

// Função para lidar com a requisição HTTP de listagem de produtos por categoria
func listarProdutosPorCategoriaHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		// Obtém a categoria do produto a partir da URL da requisição
		categoria := r.URL.Query().Get("categoria")

		// Chama a função listarProdutosPorCategoriaDB para obter os produtos com a categoria fornecida no banco de dados MySQL
		produtos, err := listarProdutosPorCategoriaDB(db, categoria)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao listar produtos por categoria"}`)
			return
		}

		// Retorna uma resposta JSON com a lista de produtos e o status HTTP 200 (OK)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produtos)
	}
}

// Função para listar produtos por categoria e por nome no banco de dados MySQL
func listarProdutosPorCategoriaEPorNomeDB(db *sql.DB, categoria string, nome string) ([]Produto, error) {
	query := "SELECT id, nome, categoria, valor FROM produtos WHERE categoria = ? AND nome LIKE ?"

	var produtos []Produto

	// Executa a query para selecionar os produtos com a categoria e nome fornecidos no banco de dados MySQL
	rows, err := db.Query(query, categoria, "%"+nome+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Itera sobre os resultados da query e adiciona cada produto à lista de produtos
	for rows.Next() {
		var produto Produto
		if err := rows.Scan(&produto.ID, &produto.Nome, &produto.Categoria, &produto.Valor); err != nil {
			return nil, err
		}

		produtos = append(produtos, produto)
	}

	// Verifica se ocorreu algum erro durante a iteração
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return produtos, nil
}

// Função para lidar com a requisição HTTP de listagem de produtos por categoria e por nome
func listarProdutosPorCategoriaEPorNomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Configuração do cabeçalho da resposta
		w.Header().Set("Content-Type", "application/json")

		// Obtém a categoria e o nome do produto a partir da URL da requisição
		categoria := r.URL.Query().Get("categoria")
		nome := r.URL.Query().Get("nome")

		// Chama a função listarProdutosPorCategoriaEPorNomeDB para obter os produtos com a categoria e nome fornecidos no banco de dados MySQL
		produtos, err := listarProdutosPorCategoriaEPorNomeDB(db, categoria, nome)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao listar produtos por categoria e nome"}`)
			return
		}

		// Retorna uma resposta JSON com a lista de produtos e o status HTTP 200 (OK)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produtos)
	}
}

// Função para alterar um produto no banco de dados MySQL
func alterarProdutoDB(db *sql.DB, produto Produto) error {
	// Inicia uma transação
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	// Garante o rollback caso a transação não seja confirmada
	defer tx.Rollback()

	// Verifica se o produto existe
	var existe bool

	queryExiste := "SELECT EXISTS(SELECT 1 FROM produtos WHERE id = ?)"

	if err := tx.QueryRow(queryExiste, produto.ID).Scan(&existe); err != nil {
		return err
	}

	if !existe {
		return sql.ErrNoRows
	}

	// Atualiza o produto
	queryUpdate := "UPDATE produtos SET nome = ?, categoria = ?, valor = ? WHERE id = ?"

	_, err = tx.Exec(queryUpdate, produto.Nome, produto.Categoria, produto.Valor, produto.ID)
	if err != nil {
		return err
	}

	// Confirma a transação
	return tx.Commit()
}

func alterarProdutoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := r.PathValue("id")

		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "ID inválido"}`)
			return
		}

		var produto Produto

		if err := json.NewDecoder(r.Body).Decode(&produto); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "Erro ao decodificar JSON"}`)
			return
		}

		// Atribui o ID recebido pela URL
		produto.ID = uint(id)

		if err := alterarProdutoDB(db, produto); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"error": "Produto não encontrado"}`)
				return
			}

			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao alterar produto"}`)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(produto)
	}
}

// Função para excluir um produto no banco de dados MySQL
func excluirProdutoDB(db *sql.DB, id uint) error {
	query := "DELETE FROM produtos WHERE id = ?"

	result, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	// Verifica se algum registro foi excluído.
	linhasAfetadas, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if linhasAfetadas == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// Função para lidar com a requisição HTTP de exclusão de produto
func excluirProdutoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		idStr := r.PathValue("id")

		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "ID inválido"}`)
			return
		}

		err = excluirProdutoDB(db, uint(id))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, `{"error": "Produto não encontrado"}`)
				return
			}

			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error": "Erro ao excluir o produto"}`)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
