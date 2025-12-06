package verify_points_ticket

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"verify-axie-bot-go/internal/tasks"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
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
			tasks.RunVerifyPoints(data)
		}(data)
	}
	wg.Wait()

	fmt.Println("===================================")
	fmt.Println("Verificados todos os tickets!")

	return nil
}
