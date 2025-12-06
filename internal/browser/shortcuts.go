package browser

import (
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"path/filepath"
)

// GetShortcuts recupera os shortcuts
func GetShortcuts() ([]string, error) {

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar o arquivo .env: %v", err)
	}

	shortcutsDirectory := os.Getenv("SHORTCUTS_DIR")

	var shortcuts []string

	err = filepath.Walk(shortcutsDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			fmt.Println("Erro ao acessar o diretorio:", err)
			return err
		}

		if filepath.Ext(path) == ".lnk" {
			shortcuts = append(shortcuts, path)
		}
		return nil
	})
	if err != nil {
		fmt.Println("Erro ao percorrer o diretório:", err)
		return nil, err
	}

	fmt.Println("Atalhos encontrados:", len(shortcuts))

	return shortcuts, nil
}
