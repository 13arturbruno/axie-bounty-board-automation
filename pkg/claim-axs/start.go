package claim_axs

import (
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum/ethclient"
	"os"
	"sync"
	"verify-axie-bot-go/internal/tasks"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	accountsFile, err := os.ReadFile("accounts.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	questsFile, err := os.ReadFile("quests.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []types.Account
	var quests []types.UserQuestData

	err = json.Unmarshal(accountsFile, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}
	err = json.Unmarshal(questsFile, &quests)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	for i := range accounts {
		for _, quest := range quests {
			if accounts[i].ID == quest.ID {
				accounts[i].Token = quest.Profile.Token
				break
			}
		}
	}

	client, err := ethclient.Dial("https://api.roninchain.com/rpc")
	if err != nil {
		return fmt.Errorf("erro ao conectar à rede Ronin: %v", err)
	}
	defer client.Close()

	var wg sync.WaitGroup
	for _, acc := range accounts {
		wg.Add(1)
		go func(acc types.Account) {
			defer wg.Done()
			tasks.RunClaimAxs(client, acc)
		}(acc)
	}
	wg.Wait()

	fmt.Println("===================================")
	fmt.Println("Todas as tarefas foram concluídas.")

	return nil
}
