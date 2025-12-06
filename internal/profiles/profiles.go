package profiles

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func CoInitializeWithRetry() error {
	var err error
	for i := 0; i < 3; i++ {
		err = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
		if err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond) // Aguarda meio segundo antes de tentar novamente
	}
	return fmt.Errorf("falha ao inicializar OLE após 3 tentativas: %v", err)
}

func ExtractPrefixFromShortcutPath(shortcutPath string) string {
	filename := strings.TrimSuffix(filepath.Base(shortcutPath), filepath.Ext(shortcutPath))

	if spaceIndex := strings.Index(filename, " - "); spaceIndex != -1 {
		return filename[:spaceIndex]
	}

	return ""
}

func GetProfileFromShortcut(shortcutPath string) (string, string, error) {

	err := CoInitializeWithRetry()
	if err != nil {
		return "", "", err
	}
	defer ole.CoUninitialize()

	shellObj, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return "", "", fmt.Errorf("falha ao criar objeto WScript.Shell: %v", err)
	}
	defer shellObj.Release()

	shell, err := shellObj.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return "", "", fmt.Errorf("falha ao criar interface WScript.Shell: %v", err)
	}
	defer shell.Release()

	shortcut, err := oleutil.CallMethod(shell, "CreateShortcut", shortcutPath)
	if err != nil {
		return "", "", fmt.Errorf("falha ao abrir o atalho: %v", err)
	}
	defer shortcut.Clear()

	arguments := oleutil.MustGetProperty(shortcut.ToIDispatch(), "Arguments").ToString()
	profileFlag := "--profile-directory="
	if start := strings.Index(arguments, profileFlag); start != -1 {
		start += len(profileFlag)
		startQuote := strings.Index(arguments[start:], `"`) + start
		if startQuote == -1 {
			return "", "", fmt.Errorf("não foi possível encontrar aspas duplas após '--profile-directory='")
		}

		endQuote := strings.Index(arguments[startQuote+1:], `"`) + startQuote + 1
		if endQuote == -1 {
			return "", "", fmt.Errorf("não foi possível encontrar a segunda aspa para fechar o valor do perfil")
		}

		profileName := arguments[startQuote+1 : endQuote]
		prefix := ExtractPrefixFromShortcutPath(shortcutPath)

		return prefix, profileName, nil
	}

	return "", "", fmt.Errorf("perfil não encontrado no atalho")
}
