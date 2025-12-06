package feed_coco

import (
	"encoding/json"
	"fmt"
	myTypes "verify-axie-bot-go/internal/types"

	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"os"
	"sync"
)

func Run() error {
	fmt.Println("===================================")
	fmt.Println("Starting Feed Axies")
	fmt.Println("===================================")

	fileData, err := os.ReadFile("data.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []myTypes.Account
	err = json.Unmarshal(fileData, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	client, err := ethclient.Dial("https://api.roninchain.com/rpc")
	if err != nil {
		return fmt.Errorf("erro ao conectar à rede Ronin: %v", err)
	}
	defer client.Close()

	var wg sync.WaitGroup
	for _, account := range accounts {
		wg.Add(1)
		go func(acc myTypes.Account) {
			defer wg.Done()
			if err := sendTransaction(client, acc); err != nil {
				log.Printf("Erro ao enviar transação para %s: %v\n", acc, err)
			}
		}(account)
	}
	wg.Wait()

	fmt.Println("===================================")
	fmt.Println("Todos os Axies foram alimentados")

	return nil
}
