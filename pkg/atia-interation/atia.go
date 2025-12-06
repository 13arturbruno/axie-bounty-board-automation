package atia_interation

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum/ethclient"
	"os"
	"strings"
	"verify-axie-bot-go/internal/constants"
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

	fileDataPayments, err := os.ReadFile("accounts.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var payments []types.Account
	err = json.Unmarshal(fileDataPayments, &payments)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	client, err := ethclient.Dial("https://api.roninchain.com/rpc")
	if err != nil {
		return fmt.Errorf("erro ao conectar à rede Ronin: %v", err)
	}
	defer client.Close()

	var accountIndex int = 0

	for _, payment := range payments {
		fmt.Printf("conta pagante: %s\n", payment.User)

		for accountIndex < len(accounts) {
			account := accounts[accountIndex]

			err := processPaymentAtia(client, account, payment)
			if err != nil {
				if errors.Is(err, constants.ErrAssinatura) {
					fmt.Println("Erro de assinatura, passando para o próximo pagamento...")
					break
				} else if strings.Contains(err.Error(), "insufficient funds for gas") {
					fmt.Println("Erro de insufficient funds for gas, passando para o próximo pagamento...")
					break
				} else {
					fmt.Println("Erro:", err)
				}
			} else {
				accountIndex++
			}

		}

		if accountIndex >= len(accounts) {
			break
		}
	}

	fmt.Println("===================================")
	fmt.Println("Todas os Atias foram concluídos.")

	return nil
}
