package main

import (
	"fmt"
	"log"
	"os"
	AtiaInteraction "verify-axie-bot-go/pkg/atia-interation"
	captureuserdata "verify-axie-bot-go/pkg/capture-user-data"
	claimaxs "verify-axie-bot-go/pkg/claim-axs"
	identifyBot "verify-axie-bot-go/pkg/identify-bot"
	populateAccounts "verify-axie-bot-go/pkg/populate-accounts"
	renderQuests "verify-axie-bot-go/pkg/render-quests"
	sendfaucet "verify-axie-bot-go/pkg/send-faucet"
	startPremier "verify-axie-bot-go/pkg/start-premier"
	sweepAxies "verify-axie-bot-go/pkg/sweep-axies"
	sweepAxs "verify-axie-bot-go/pkg/sweep-axs"
	verifyBalances "verify-axie-bot-go/pkg/verify-balances"
	verifyBot "verify-axie-bot-go/pkg/verify-bot"
	verifypremieractions "verify-axie-bot-go/pkg/verify-premier-actions"
)

func main() {
	var err error

	//err = captureusertokensandboxie.Run()
	//if err != nil {
	//	log.Println("Erro:", err)
	//	return
	//}

	//err = captureuserdata.Run()
	//if err != nil {
	//	log.Println("Erro:", err)
	//	return
	//}

	//err = verify_premier_actions.Run()
	//if err != nil {
	//	return
	//}

	//err = verify_points_ticket.Run()
	//if err != nil {
	//	return
	//}

	//err = claim_premier_tickets.Run()
	//if err != nil {
	//	return
	//}

	//err = sweep_axs.Run()
	//if err != nil {
	//	return
	//}

	err = sweepAxies.Run()
	if err != nil {
		return
	}

	//err = verify_bot_browser.Run()
	//if err != nil {
	//	return
	//}

redoProcess:

	fmt.Println("Selecione a feature:")
	fmt.Println("1 - Render Quests")
	fmt.Println("2 - verify bot")
	fmt.Println("3 - atia interaction")
	fmt.Println("4 - verify_premier_actions")
	fmt.Println("5 - capture_user_data")
	fmt.Println("6 - populate accounts")
	fmt.Println("7 - verify-balances")
	fmt.Println("8 - identify-bot")
	fmt.Println("10 - send_faucet")
	fmt.Println("11 - claim-axs")
	fmt.Println("12 - sweep-axs")
	fmt.Println("13 - sweep-axies")
	fmt.Println("19 - start-premier")
	fmt.Println("---------------------")

	var choice int
	fmt.Print("Opção: ")
	_, err = fmt.Scan(&choice)
	if err != nil {
		log.Fatal("Erro ao ler escolha:", err)
		os.Exit(1)
	}

	switch choice {
	case 1:
		fmt.Println("Iniciando fluxo 'Render Quests'...")
		err := renderQuests.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'renderQuests': %v", err)
		}
	case 2:
		fmt.Println("Iniciando fluxo 'Verify Bot'...")
		err := verifyBot.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'verifyBot': %v", err)
		}
	case 3:
		fmt.Println("Iniciando fluxo 'Atia Interaction'...")
		err := AtiaInteraction.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'atiaInteraction': %v", err)
		}
	case 4:
		fmt.Println("Iniciando fluxo 'verify_premier_actions'...")
		err := verifypremieractions.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'verify_premier_actions': %v", err)
		}
	case 5:
		fmt.Println("Iniciando fluxo 'capture_user_data'...")
		err := captureuserdata.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'capture_user_data': %v", err)
		}
	case 6:
		fmt.Println("Iniciando fluxo 'Populate Accounts'...")
		err := populateAccounts.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'populateAccounts': %v", err)
		}
	case 7:
		fmt.Println("Iniciando fluxo 'Verify Balances'...")
		err := verifyBalances.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'verifyBalances': %v", err)
		}
	case 8:
		fmt.Println("Iniciando fluxo 'Identify Quests'...")
		err := identifyBot.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'identifyQuests': %v", err)
		}
	case 19:
		fmt.Println("Iniciando fluxo 'Start Premier'...")
		err := startPremier.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'startPremier': %v", err)
		}
	case 10:
		fmt.Println("Iniciando fluxo 'Send Faucet'...")
		err := sendfaucet.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'send_faucet': %v", err)
		}
	case 11:
		fmt.Println("Iniciando fluxo 'Claim AXS'...")
		err := claimaxs.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'claim-axs': %v", err)
		}
	case 12:
		fmt.Println("Iniciando fluxo 'Claim AXS'...")
		err := sweepAxs.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'claim-axs': %v", err)
		}
	case 13:
		fmt.Println("Iniciando fluxo 'Claim AXS'...")
		err := sweepAxies.Run()
		if err != nil {
			log.Fatalf("Erro ao executar 'claim-axs': %v", err)
		}
	default:
		fmt.Println("Escolha inválida!")
	}

	goto redoProcess

}
