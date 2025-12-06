package atia_interation

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/joho/godotenv"
	"log"
	"math/big"
	"strings"
	"time"
	"verify-axie-bot-go/internal/constants"

	myTypes "verify-axie-bot-go/internal/types"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Função para enviar uma transação
func sendTransaction(client *ethclient.Client, account myTypes.Account) error {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Erro ao carregar o arquivo .env: %v", err)
		return err
	}

	//privateKeyHex := os.Getenv("PRIVATE_KEY_HEX")

	if account.PrivateKey == "" {
		return errors.New("sem privateKey")
	}

	privateKeyHex := strings.TrimPrefix(account.PrivateKey, "0x")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Printf("erro ao converter privateKey da conta %v", err)
		return err
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Printf("erro ao obter publicKey da conta")
		return err
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	contractAddress := common.HexToAddress(constants.AtiaBlessingContract)
	contractABI, err := abi.JSON(strings.NewReader(constants.AtiaBlessingAbi))
	if err != nil {
		log.Printf("Erro ao analisar ABI: %v", err)
		return err
	}

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Printf("erro ao obter nonce da conta: %v", err)
		return err
	}

	data, err := contractABI.Pack("activateStreak", common.HexToAddress(account.Address))
	if err != nil {
		log.Printf("Erro ao codificar dados da transação: %v", err)
		return err
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Printf("Erro ao obter gas price: %v", err)
		return err
	}

	msg := ethereum.CallMsg{
		From:     common.HexToAddress(account.Address),
		To:       &contractAddress,
		GasPrice: gasPrice,
		Data:     data,
	}

	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		gasLimit = 100000
	}

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, data)

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Printf("Erro ao obter ChainID: %v", err)
		return err
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Printf("Erro ao assinar a transação: %v", err)
		return err
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Printf("Erro ao enviar a transação: %v", err)
		return err
	}

	receipt, err := waitForTransactionReceipt(client, signedTx.Hash())
	if err != nil {
		log.Printf("Erro ao aguardar a transação ser confirmada: %v", err)
	} else {
		log.Printf("Transação confirmada para a conta %s:  status: %s  address: %s", account.User, receipt.Status, account.Address)
	}

	return nil
}

// Função para enviar uma transação
func processPaymentAtia(client *ethclient.Client, account myTypes.UserQuestData, payment myTypes.Account) error {
	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("erro ao carregar o arquivo .env: %v", err)
	}

	if payment.PrivateKey == "" {
		return fmt.Errorf("sem private key para: %s", payment.User)
	}

	privateKeyHex := strings.TrimPrefix(payment.PrivateKey, "0x")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return fmt.Errorf("erro ao converter privateKey da conta %v", payment.User)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return fmt.Errorf("erro ao obter publicKey da conta")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	contractAddress := common.HexToAddress(constants.AtiaBlessingContract)
	contractABI, err := abi.JSON(strings.NewReader(constants.AtiaBlessingAbi))
	if err != nil {
		return fmt.Errorf("erro ao analisar ABI: %v", err)
	}

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return fmt.Errorf("erro ao obter nonce da conta: %v", err)
	}

	data, err := contractABI.Pack("activateStreak", common.HexToAddress(account.Profile.Address))
	if err != nil {
		return fmt.Errorf("erro ao codificar dados da transação: %v", err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return fmt.Errorf("erro ao obter gas price: %v", err)
	}

	msg := ethereum.CallMsg{
		From:     common.HexToAddress(payment.Address),
		To:       &contractAddress,
		GasPrice: gasPrice,
		Data:     data,
	}

	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		gasLimit = 100000
	}

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, data)

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return fmt.Errorf("erro ao obter ChainID: %v", err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return fmt.Errorf("erro ao assinar a transação: %v", err)
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return fmt.Errorf("erro ao enviar a transação: %v", err)
	}

	receipt, err := waitForTransactionReceipt(client, signedTx.Hash())
	if err != nil {
		return err
	} else {
		log.Printf("Transação confirmada para a conta %s:  status: %s  address: %s", account.Profile.ID, receipt.Status, account.Profile.Address)
	}

	return nil
}

func waitForTransactionReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		if receipt.Status == 0 {
			return nil, constants.ErrAssinatura
		}

		return receipt, nil
	}
}
