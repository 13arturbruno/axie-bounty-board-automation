package tasks

import (
	"bytes"
	"encoding/json"
	"math/big"
	"net/http"
	"verify-axie-bot-go/internal/constants"
)

type AxieQuery struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

type AxieResponse struct {
	Data struct {
		Axies struct {
			Total   int `json:"total"`
			Results []struct {
				ID string `json:"id"`
			} `json:"results"`
		} `json:"axies"`
	} `json:"data"`
}

func GetAxieIDs(owner string) ([]*big.Int, error) {

	query := AxieQuery{
		Query: `
		query GetAxies($owner: String!) {
			axies(owner: $owner, from: 0, size: 200) {
				total
				results {
					id
				}
			}
		}`,
		Variables: map[string]interface{}{
			"owner": owner,
		},
	}

	body, _ := json.Marshal(query)
	resp, err := http.Post(constants.AxieEndpoint, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result AxieResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	tokenIds := []*big.Int{}
	for _, axie := range result.Data.Axies.Results {
		idBig := new(big.Int)
		idBig, ok := idBig.SetString(axie.ID, 10)
		if !ok {
			continue
		}
		tokenIds = append(tokenIds, idBig)
	}

	return tokenIds, nil
}
