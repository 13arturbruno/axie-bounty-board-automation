package verify_premier_actions

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"verify-axie-bot-go/internal/types"
)

func Run() error {
	fileData, err := os.ReadFile("quests.json")
	if err != nil {
		return fmt.Errorf("erro ao ler o arquivo JSON: %v", err)
	}

	var accounts []types.UserQuestData
	err = json.Unmarshal(fileData, &accounts)
	if err != nil {
		return fmt.Errorf("erro ao decodificar o JSON: %v", err)
	}

	finalCategorizedAccounts := map[string][]int{}

	for _, account := range accounts {
		categorizedItems := CategorizePremierQuests(account)

		for category, items := range categorizedItems {
			if len(items) > 0 {
				finalCategorizedAccounts[category] = append(finalCategorizedAccounts[category], account.ID)
			}
		}
	}

	finalCategorizedAccounts = ReduceCraftItems(finalCategorizedAccounts)
	finalCategorizedAccounts = ReduceArcadeItems(finalCategorizedAccounts)
	finalCategorizedAccounts = ReduceRankedItems(finalCategorizedAccounts)
	finalCategorizedAccounts = ReduceColiseumItems(finalCategorizedAccounts)

	for category, accountIDs := range finalCategorizedAccounts {
		sort.Ints(accountIDs)

		stringIDs := make([]string, len(accountIDs))
		for i, id := range accountIDs {
			stringIDs[i] = strconv.Itoa(id)
		}

		fmt.Printf("\"%s\":  %s \n", category, strings.Join(stringIDs, ", "))
	}

	return nil
}
