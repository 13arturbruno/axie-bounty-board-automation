package verify_balances

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math"
	"math/big"
	"os"
	"sort"
	"strings"
	"sync"
	"verify-axie-bot-go/internal/constants"
	myTypes "verify-axie-bot-go/internal/types"
)

type WalletBalance struct {
	Id               int     `json:"id"`
	Address          string  `json:"address"`
	RonBalance       float64 `json:"ronBalance"`
	AxsBalance       float64 `json:"axsBalance"`
	AxiesQuantity    float64 `json:"axiesQuantity"`
	CocochocoBalance float64 `json:"cocochocoBalance"`
}

func Run() error {
	fileData, err := os.ReadFile("quests.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []myTypes.UserQuestData
	err = json.Unmarshal(fileData, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	client, err := ethclient.Dial(constants.RoninRPC)
	if err != nil {
		return fmt.Errorf("erro ao conectar à rede Ronin: %v", err)
	}
	defer client.Close()

	var wg sync.WaitGroup
	var mu sync.Mutex

	var results []WalletBalance

	for _, account := range accounts {
		wg.Add(1)

		go func(acc myTypes.UserQuestData) {
			defer wg.Done()

			ronBalance, err := getRonBalance(client, acc.Profile.Address)
			if err != nil {
				log.Printf("Erro ao obter saldo de RON para %s: %v", acc.Profile.ID, err)
				return
			}
			ronBalanceFloat, _ := ronBalance.Float64()
			ronBalanceFloat = math.Round(ronBalanceFloat*100) / 100

			axsBalance, err := getAxsBalance(client, acc.Profile.Address)
			if err != nil {
				log.Printf("Erro ao obter saldo de RON para %s: %v", acc.Profile.ID, err)
				return
			}
			axsBalanceFloat, _ := axsBalance.Float64()
			axsBalanceFloat = math.Round(axsBalanceFloat*100) / 100

			axiesQuantity, err := getAxsBalance(client, acc.Profile.Address)
			if err != nil {
				log.Printf("Erro ao obter saldo de RON para %s: %v", acc.Profile.ID, err)
				return
			}
			axiesQuantityFloat, _ := axiesQuantity.Float64()

			tokenID := big.NewInt(1)
			balance, err := getERC1155Balance(client, constants.CocochocoContract, account.Profile.Address, tokenID)
			if err != nil {
				log.Fatalf("Erro ao obter saldo: %v", err)
			}

			cocoBalanceFloat, _ := balance.Float64()

			walletBalance := WalletBalance{
				Id:               acc.Profile.ID,
				Address:          acc.Profile.Address,
				RonBalance:       ronBalanceFloat,
				AxsBalance:       axsBalanceFloat,
				CocochocoBalance: cocoBalanceFloat,
				AxiesQuantity:    axiesQuantityFloat,
			}

			mu.Lock()
			results = append(results, walletBalance)
			mu.Unlock()

		}(account)
	}

	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		return results[i].Id < results[j].Id
	})

	var totalAxs float64
	for _, wallet := range results {
		totalAxs += wallet.AxsBalance
	}
	fmt.Printf("Total de AXS: %.2f\n", totalAxs)

	file, err := os.OpenFile("balances.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatalf("Erro ao criar arquivo JSON: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(results)
	if err != nil {
		log.Fatalf("Erro ao salvar JSON: %v", err)
	}

	fmt.Printf("Dados salvos em %s\n", "balances.json")

	return nil
}

func getRonBalance(client *ethclient.Client, address string) (*big.Float, error) {
	account := common.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return nil, err
	}
	ronBalance := new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(1e18))
	return ronBalance, nil
}

func getAxsBalance(client *ethclient.Client, address string) (*big.Float, error) {
	account := common.HexToAddress(address)

	axsAddress := common.HexToAddress(constants.AxsContract)
	axsABIParsed, err := abi.JSON(strings.NewReader(constants.AxsABI))
	if err != nil {
		return nil, err
	}

	data, err := axsABIParsed.Pack("balanceOf", account)
	if err != nil {
		return nil, err
	}

	result, err := client.CallContract(context.Background(), ethereum.CallMsg{
		To:   &axsAddress,
		Data: data,
	}, nil)
	if err != nil {
		return nil, err
	}

	var balance *big.Int
	err = axsABIParsed.UnpackIntoInterface(&balance, "balanceOf", result)
	if err != nil {
		return nil, err
	}

	axsBalance := new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(1e18))
	return axsBalance, nil
}

func getERC1155Balance(client *ethclient.Client, contractAddress string, accountAddress string, tokenID *big.Int) (*big.Int, error) {
	parsedABI, err := abi.JSON(strings.NewReader(constants.ERC1155ABI))
	if err != nil {
		return nil, err
	}

	contract := common.HexToAddress(contractAddress)
	account := common.HexToAddress(accountAddress)

	data, err := parsedABI.Pack("balanceOf", account, tokenID)
	if err != nil {
		return nil, err
	}

	callMsg := ethereum.CallMsg{
		To:   &contract,
		Data: data,
	}

	result, err := client.CallContract(context.Background(), callMsg, nil)
	if err != nil {
		return nil, err
	}

	var balance *big.Int
	err = parsedABI.UnpackIntoInterface(&balance, "balanceOf", result)
	if err != nil {
		return nil, err
	}

	return balance, nil
}
