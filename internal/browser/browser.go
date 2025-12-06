package browser

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/playwright-community/playwright-go"
	"github.com/tebeka/selenium"
	"log"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

func GetBrowserDataPlaywright(profile string) (string, string, error) {

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	userDataDir := os.Getenv("USER_DATA_DIR")

	pw, err := playwright.Run()
	if err != nil {
		return "", "", fmt.Errorf("falha ao iniciar Playwright: %v", err)
	}
	defer pw.Stop()

	profileArgs := fmt.Sprintf("--profile-directory=%s", profile)
	args := []string{profileArgs}
	browser, err := pw.Chromium.LaunchPersistentContext(
		userDataDir,
		playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless: playwright.Bool(false),
			Args:     args,
			Viewport: &playwright.Size{Width: 1, Height: 1},
			Screen:   &playwright.Size{Width: 1, Height: 1},
		},
	)
	if err != nil {
		return "", "", fmt.Errorf("falha ao iniciar o navegador: %v", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return "", "", fmt.Errorf("falha ao criar nova página: %v", err)
	}

	if _, err := page.Goto("https://app.axieinfinity.com/daily-bounty-board/"); err != nil {
		return "", "", fmt.Errorf("falha ao acessar o site: %v", err)
	}

	token, address, err := GetProfileAccess(page)
	if err != nil {
		return "", "", fmt.Errorf("falha ao recuperar dados de acesso: %v", err)
	}

	defer browser.Close()

	return token, address, nil
}

func GetBrowserData(profile string) (string, string, string, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	userDataDir := os.Getenv("USER_DATA_DIR")

	fmt.Printf("Startando... profile: %s \n", profile)

	port := 9601

	chromeDriverPath := os.Getenv("CHROMEDRIVER_DIR")

	service, err := selenium.NewChromeDriverService(chromeDriverPath, port)
	if err != nil {
		log.Fatalf("Erro ao iniciar o ChromeDriver: %v", err)
	}
	defer service.Stop()

	caps := selenium.Capabilities{
		"browserName": "chrome",
		"goog:chromeOptions": map[string]interface{}{
			"args": []string{
				"--no-sandbox",
				"--headless",
				"--disable-gpu",
				"--disable-extensions",
				"--disable-dev-shm-usage",
				"--remote-debugging-port=9222",
				fmt.Sprintf("--user-data-dir=%s", userDataDir),
				fmt.Sprintf("--profile-directory=%s", profile),
			},
		},
	}

	driver, err := selenium.NewRemote(caps, fmt.Sprintf("http://localhost:%d/wd/hub", port))
	if err != nil {
		return "", "", "", fmt.Errorf("erro ao iniciar o navegador: %v", err)
	}
	defer driver.Quit()

	if err := driver.Get("https://app.axieinfinity.com/daily-bounty-board/"); err != nil {
		return "", "", "", fmt.Errorf("erro ao acessar a página: %v", err)
	}

	time.Sleep(3 * time.Second)

	tokenRaw, err := driver.ExecuteScript("return localStorage.getItem('accessToken');", nil)
	if err != nil {
		return "", "", "", fmt.Errorf("falha ao recuperar o token: %v", err)
	}

	var token string
	if tokenRaw == nil {
		return "", "", "", fmt.Errorf("nenhum token encontrado no storage")
	} else {
		token = tokenRaw.(string)
	}

	refreshRaw, err := driver.ExecuteScript("return localStorage.getItem('refreshToken');", nil)
	if err != nil {
		return "", "", "", fmt.Errorf("falha ao recuperar o refreshToken: %v", err)
	}

	var refresh string
	if refreshRaw == nil {
		return "", "", "", fmt.Errorf("nenhum token encontrado no storage")
	} else {
		refresh = refreshRaw.(string)
	}

	addressRaw, err := driver.ExecuteScript("return localStorage.getItem('currentAddress');", nil)
	if err != nil {
		return "", "", "", fmt.Errorf("falha ao recuperar o address: %v", err)
	}

	addressStr, ok := addressRaw.(string)
	if !ok {
		return "", "", "", fmt.Errorf("falha ao converter address para string")
	}

	address := strings.Trim(addressStr, `"`)

	return token, address, refresh, nil
}

func StartVerify(profile string) error {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	userDataDir := os.Getenv("USER_DATA_DIR")

	port := 9515 + time.Now().Nanosecond()%100

	fmt.Printf("Startando... profile: %s na porta: %d\n", profile, port)

	chromeDriverPath := "C:\\Users\\Artur\\Documents\\chromedriver-win64\\chromedriver-win64\\chromedriver.exe"

	service, err := selenium.NewChromeDriverService(chromeDriverPath, port)
	if err != nil {
		log.Fatalf("Erro ao iniciar o ChromeDriver: %v", err)
	}
	defer service.Stop()

	caps := selenium.Capabilities{
		"browserName": "chrome",
		"goog:chromeOptions": map[string]interface{}{
			"args": []string{
				fmt.Sprintf("--user-data-dir=%s", userDataDir),
				fmt.Sprintf("--profile-directory=%s", profile),
			},
		},
	}

	driver, err := selenium.NewRemote(caps, fmt.Sprintf("http://localhost:%d/wd/hub", port))
	if err != nil {
		log.Fatalf("erro ao iniciar o navegador: %v", err)
	}
	log.Println("Conectado ao WebDriver com sucesso!")
	defer driver.Quit()

	log.Println("Acessando a página...")
	if err := driver.Get("https://app.axieinfinity.com/daily-bounty-board/"); err != nil {
		log.Fatalf("Erro ao acessar a página: %v", err)
	}

	waitForPageLoad(driver)

	log.Println("Procurando botão...")
	button, err := driver.FindElement(selenium.ByCSSSelector, "button.button-module_button__Z331g.button-module_intent-default__f1RNz.button-module_size-default__caw9O.button-module_variant-outlined__npN14.button-module_bold__yXC-A")
	if err != nil {
		log.Fatalf("erro ao localizar o botão: %v", err)
	}

	if err := button.Click(); err != nil {
		return fmt.Errorf("erro ao clicar no botão: %v", err)
	}

	log.Println("Botão clicado com sucesso!")

	return nil
}

func waitForPageLoad(driver selenium.WebDriver) {
	// Esperar até que o documento esteja completamente carregado
	log.Println("Aguardando o carregamento completo da página...")
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-timeout:
			log.Fatal("Timeout: A página não carregou a tempo!")
			return
		case <-ticker.C:
			// Verifica o estado de carregamento da página
			readyState, err := driver.ExecuteScript("return document.readyState;", nil)
			if err != nil {
				log.Fatalf("Erro ao obter o estado de carregamento: %v", err)
				return
			}
			if readyState == "complete" {
				log.Println("Página carregada com sucesso!")
				return
			}
		}
	}
}

func killChromedriverProcess() {
	// Obter o PID do processo do chromedriver
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq chromedriver.exe")
	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Erro ao obter a lista de processos: %v\n", err)
		return
	}

	// Verificar se o chromedriver está em execução
	if len(output) > 0 {
		// Tentar matar o processo
		cmd = exec.Command("taskkill", "/F", "/IM", "chromedriver.exe")
		err := cmd.Run()
		if err != nil {
			fmt.Printf("Erro ao matar o processo do chromedriver: %v\n", err)
		} else {
			fmt.Println("Processo do chromedriver fechado com sucesso!")
		}
	} else {
		fmt.Println("O processo do chromedriver não está em execução.")
	}
}

func getAvailablePort(start int) int {
	for port := start; port < start+100; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err == nil {
			ln.Close()
			return port
		}
	}
	log.Fatal("Nenhuma porta disponível encontrada")
	return 0
}

func killChrome() {
	cmd := exec.Command("taskkill", "/IM", "chrome.exe", "/F")
	err := cmd.Run()
	if err == nil {
		time.Sleep(3 * time.Second)
		log.Println("Chrome fechado com sucesso!")
	}
}
