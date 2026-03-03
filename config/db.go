// Define que este arquivo pertence ao pacote 'config', podendo ser usado por outros arquivos
package config

// Importa os pacotes: sql para banco de dados, log para erros, fmt para textos,
// os para ler o sistema e godotenv para carregar arquivos .env.
import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// SetupDB configura e abre a conexão com o banco. Retorna um ponteiro para sql.DB.
func SetupDB() *sql.DB {
	// Carrega as variáveis do arquivo .env para o sistema.
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro loading .env file")
	}

	// Recupera cada valor das variáveis de ambiente usando o pacote os.
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	// Monta a string de conexão (DSN) formatada para o driver do Postgres.
	connectionSTR := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", dbHost, dbPort, dbUser, dbPassword, dbName)

	// Abre a conexão com o driver "postgres".
	// Importante: sql.Open não conecta de fato, apenas valida os argumentos.
	dbConnection, err := sql.Open("postgres", connectionSTR)
	if err != nil {
		log.Fatal(err)
	}

	// O Ping() tenta se comunicar com o banco. Aqui é onde a conexão é realmente testada.
	err = dbConnection.Ping()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Successfully connected to database")

	// Retorna a conexão ativa para ser usada no resto da aplicação.
	return dbConnection
}
