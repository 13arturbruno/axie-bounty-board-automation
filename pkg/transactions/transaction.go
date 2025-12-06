package transactions

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"log"
	"math/big"
	"strings"
	"time"
	constants "verify-axie-bot-go/internal/constants"

	myTypes "verify-axie-bot-go/internal/types"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func ClaimTransaction(client *ethclient.Client, account myTypes.Account, result myTypes.ClaimAxsResponse) error {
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

	contractAddress := common.HexToAddress(constants.RewardDistributorProxyForAxieQuest)

	reward := struct {
		Recipient   common.Address
		Token       common.Address
		TotalAmount *big.Int
		ValidFrom   *big.Int
		Nonce       *big.Int
	}{
		Recipient:   fromAddress,
		Token:       common.HexToAddress(result.TokenAddress),
		TotalAmount: big.NewInt(result.TotalAmount),
		ValidFrom:   big.NewInt(result.ValidFrom),
		Nonce:       big.NewInt(int64(result.Nonce)),
	}

	//signature := []byte(result.Signature)
	signatureHex := strings.TrimPrefix(result.Signature, "0x")
	signature, err := hex.DecodeString(signatureHex)
	if err != nil {
		return fmt.Errorf("erro ao decodificar a assinatura: %v", err)
	}

	parsedABI, err := abi.JSON(strings.NewReader(constants.ClaimRewardABI))
	if err != nil {
		log.Printf("Erro ao analisar o ABI: %v", err)
		return err
	}

	data, err := parsedABI.Pack("claimReward", reward, signature)
	if err != nil {
		log.Printf("Erro ao empacotar dados para claimReward: %v", err)
		return err
	}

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

func SweepAxsTransaction(client *ethclient.Client, account myTypes.Account) error {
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

	contractAddress := common.HexToAddress(constants.AxsContract)

	toAddress := common.HexToAddress(constants.MyVaultAddress)

	axsBalance, err := getAxsBalance(client, account.Address)
	if err != nil {
		log.Printf("Erro ao obter saldo de RON para %d: %v", account.ID, err)
		return err
	}
	axsBalanceWei := new(big.Int)
	axsBalance.Mul(axsBalance, big.NewFloat(1e18)).Int(axsBalanceWei)

	if axsBalanceWei.Cmp(big.NewInt(0)) == 0 {
		log.Printf("Sem saldo AXS para conta %d", account.ID)
		return nil
	}

	parsedABI, err := abi.JSON(strings.NewReader(constants.AxsABI))
	if err != nil {
		log.Printf("Erro ao parsear ABI do AXS: %v", err)
		return err
	}

	inputData, err := parsedABI.Pack("transfer", toAddress, axsBalanceWei)
	if err != nil {
		log.Printf("Erro ao empacotar chamada transfer: %v", err)
		return err
	}

	msg := ethereum.CallMsg{
		To:   &contractAddress,
		From: fromAddress,
		Data: inputData,
	}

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

	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		gasLimit = 70000
	}

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, inputData)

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
		log.Printf("Conta %d:  status: %d  address: %s", account.ID, receipt.Status, account.Address)
	}

	return nil
}

func SweepAxiesFromAccount(client *ethclient.Client, account myTypes.Account, axieIDs []*big.Int) error {

	if account.PrivateKey == "" {
		return errors.New("sem privateKey")
	}

	privateKeyHex := strings.TrimPrefix(account.PrivateKey, "0x")
	privateKey, _ := crypto.HexToECDSA(privateKeyHex)

	public := privateKey.Public().(*ecdsa.PublicKey)
	fromAddress := crypto.PubkeyToAddress(*public)

	toAddress := common.HexToAddress(constants.MyVaultAddress)

	for _, axieID := range axieIDs {
		err := TransferAxie(client, privateKey, fromAddress, toAddress, axieID)
		if err != nil {
			log.Printf("[ERRO] Falhou ao transferir Axie %s da conta %d: %v", axieID.String(), account.ID, err)
		} else {
			log.Printf("[OK] Axie %s transferido da conta %d", axieID.String(), account.ID)
		}
	}

	return nil
}

func TransferAxie(client *ethclient.Client, privateKey *ecdsa.PrivateKey, from common.Address, to common.Address, tokenId *big.Int) error {
	contractAddress := common.HexToAddress(constants.AxieContract)

	parsedABI, err := abi.JSON(strings.NewReader(constants.AxieABI))
	if err != nil {
		return err
	}

	input, err := parsedABI.Pack("safeTransferFrom", from, to, tokenId)
	if err != nil {
		return err
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return err
	}

	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		return err
	}

	gasPrice, _ := client.SuggestGasPrice(context.Background())

	msg := ethereum.CallMsg{
		From: from,
		To:   &contractAddress,
		Data: input,
	}

	gasLimit, err := client.EstimateGas(context.Background(), msg)
	if err != nil {
		gasLimit = 200000 // NFT geralmente precisa de mais gas
	}

	tx := types.NewTransaction(nonce, contractAddress, big.NewInt(0), gasLimit, gasPrice, input)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return err
	}

	return client.SendTransaction(context.Background(), signedTx)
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
