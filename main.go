// Define que este arquivo faz parte do pacote principal (main),
// indicando que ele é o ponto de entrada executável do programa.
package main

// Importa pacotes necessários:
// "log" para registro de erros, "net/http" para funcionalidades de servidor web
// e seu pacote customizado de configuração para o banco de dados.
import (
	"log"
	"net/http"

	"github.com/Henrique-Farini/simple-go-mod/config"
)

// Função principal que é executada automaticamente ao rodar o programa.
func main() {
	// Chama a função SetupDB do seu pacote 'config' para inicializar
	// a conexão com o banco de dados e a armazena na variável dbConnection.
	dbConnection := config.SetupDB()

	// O 'defer' garante que o fechamento da conexão (Close) seja executado
	// apenas quando a função main terminar, evitando vazamento de recursos.
	defer dbConnection.Close()

	// Inicia o servidor HTTP na porta 8080. 
	// O 'nil' indica que você está usando o roteador padrão do Go (DefaultServeMux).
	// log.Fatal interrompe o programa e exibe o erro caso o servidor falhe ao iniciar.
	log.Fatal(http.ListenAndServe(":8080", nil))
}