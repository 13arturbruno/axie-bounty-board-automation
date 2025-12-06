package claim_premier_tickets

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"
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
			tasks.RunClaimPremierTickets(data)
		}(data)
	}
	wg.Wait()

	fmt.Println("===================================")
	fmt.Println("Todas as tarefas foram concluídas.")

	return nil
}

func killChrome() {
	cmd := exec.Command("taskkill", "/IM", "chrome.exe", "/F")
	err := cmd.Run()
	if err == nil {
		time.Sleep(2 * time.Second)
		log.Println("Chrome fechado com sucesso!")
	}
}
