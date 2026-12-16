package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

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
	http.HandleFunc("/", HelloWorld)
	http.HandleFunc("/produtos", cadastrarProdutoHandler(db))

	// Inicia o servidor HTTP na porta 8181
	log.Println("Servidor iniciado na porta 8181")
	if err := http.ListenAndServe(":8181", nil); err != nil {
		log.Fatal("Erro ao iniciar o servidor:", err)
	}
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
