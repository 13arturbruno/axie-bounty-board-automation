package verify_bot

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"sync"
	"verify-axie-bot-go/internal/tasks"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	fileData, err := os.ReadFile("quests.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []types.UserQuestData
	err = json.Unmarshal(fileData, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	var wg sync.WaitGroup
	for _, data := range accounts {
		wg.Add(1)
		go func(data types.UserQuestData) {
			defer wg.Done()
			tasks.RunVerifyChecks(data)
		}(data)
	}
	wg.Wait()

	fmt.Println("===================================")
	fmt.Println("Todas as tarefas foram concluídas.")

	return nil
}
