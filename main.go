package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Cliente é a estrutura de dados para nosso cliente.
// Adicionamos um ID para identificar unicamente cada cliente.
type Cliente struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Telefone string `json:"telefone"`
	Idade    int    `json:"idade"`
	Tipo     int    `json:"tipo"`
}

// Define o diretório onde os arquivos JSON serão salvos
const dataDir = "./data"

func main() {
	// Garante que o diretório de dados exista
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Erro ao criar diretório de dados: %v", err)
	}

	// Inicializa o roteador do Gorilla Mux
	r := mux.NewRouter()

	// --- Definindo as Rotas CRUD ---

	// CREATE: POST /clientes
	r.HandleFunc("/clientes", createClienteHandler).Methods("POST")

	// READ (Todos): GET /clientes
	r.HandleFunc("/clientes", getAllClientesHandler).Methods("GET")

	// READ (Um): GET /clientes/{id}
	r.HandleFunc("/clientes/{id}", getClienteHandler).Methods("GET")

	// UPDATE: PUT /clientes/{id}
	r.HandleFunc("/clientes/{id}", updateClienteHandler).Methods("PUT")

	// DELETE: DELETE /clientes/{id}
	r.HandleFunc("/clientes/{id}", deleteClienteHandler).Methods("DELETE")

	// Inicia o servidor
	fmt.Println("Servidor rodando na porta :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// --- Handlers (Controladores) ---

// createClienteHandler (CREATE)
func createClienteHandler(w http.ResponseWriter, r *http.Request) {
	var cliente Cliente
	// Decodifica o JSON do corpo da requisição para a struct Cliente
	if err := json.NewDecoder(r.Body).Decode(&cliente); err != nil {
		respondWithError(w, http.StatusBadRequest, "Payload JSON inválido")
		return
	}

	// Gera um novo ID único
	cliente.ID = uuid.New().String()

	// Salva o cliente no arquivo
	if err := saveClienteToFile(cliente); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Falha ao salvar cliente")
		return
	}

	// Responde com o cliente criado (e o novo ID)
	respondWithJSON(w, http.StatusCreated, cliente)
}

// getAllClientesHandler (READ All)
func getAllClientesHandler(w http.ResponseWriter, r *http.Request) {
	var clientes []Cliente

	// Lê todos os arquivos no diretório de dados
	files, err := os.ReadDir(dataDir)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Falha ao ler dados")
		return
	}

	// Itera sobre cada arquivo
	for _, file := range files {
		// Garante que é um arquivo .json
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			filePath := filepath.Join(dataDir, file.Name())

			data, err := os.ReadFile(filePath)
			if err != nil {
				// Loga o erro mas continua (pode ser um arquivo corrompido)
				log.Printf("Erro ao ler arquivo %s: %v", filePath, err)
				continue
			}

			var cliente Cliente
			if err := json.Unmarshal(data, &cliente); err == nil {
				clientes = append(clientes, cliente)
			}
		}
	}

	respondWithJSON(w, http.StatusOK, clientes)
}

// getClienteHandler (READ One)
func getClienteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	cliente, err := loadClienteFromFile(id)
	if err != nil {
		// Se o erro for 'file not found', retorna 404
		if os.IsNotExist(err) {
			respondWithError(w, http.StatusNotFound, "Cliente não encontrado")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Falha ao ler dados do cliente")
		}
		return
	}

	respondWithJSON(w, http.StatusOK, cliente)
}

// updateClienteHandler (UPDATE)
func updateClienteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Verifica se o cliente existe antes de tentar atualizar
	if _, err := os.Stat(getFilePath(id)); os.IsNotExist(err) {
		respondWithError(w, http.StatusNotFound, "Cliente não encontrado")
		return
	}

	var cliente Cliente
	if err := json.NewDecoder(r.Body).Decode(&cliente); err != nil {
		respondWithError(w, http.StatusBadRequest, "Payload JSON inválido")
		return
	}

	// Garante que o ID da URL seja mantido (não o do corpo da req)
	cliente.ID = id

	// Sobrescreve o arquivo com os novos dados
	if err := saveClienteToFile(cliente); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Falha ao atualizar cliente")
		return
	}

	respondWithJSON(w, http.StatusOK, cliente)
}

// deleteClienteHandler (DELETE)
func deleteClienteHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	filePath := getFilePath(id)

	// Tenta remover o arquivo
	err := os.Remove(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			respondWithError(w, http.StatusNotFound, "Cliente não encontrado")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Falha ao deletar cliente")
		}
		return
	}

	// Responde com sucesso (sem conteúdo)
	w.WriteHeader(http.StatusNoContent)
}

// --- Funções Auxiliares ---

// getFilePath retorna o caminho completo para o arquivo JSON do cliente
func getFilePath(id string) string {
	return filepath.Join(dataDir, id+".json")
}

// saveClienteToFile salva/sobrescreve um cliente em seu arquivo JSON
func saveClienteToFile(cliente Cliente) error {
	filePath := getFilePath(cliente.ID)

	// Converte a struct para JSON formatado (indentado)
	data, err := json.MarshalIndent(cliente, "", "  ")
	if err != nil {
		return err
	}

	// Escreve os dados no arquivo
	return os.WriteFile(filePath, data, 0644)
}

// loadClienteFromFile lê um arquivo JSON e o converte para a struct Cliente
func loadClienteFromFile(id string) (Cliente, error) {
	var cliente Cliente
	filePath := getFilePath(id)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return cliente, err
	}

	if err := json.Unmarshal(data, &cliente); err != nil {
		return cliente, err
	}

	return cliente, nil
}

// respondWithError é uma função utilitária para enviar respostas de erro JSON
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"erro": message})
}

// respondWithJSON é uma função utilitária para enviar respostas JSON
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
