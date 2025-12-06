package browser

import (
	"fmt"
	"github.com/playwright-community/playwright-go"
	"log"
	"os"
)

func GetProfileAccess(page playwright.Page) (string, string, error) {

	token, err := page.Evaluate("() => localStorage.getItem('accessToken')")
	if err != nil {
		return "", "", fmt.Errorf("falha ao recuperar o token: %v", err)
	}

	if token == nil {
		return "", "", fmt.Errorf("nenhum token encontrado no storage")
	}

	address, err := page.Evaluate("() => localStorage.getItem('currentAddress')")
	if err != nil {
		return "", "", fmt.Errorf("falha ao recuperar o address: %v", err)
	}

	if address == nil {
		return "", "", fmt.Errorf("nenhum address encontrado no storage")
	}

	file, err := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Erro ao abrir o arquivo:", err)
	}
	defer file.Close()

	logger := log.New(file, "LOG: ", log.Ldate|log.Ltime|log.Lshortfile)
	logger.Println("address:", address)
	logger.Println("token:", token)

	return token.(string), address.(string), nil
}
