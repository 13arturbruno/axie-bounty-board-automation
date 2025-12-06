package capture_user_data

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar arquivo .env: %v", err)
	}

	sandBoxDir := os.Getenv("SANDBOX_DIR")

	entries, err := os.ReadDir(sandBoxDir)
	if err != nil {
		return fmt.Errorf("erro ao ler diretório base: %w", err)
	}

	var profileDataList []types.UserQuestData

	for _, entry := range entries {
		if entry.IsDir() && isNumeric(entry.Name()) {
			instanceID := entry.Name()
			jsonPath := filepath.Join(
				sandBoxDir,
				instanceID,
				"user",
				"current",
				"AppData",
				"LocalLow",
				"Sky Mavis",
				"AxieInfinity-Origins",
				"production_login.json",
			)

			dataBytes, err := os.ReadFile(jsonPath)
			if err != nil {
				fmt.Printf("Aviso: não foi possível ler %s: %v\n", jsonPath, err)
				continue
			}

			var data map[string]interface{}
			err = json.Unmarshal(dataBytes, &data)
			if err != nil {
				fmt.Printf("Aviso: JSON inválido em %s: %v\n", jsonPath, err)
				continue
			}

			token, ok := data["accessToken"].(string)
			if !ok {
				fmt.Printf("Aviso: campo 'accessToken' não encontrado ou inválido em %s\n", jsonPath)
				continue
			}

			refreshToken, ok := data["refreshToken"].(string)
			if !ok {
				fmt.Printf("Aviso: campo 'refreshToken' não encontrado ou inválido em %s\n", jsonPath)
				continue
			}

			payload, ok := data["payload"].(map[string]interface{})
			if !ok {
				fmt.Printf("Aviso: campo 'payload' não encontrado ou inválido em %s\n", jsonPath)
				continue
			}

			address, ok := payload["roninAddress"].(string)
			if !ok {
				fmt.Printf("Aviso: campo 'roninAddress' não encontrado ou inválido em %s\n", jsonPath)
				continue
			}

			intId, _ := strconv.Atoi(instanceID)

			profileDataList = append(profileDataList, types.UserQuestData{
				ID: intId,
				Profile: types.ProfileData{
					ID:           intId,
					Profile:      "",
					Token:        token,
					RefreshToken: refreshToken,
					Address:      address,
				},
				Axies:    types.AxiesResult{},
				Standard: nil,
				Premier:  nil,
			})
		}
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

func isNumeric(str string) bool {
	for _, c := range str {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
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
