package identify_bot

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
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
	var collectorWg sync.WaitGroup
	results := make(chan types.UserQuestData)
	var allResults []types.UserQuestData

	collectorWg.Add(1)
	go func() {
		defer collectorWg.Done()
		for result := range results {
			allResults = append(allResults, result)
		}
	}()

	for _, data := range accounts {
		wg.Add(1)
		go func(data types.UserQuestData) {
			defer wg.Done()
			tasks.RunIdentifyChecks(data.Profile, results)
		}(data)
	}

	wg.Wait()

	close(results)

	collectorWg.Wait()

	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].ID < allResults[j].ID
	})

	filename := "quests.json"
	if err := saveQuestsToFile(allResults, filename); err != nil {
		fmt.Printf("Erro ao salvar arquivo %s: %v\n", filename, err)
	}

	return nil
}

func saveQuestsToFile(data []types.UserQuestData, filename string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("erro ao serializar JSON: %v", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo: %v", err)
	}
	defer file.Close()

	_, err = file.Write(jsonData)
	if err != nil {
		return fmt.Errorf("erro ao escrever no arquivo: %v", err)
	}

	fmt.Printf("Arquivo salvo com sucesso: %s\n", filename)
	return nil
}
