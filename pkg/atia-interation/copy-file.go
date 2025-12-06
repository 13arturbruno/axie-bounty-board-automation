package atia_interation

import (
	"fmt"
	"io"
	"os"
)

func copyFile(src, dest string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("erro ao abrir o arquivo original: %v", err)
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("erro ao criar o arquivo de destino: %v", err)
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return fmt.Errorf("erro ao copiar o conteúdo do arquivo: %v", err)
	}

	return nil
}
