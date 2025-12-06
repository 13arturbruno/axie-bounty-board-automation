package populate_accounts

import (
	"encoding/json"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/xuri/excelize/v2"
	"log"
	"os"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar arquivo .env: %v", err)
	}

	spreadSheetDir := os.Getenv("SPREADSHEET_DIR")

	f, err := excelize.OpenFile(spreadSheetDir + "/ACCOUNTS AIRDROS.xlsx")
	if err != nil {
		log.Fatalf("Erro ao abrir a planilha: %v", err)
	}

	sheetName := "accounts"
	rows, err := f.GetRows(sheetName)
	if err != nil {
		log.Fatalf("Erro ao obter as linhas da planilha: %v", err)
	}

	if len(rows) == 0 {
		log.Fatalf("A planilha está vazia")
	}

	totalColumns := 5

	var accounts []types.Account
	for i, row := range rows {
		if i == 0 {
			//default account
			continue
		}

		if len(row) < totalColumns {
			for len(row) < totalColumns {
				row = append(row, "")
			}
		}

		account := types.Account{
			ID:         i + 1,
			User:       row[0],
			Email:      row[1],
			Address:    row[2],
			Password:   row[3],
			PrivateKey: row[4],
		}

		accounts = append(accounts, account)
	}

	jsonData, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		log.Fatalf("Erro ao gerar JSON: %v", err)
	}

	fmt.Println(string(jsonData))

	file, err := os.OpenFile("accounts.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Erro ao abrir o arquivo:", err)
	}
	defer file.Close()

	_, err = file.Write(jsonData)
	if err != nil {
		log.Fatalf("Erro ao escrever no arquivo: %v", err)
	}

	return nil
}
