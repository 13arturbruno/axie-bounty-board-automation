package feed_coco

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum"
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

	contractAddress := common.HexToAddress(constants.FeedCocoContract)

	axieId := fmt.Sprintf("%064x", big.NewInt(account.AxieToFeed))
	consumableId := fmt.Sprintf("%064x", big.NewInt(1))
	amount := fmt.Sprintf("%064x", big.NewInt(1))

	data := constants.FeedCocoFunctionSelector + axieId + consumableId + amount

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Printf("erro ao obter nonce da conta: %v", err)
		return err
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Printf("Erro ao obter gas price: %v", err)
		return err
	}

	msg := ethereum.CallMsg{
		From:     fromAddress,
		To:       &contractAddress,
		GasPrice: gasPrice,
		Data:     common.FromHex(data),
	}

	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		gasLimit = 70000
	}

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, common.FromHex(data))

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

func waitForTransactionReceipt(client *ethclient.Client, txHash common.Hash) (*types.Receipt, error) {
	for {
		receipt, err := client.TransactionReceipt(context.Background(), txHash)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		return receipt, nil
	}
}
