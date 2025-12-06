package main

import (
	"fmt"
	"log"
	atia_interation "verify-axie-bot-go/pkg/atia-interation"
	claim_premier_tickets "verify-axie-bot-go/pkg/claim-premier-tickets"
	identify_bot "verify-axie-bot-go/pkg/identify-bot"
	render_quests "verify-axie-bot-go/pkg/render-quests"
	verify_bot "verify-axie-bot-go/pkg/verify-bot"
	verify_points_ticket "verify-axie-bot-go/pkg/verify-points-ticket"
	verify_premier_actions "verify-axie-bot-go/pkg/verify-premier-actions"
)

func main() {
	var err error

	//fmt.Println("Iniciando fluxo 'capture_user_data'...")
	//err = capture_user_data.Run()
	//if err != nil {
	//	log.Println("Erro:", err)
	//	return
	//}
	//fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'identify_bot'...")
	err = identify_bot.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'verify_points_ticket'...")
	err = verify_points_ticket.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'claim_premier_tickets'...")
	err = claim_premier_tickets.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'verify_bot'...")
	err = verify_bot.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'atia_interation'...")
	err = atia_interation.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'identify_bot'...")
	err = identify_bot.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'verify_premier_actions'...")
	err = verify_premier_actions.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")

	fmt.Println("Iniciando fluxo 'render_quests'...")
	err = render_quests.Run()
	if err != nil {
		log.Println("Erro:", err)
		return
	}
	fmt.Println("==============================")
}
