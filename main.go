package main

import (
	"fmt"
	"net/http"
)

// Struct do produto
type Produto struct {
	ID        uint    `json:"id"`
	Nome      string  `json:"nome"`
	Categoria string  `json:"categoria"`
	Valor     float64 `json:"valor"`
}

func main() {
	// Endpoint para a rota raiz ("/") que chama a função HelloWorld
	http.HandleFunc("/", HelloWorld)

	// Inicia o servidor HTTP na porta 8181
	fmt.Println("Servidor iniciado na porta 8181")
	if err := http.ListenAndServe(":8181", nil); err != nil {
		fmt.Println("Erro ao iniciar o servidor:", err)
	}
}

func HelloWorld(w http.ResponseWriter, r *http.Request) {
	// Configuração do cabeçalho da resposta
	w.Header().Set("Content-Type", "application/json")

	// Retorna uma resposta JSON com a mensagem "Hello, World!". Coloquei as duas formas de escrever a resposta, mas comentei a primeira para usar a segunda.
	w.WriteHeader(http.StatusOK)
	//w.Write([]byte(`{"message": "Hello, World!"}`))
	fmt.Fprint(w, `{"message": "Hello, World!"}`)
}
