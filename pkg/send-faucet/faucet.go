package send_faucet

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
	"log"
	"math/big"
	"os"
	"strings"
	"verify-axie-bot-go/internal/constants"
	myTypes "verify-axie-bot-go/internal/types"
)

func Run() error {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar arquivo .env: %v", err)
	}

	privateKeyHex := os.Getenv("PRIVATE_KEY_HEX")
	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(privateKeyHex, "0x"))
	if err != nil {
		log.Fatalf("Erro ao carregar chave privada: %v", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatalf("Erro ao converter chave pública para ECDSA")
	}
	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("Endereço gerado: %s\n", address.Hex())

	client, err := ethclient.Dial(constants.RoninRPC)
	if err != nil {
		log.Fatalf("Erro ao conectar ao RPC: %v", err)
	}

	ronAmount := 0.15
	ronAmountInWei := new(big.Int)
	ronAmountInWei.SetString(fmt.Sprintf("%f", ronAmount*1e18), 10) // Convertendo para wei como string (ajustar precisão)
	fmt.Printf("Valor a ser enviado (em wei): %s\n", ronAmountInWei.String())

	fileDataPayments, err := os.ReadFile("paymentAccounts.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var payments []myTypes.Account
	err = json.Unmarshal(fileDataPayments, &payments)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	for _, recipient := range payments {

		toAddress := common.HexToAddress(recipient.Address)

		nonce, err := client.PendingNonceAt(context.Background(), address)
		if err != nil {
			log.Fatalf("Erro ao obter nonce: %v", err)
		}

		gasPrice, err := client.SuggestGasPrice(context.Background())
		if err != nil {
			log.Fatalf("Erro ao sugerir preço de gás: %v", err)
		}

		msg := ethereum.CallMsg{
			To:    &toAddress,
			From:  address,
			Value: ronAmountInWei,
		}

		// Estimar o limite de gás
		gasLimit, err := client.EstimateGas(context.Background(), msg)
		if err != nil {
			log.Fatalf("Erro ao estimar limite de gás: %v", err)
		}

		tx := types.NewTransaction(
			nonce,
			common.HexToAddress(recipient.Address),
			ronAmountInWei,
			gasLimit,
			gasPrice,
			nil,
		)

		chainID, err := client.ChainID(context.Background())
		if err != nil {
			log.Fatalf("Erro ao obter o ChainID: %v", err)
		}

		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
		if err != nil {
			log.Fatalf("Erro ao assinar a transação: %v", err)
		}

		err = client.SendTransaction(context.Background(), signedTx)
		if err != nil {
			log.Fatalf("Erro ao enviar a transação: %v", err)
		}

		fmt.Printf("%fRON enviado para: %s\n", ronAmount, recipient)
	}

	fmt.Println("===================================")
	fmt.Println("Todas as tarefas foram concluídas.")

	return nil
}
