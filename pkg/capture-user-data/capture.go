package capture_user_data

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"time"
	"verify-axie-bot-go/internal/browser"
	"verify-axie-bot-go/internal/profiles"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	killChrome()

	shortcuts, err := browser.GetShortcuts()
	if err != nil {
		return fmt.Errorf("erro ao obter atalhos: %v", err)
	}

	var profileDataList []types.UserQuestData

	for _, shortcut := range shortcuts {
	redoProcess:
		id, profile, err := profiles.GetProfileFromShortcut(shortcut)
		intId, _ := strconv.Atoi(id)

		if profile == "Profile 18" {
			fmt.Println("Skippando profile 18 (work)")
			continue
		}

		if err != nil {
			log.Printf("Erro ao extrair perfil do atalho %s: %v", shortcut, err)
			goto redoProcess
		}

		token, address, refresh, err := browser.GetBrowserData(profile)
		if err != nil {
			log.Printf("Erro ao obter token para o perfil %s: %v", profile, err)
			continue
		}

		profileDataList = append(profileDataList, types.UserQuestData{
			ID: intId,
			Profile: types.ProfileData{
				ID:           intId,
				Profile:      profile,
				Token:        token,
				RefreshToken: refresh,
				Address:      address,
			},
			Standard: nil,
			Premier:  nil,
		})
	}

	sort.Slice(profileDataList, func(i, j int) bool {
		return profileDataList[i].ID < profileDataList[j].ID
	})

	filename := "quests.json"
	if err := saveQuestsToFile(profileDataList, filename); err != nil {
		return fmt.Errorf("Erro ao salvar arquivo %s: %v\n", filename, err)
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

func killChrome() {
	cmd := exec.Command("taskkill", "/IM", "chrome.exe", "/F")
	err := cmd.Run()
	if err == nil {
		time.Sleep(2 * time.Second)
		log.Println("Chrome fechado com sucesso!")
	}
}
