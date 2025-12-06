package tasks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"verify-axie-bot-go/internal/types"
)

func refreshTokenUser(data types.ProfileData) (string, string, error) {

	if data.RefreshToken == "" || data.Token == "" {
		return "", "", fmt.Errorf("Token|Refresh invalid")
	}

	Url := "https://athena.skymavis.com/v2/public/auth/token/refresh"

	body := fmt.Sprintf(`{
			"refreshToken": "%s"
		}`, data.RefreshToken)

	req, err := http.NewRequest("POST", Url, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return "", "", fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.RefreshResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", "", fmt.Errorf("Refresh|Erro ao decoficar resposta: %v\n", err)
	}

	if response.Error != 0 {
		return "", "", fmt.Errorf("Refresh|Erro ao decodificar erro: %v\n", err)
	}

	if response.AccessToken == "" || response.RefreshToken == "" {
		return "", "", fmt.Errorf("Refresh|Token invalido: %v\n", err)
	}

	return response.AccessToken, response.RefreshToken, nil
}
