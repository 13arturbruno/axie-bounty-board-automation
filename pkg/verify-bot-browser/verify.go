package verify_bot_browser

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
	"verify-axie-bot-go/internal/browser"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	killChrome()

	fileData, err := os.ReadFile("quests.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []types.UserQuestData
	err = json.Unmarshal(fileData, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	for _, acc := range accounts {
		if acc.Profile.Profile != "Profile 2" {
			fmt.Println("Skippando")
			continue
		}

		err := browser.StartVerify(acc.Profile.Profile)
		if err != nil {
			log.Printf("Erro conta:%d | %v", acc.ID, err)
			continue
		}
	}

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
