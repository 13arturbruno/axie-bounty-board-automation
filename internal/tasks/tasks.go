package tasks

import (
	"fmt"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"verify-axie-bot-go/internal/types"
	"verify-axie-bot-go/pkg/transactions"
)

func RunVerifyPoints(data types.UserQuestData) {
	points, tickets, err := VerifyPointsTicket(data)
	if err != nil {
		fmt.Printf("conta: %d / ERROR: %s\n", data.Profile.ID, err)
	} else {
		fmt.Printf("Conta: %d / Pontos: %d / Tickets: %d \n", data.Profile.ID, points, tickets)
	}
}

func RunVerifyChecks(data types.UserQuestData) {
	questsStandard := VerifyStandardQuests(data)
	questsPremier := VerifyPremierQuests(data)

	fmt.Printf("Rodando checks para conta: %s - Address: %s \n", data.Profile.ID, data.Profile.Address)
	fmt.Println("STANDARD QUESTS RESULTS:")
	for _, res := range questsStandard {
		fmt.Println(res)
	}
	fmt.Println("----------------------------------")
	if questsPremier != nil {
		fmt.Println("PREMIER QUESTS RESULTS:")
		for _, res := range questsPremier {
			fmt.Println(res)
		}
	}
	fmt.Println("===============================")
}

func RunStartPremier(data types.UserQuestData) {
	result, err := StartPremierBoard(data)
	if err != nil {
		fmt.Printf("Erro ao startar premier para conta: %d - erro: %v \n", data.Profile.ID, err)
	} else {
		fmt.Printf("Premier startado para conta: %d - status: %v \n", data.Profile.ID, result)
	}
}

func RunClaimPremierTickets(data types.UserQuestData) {
	result, err := StartClaimTickets(data)
	if err != nil {
		fmt.Printf("Erro ao claimar ticket para conta: %d - erro: %v \n", data.Profile.ID, err)
	} else {
		fmt.Printf("Claim ticket para conta: %d - status: %v \n", data.Profile.ID, result)
	}
}

func RunClaimAxs(client *ethclient.Client, acc types.Account) {

	if acc.ID < 4 {
		return
	}

	result, err := verifyAxsAvailable(acc)
	if err != nil {
		fmt.Printf("Erro: %v \n", err)
		return
	}

	if err := transactions.ClaimTransaction(client, acc, *result); err != nil {
		log.Printf("Erro ao enviar transação para %s: %v\n", acc, err)
	}
}

func RunSweepAxs(client *ethclient.Client, acc types.Account) {
	if acc.ID == 1 {
		return
	}

	if err := transactions.SweepAxsTransaction(client, acc); err != nil {
		log.Printf("Erro ao enviar AXS: %v\n", err)
	}
}

func RunSweepAxies(client *ethclient.Client, acc types.Account) {
	if acc.ID == 1 { //main account
		return
	}

	axieIDs, err := GetAxieIDs(acc.Address)
	if err != nil {
		log.Printf("Erro ao buscar Axies da conta %d: %v", acc.ID, err)

	}

	if err := transactions.SweepAxiesFromAccount(client, acc, axieIDs); err != nil {
		log.Printf("Erro ao enviar AXS: %v\n", err)
	}
}

func VerifyStandardQuests(data types.UserQuestData) []string {
	if len(data.Standard) == 0 {
		return nil
	}

	var results []string

	for _, quest := range data.Standard {
		result := verifyQuest(data, quest)
		results = append(results, fmt.Sprintf("Quest %s: %s", quest.Type, result))
	}

	return results
}

func VerifyPremierQuests(data types.UserQuestData) []string {
	if data.Premier == nil {
		return nil
	}

	var results []string

	for _, quest := range data.Premier {
		result := verifyQuest(data, quest)
		results = append(results, fmt.Sprintf("Quest %s: %s", quest.Type, result))
	}

	return results
}

func RunIdentifyChecks(data types.ProfileData, results chan<- types.UserQuestData) {

redoProcess:
	standardQuests, _ := identifyQuest(data, "Standard")
	if standardQuests == nil {
		token, refresh, err := refreshTokenUser(data)
		if err == nil {
			data.Token = token
			data.RefreshToken = refresh
			fmt.Printf("token atualizado! Conta: %d \n", data.ID)
			goto redoProcess
		} else {
			fmt.Printf("Erro atualizar token de conta: %d | err:  %s \n", data.ID, err)
		}
	}

	premierQuests, err := identifyQuest(data, "Premier")
	if err != nil {
		premierQuests, _ = initPremierQuest(data)
		fmt.Printf("initPremier feito: %s\n", premierQuests)
	}

	axies, _ := getAxiesData(data)

	userResults := types.UserQuestData{
		ID:       data.ID,
		Profile:  data,
		Standard: standardQuests,
		Premier:  premierQuests,
		Axies:    axies,
	}

	fmt.Printf("Feito para conta %s: %s\n", data.ID, userResults)

	results <- userResults
}
