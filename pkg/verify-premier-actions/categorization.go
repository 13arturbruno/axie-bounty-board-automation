package verify_premier_actions

import (
	"regexp"
	"strconv"
	"strings"
	"verify-axie-bot-go/internal/types"
)

func CategorizePremierQuests(account types.UserQuestData) map[string][]types.Quest {
	//categoryMap := map[string]string{
	//	"Win 1 Arcade battle":             "OriginsArcade-1",
	//	"Win 2 Arcade battles":            "OriginsArcade-2",
	//	"Have 1 win in Cursed Coliseum":   "ClassicColiseum-1",
	//	"Have 2 wins in Cursed Coliseum ": "ClassicColiseum-2",
	//	"Win 1 Ranked, Arcade, or Gauntlet battle with at least 1 Rare or higher Rune":    "OriginsRanked-1",
	//	"Win 1 Ranked, Arcade, or Gauntlet battle with at least 3 Rare or higher Charms":  "OriginsRanked-1",
	//	"Win 4 Ranked, Arcade, or Gauntlet battles with at least 4 Rare or higher Charms": "OriginsRanked-4",
	//	"Win 4 Ranked, Arcade, or Gauntlet battles with at least 2 Rare or higher Runes":  "OriginsRanked-4",
	//	"Win 4 Ranked, Arcade, or Gauntlet battles with at least 2 NFT Axies":             "OriginsRanked-4",
	//	"Win 1 Ranked, Arcade, or Gauntlet battle with at least 2 NFT Axies":              "OriginsRanked-1",
	//	"Win against":                       "ClassicAgainst",
	//	"Craft 5 items":                     "OriginsCraft-5",
	//	"Craft 4 items":                     "OriginsCraft-4",
	//	"Craft 3 items":                     "OriginsCraft-3",
	//	"Craft any Rune":                    "OriginsCraft-3",
	//	"Craft any Rare or higher Rune":     "OriginsCraftRareRune",
	//	"Spend 200 Gold":                    "ClassicSpendGold-200",
	//	"Spend 1000 Gold":                   "ClassicSpendGold-1k",
	//	"Play 1 Ranked battle":              "OriginsRanked-1",
	//	"Win 2 Ranked battles":              "OriginsRanked-2",
	//	"Win 1 Arena":                       "ClassicWithAxie",
	//	"Win a total of 2 battles in Arena": "ClassicWithAxie",
	//	"Play 2 Ranked battles":             "OriginsRanked-2",
	//	"Play 3 Ranked battles":             "OriginsRanked-3",
	//	"Activate Atia":                     "AtiaPending",
	//	"Win 1 battle in Classic":           "ClassicAgainst",
	//	"Win 1 battle in Origins":           "OriginsRanked-1",
	//}

	categoryMap := map[string]string{
		"Win 1 Arcade battle":             "OriginsArcade-",
		"Win 2 Arcade battles":            "OriginsArcade-",
		"Have 1 win in Cursed Coliseum":   "ClassicColiseum-",
		"Have 2 wins in Cursed Coliseum ": "ClassicColiseum-",
		"Win 1 Ranked, Arcade, or Gauntlet battle with at least 1 Rare or higher Rune":    "OriginsRanked-",
		"Win 1 Ranked, Arcade, or Gauntlet battle with at least 3 Rare or higher Charms":  "OriginsRanked-",
		"Win 4 Ranked, Arcade, or Gauntlet battles with at least 4 Rare or higher Charms": "OriginsRanked-",
		"Win 4 Ranked, Arcade, or Gauntlet battles with at least 2 Rare or higher Runes":  "OriginsRanked-",
		"Win 4 Ranked, Arcade, or Gauntlet battles with at least 2 NFT Axies":             "OriginsRanked-",
		"Win 1 Ranked, Arcade, or Gauntlet battle with at least 2 NFT Axies":              "OriginsRanked-",
		"Win against":                       "ClassicAgainst",
		"Craft 5 items":                     "OriginsCraft-",
		"Craft 4 items":                     "OriginsCraft-",
		"Craft 3 items":                     "OriginsCraft-",
		"Craft any Rune":                    "OriginsCraft-",
		"Craft any Rare or higher Rune":     "OriginsCraftRareRune",
		"Spend 200 Gold":                    "ClassicSpendGold-200",
		"Spend 1000 Gold":                   "ClassicSpendGold-1k",
		"Play 1 Ranked battle":              "OriginsRanked-",
		"Win 2 Ranked battles":              "OriginsRanked-",
		"Win 1 Arena":                       "ClassicWithAxie",
		"Win a total of 2 battles in Arena": "ClassicWithAxie",
		"Play 2 Ranked battles":             "OriginsRanked-",
		"Play 3 Ranked battles":             "OriginsRanked-",
		"Activate Atia":                     "AtiaPending",
		"Win 1 battle in Classic":           "ClassicAgainst",
		"Win 1 battle in Origins":           "OriginsRanked-",
	}

	categorizedItems := map[string][]types.Quest{}
	reProgress := regexp.MustCompile(`\((\d+)/(\d+)\)`)
	reCount := regexp.MustCompile(`Win (\d+)`)

	processItem := func(item types.Quest, useFilters bool) {
		if item.Status == "Complete" {
			return
		}
		if useFilters && (strings.Contains(item.Title, "with formation") ||
			strings.Contains(item.Title, "morphed") ||
			strings.Contains(item.Title, "with 2 Aquatic")) {
			return
		}

		for key, baseCategory := range categoryMap {
			if strings.Contains(item.Title, key) {
				finalCategory := baseCategory

				//if baseCategory == "OriginsRanked-" {
				//	fmt.Println("---------------------")
				//}

				// Tenta extrair progresso do tipo (3/4)
				if match := reProgress.FindStringSubmatch(item.Title); len(match) == 3 {
					done, _ := strconv.Atoi(match[1])
					total, _ := strconv.Atoi(match[2])
					remaining := total - done

					if remaining == 1 {
						finalCategory += "1"
					} else {
						finalCategory += strconv.Itoa(remaining)
					}
				} else if match := reCount.FindStringSubmatch(item.Title); len(match) == 2 {
					// Se não tiver progresso, tenta pegar total direto do texto
					total, _ := strconv.Atoi(match[1])
					finalCategory += strconv.Itoa(total)
				} else {
					// Se não achou nada, assume 1 como padrão
					finalCategory += "1"
				}

				categorizedItems[finalCategory] = append(categorizedItems[finalCategory], item)
				break
			}
		}
	}

	for _, item := range account.Premier {
		processItem(item, true)
	}
	for _, item := range account.Standard {
		processItem(item, false)
	}

	//for _, item := range account.Premier {
	//	if item.Status == "Complete" {
	//		continue
	//	}
	//
	//	for key, category := range categoryMap {
	//		if strings.Contains(item.Title, key) && !strings.Contains(item.Title, "with formation") && !strings.Contains(item.Title, "morphed") && !strings.Contains(item.Title, "with 2 Aquatic") {
	//			categorizedItems[category] = append(categorizedItems[category], item)
	//			break
	//		}
	//	}
	//}
	//
	//for _, item := range account.Standard {
	//	if item.Status == "Complete" {
	//		continue
	//	}
	//
	//	for key, category := range categoryMap {
	//		if strings.Contains(item.Title, key) {
	//			categorizedItems[category] = append(categorizedItems[category], item)
	//			break
	//		}
	//	}
	//}

	return categorizedItems
}

func ReduceCraftItems(categorizedItems map[string][]int) map[string][]int {
	ranks := []string{
		"OriginsCraft-5",
		"OriginsCraft-4",
		"OriginsCraft-3",
		"OriginsCraft-2",
		"OriginsCraft-1",
	}

	var target string
	for _, rank := range ranks {
		if len(categorizedItems[rank]) > 0 {
			target = rank
			break
		}
	}

	if target == "" {
		return categorizedItems
	}

	uniqueValues := make(map[int]bool)

	for _, rank := range ranks {
		if items, ok := categorizedItems[rank]; ok {
			for _, val := range items {
				uniqueValues[val] = true
			}
			if rank != target {
				delete(categorizedItems, rank)
			}
		}
	}

	for _, rank := range ranks {
		if rank == target {
			continue
		}
		if items, ok := categorizedItems[rank]; ok {
			categorizedItems[target] = append(categorizedItems[target], items...)
			delete(categorizedItems, rank)
		}
	}

	merged := make([]int, 0, len(uniqueValues))
	for val := range uniqueValues {
		merged = append(merged, val)
	}

	categorizedItems[target] = merged

	return categorizedItems
}

func ReduceArcadeItems(categorizedItems map[string][]int) map[string][]int {
	if len(categorizedItems["OriginsArcade-4"]) == 0 {
		if len(categorizedItems["OriginsArcade-2"]) > 0 {
			categorizedItems["OriginsArcade-2"] = append(categorizedItems["OriginsArcade-2"], categorizedItems["OriginsArcade-1"]...)
			delete(categorizedItems, "OriginsArcade-1")
		}
	} else {
		if len(categorizedItems["OriginsArcade-2"]) > 0 {
			categorizedItems["OriginsArcade-4"] = append(categorizedItems["OriginsArcade-4"], categorizedItems["OriginsArcade-2"]...)
			delete(categorizedItems, "OriginsArcade-2")
		}
		if len(categorizedItems["OriginsArcade-1"]) > 0 {
			categorizedItems["OriginsArcade-4"] = append(categorizedItems["OriginsArcade-4"], categorizedItems["OriginsArcade-1"]...)
			delete(categorizedItems, "OriginsArcade-1")
		}
	}

	return categorizedItems
}

func ReduceRankedItems(categorizedItems map[string][]int) map[string][]int {
	ranks := []string{
		"OriginsRanked-4",
		"OriginsRanked-3",
		"OriginsRanked-2",
		"OriginsRanked-1",
	}

	var target string
	for _, rank := range ranks {
		if len(categorizedItems[rank]) > 0 {
			target = rank
			break
		}
	}

	if target == "" {
		return categorizedItems
	}

	uniqueValues := make(map[int]bool)

	for _, rank := range ranks {
		if items, ok := categorizedItems[rank]; ok {
			for _, val := range items {
				uniqueValues[val] = true
			}
			if rank != target {
				delete(categorizedItems, rank)
			}
		}
	}

	for _, rank := range ranks {
		if rank == target {
			continue
		}
		if items, ok := categorizedItems[rank]; ok {
			categorizedItems[target] = append(categorizedItems[target], items...)
			delete(categorizedItems, rank)
		}
	}

	merged := make([]int, 0, len(uniqueValues))
	for val := range uniqueValues {
		merged = append(merged, val)
	}

	categorizedItems[target] = merged

	return categorizedItems
}

func ReduceColiseumItems(categorizedItems map[string][]int) map[string][]int {
	if len(categorizedItems["ClassicColiseum-2"]) > 0 {
		categorizedItems["ClassicColiseum-2"] = append(categorizedItems["ClassicColiseum-2"], categorizedItems["ClassicColiseum-1"]...)
		delete(categorizedItems, "ClassicColiseum-1")
	}

	return categorizedItems
}
