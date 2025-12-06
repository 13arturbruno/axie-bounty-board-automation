package tasks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"verify-axie-bot-go/internal/types"
)

func verifyQuest(data types.UserQuestData, quest types.Quest) string {

	if quest.Status == "Complete" {
		return "Quest já completada!!"
	}

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"operationName": "VerifyQuest",
		"query": "mutation VerifyQuest($userAddress: String!, $questType: QuestType!, $variant: String!) {\n  verifyQuest(userAddress: $userAddress, questType: $questType, variant: $variant) {\n    questId: title\n    type\n    title\n    status\n    tier\n    category\n    slot\n    rerollTimes\n    points\n    mAxsReward\n    board\n    iconUrl\n    variant {\n      id\n      labels\n      __typename\n    }\n    __typename\n  }\n}",
		"variables": {
			"questType": "%s",
			"variant": "%s",
			"userAddress": "%s"
		}
	}`, quest.Type, quest.Variant.ID, data.Profile.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return fmt.Sprintf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Profile.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Sprintf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return fmt.Sprintf("Erro ao decodificar resposta: %v\n", err)
	}

	if len(response.Errors) > 0 {
		return response.Errors[0].Message
	}

	if response.Data.VerifyQuest == nil {
		return fmt.Sprintf("Nenhuma quest encontrada na resposta: %v\n", err)
	}

	return response.Data.VerifyQuest.Status
}

func identifyQuest(data types.ProfileData, boardType string) ([]types.Quest, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"query": "query GetUserQuestsByBoard($userAddress: String!, $questBoard: QuestBoard!, $startedDatetime: DateTime) {\n  userQuests(userAddress: $userAddress) {\n    quests(questBoard: $questBoard, startedDatetime: $startedDatetime) {\n      ...QuestFields\n      __typename\n    }\n    __typename\n  }\n}\n\nfragment QuestFields on Quest {\n  type\n  title\n  status\n  tier\n  category\n  slot\n  rerollTimes\n  points\n  mAxsReward\n  board\n  iconUrl\n  variant {\n    id\n    labels\n    __typename\n  }\n  __typename\n}\n",
		"variables": {
			"questBoard": "%s",
			"userAddress": "%s"
		}
	}`, boardType, data.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return nil, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if len(response.Data.UserQuests.Quests) == 0 {
		return nil, fmt.Errorf("nenhuma quest encontrada para o boardType %s", boardType)
	}

	return response.Data.UserQuests.Quests, nil
}

func initPremierQuest(data types.ProfileData) ([]types.Quest, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"query": "mutation InitPremierQuests($userAddress: String!) {\n  initPremierQuests: initQuests(userAddress: $userAddress) {\n    ...QuestFields\n    __typename\n  }\n}\n\nfragment QuestFields on Quest {\n  type\n  title\n  status\n  tier\n  category\n  slot\n  rerollTimes\n  points\n  mAxsReward\n  board\n  iconUrl\n  variant {\n    id\n    labels\n    __typename\n  }\n  __typename\n}\n",
		"variables": {
			"userAddress": "%s"
		}
	}`, data.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return nil, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if len(response.Data.InitPremierQuests) == 0 {
		return nil, fmt.Errorf("nenhuma quest encontrada para o init premier")
	}

	return response.Data.InitPremierQuests, nil
}

func StartPremierBoard(data types.UserQuestData) (bool, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"
	timestamp := time.Now().Unix()

	body := fmt.Sprintf(`{
		"operationName": "UnlockPremierQuests",
		"query":"mutation UnlockPremierQuests($userAddress: String!, $unlockType: PremierQuestUnlockType!, $timestamp: Int!, $signature: String!) {\n\t\t  unlockPremierQuests(\n\t\t\tuserAddress: $userAddress\n\t\t\tunlockType: $unlockType\n\t\t\ttimestamp: $timestamp\n\t\t\tsignature: $signature\n\t\t  )}",
		"variables": {
			"signature": "0x",
			"timestamp": %d,
			"unlockType": "PremierTicket",
			"userAddress": "%s"
		}
	}`, timestamp, data.Profile.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return false, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Profile.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.UnlockPremierQuestsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return false, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if !response.Data.UnlockPremierQuests {
		return false, fmt.Errorf("falha ao desbloquear Premier Quests")
	}

	return response.Data.UnlockPremierQuests, nil
}

func StartClaimTickets(data types.UserQuestData) (bool, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"query":"mutation ClaimPremierQuestTicket($userAddress: String!) {\n  claimPremierTicket(userAddress: $userAddress)\n}\n",
		"variables": {
			"userAddress": "%s"
		}
	}`, data.Profile.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return false, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Profile.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.ClaimTicketsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return false, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if len(response.Errors) > 0 {
		return false, fmt.Errorf("erro ao mapear resposta: %v", response.Errors[0].Message)
	}

	return true, nil
}

func verifyAxsAvailable(acc types.Account) (*types.ClaimAxsResponse, error) {

	verifyUrl := "https://distribution-reward-api.skymavis.com/public/v1/users/me/tokens/0x97a9107c1793bc407d6f527b77e7fff4d812bece?ref_service_code=axie_quest"

	req, err := http.NewRequest("GET", verifyUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", acc.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.ClaimAxsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return nil, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if response.TotalAmount == 0 || response.Signature == "" {
		return nil, fmt.Errorf("nenhum valor encontrado")
	}

	return &response, nil
}

func VerifyPointsTicket(data types.UserQuestData) (int, int, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"operationName": "GetCommonUserQuestsData",
		"query":"query GetCommonUserQuestsData($userAddress: String!) {\n  userQuests(userAddress: $userAddress) {\n    ...CommonUserQuestsDataFields\n    __typename\n  }\n}\n\nfragment CommonUserQuestsDataFields on UserQuests {\n  dailyResetAt\n  premierBoardUnlocked\n  premierTicketProgress {\n    amount\n    pointsEarned\n    pointsNeeded\n    __typename\n  }\n  __typename\n}\n",
		"variables": {
			"userAddress": "%s"
		}
	}`, data.Profile.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Profile.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return 0, 0, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if response.Data.UserQuests.PremierTicketProgress == nil {
		return 0, 0, fmt.Errorf("falha ao desbloquear Premier Quests")
	}

	return response.Data.UserQuests.PremierTicketProgress.PointsEarned, response.Data.UserQuests.PremierTicketProgress.Amount, nil
}

func getAxiesData(data types.ProfileData) (types.AxiesResult, error) {

	verifyUrl := "https://graphql-gateway.axieinfinity.com/graphql"

	body := fmt.Sprintf(`{
		"operationName": "GetMyAxiesInventory",
		"query": "query GetMyAxiesInventory($auctionType: AuctionType, $criteria: AxieSearchCriteria, $criterias: [AxieSearchCriteria!] = [], $from: Int, $sort: SortBy, $size: Int, $owner: String, $delegationFilters: [TokenDelegationFilter!]) {\n  axies(\n    auctionType: $auctionType\n    criteria: $criteria\n    criterias: $criterias\n    from: $from\n    sort: $sort\n    size: $size\n    owner: $owner\n    delegationFilters: $delegationFilters\n  ) {\n    total\n    results {\n      ...AxieInventoryFields\n      ...AxieDelegationState\n      forgingAvailableAt\n      __typename\n    }\n    __typename\n  }\n}\n\nfragment AxieInventoryFields on Axie {\n  ...RequiredAnAxieFields\n  order {\n    ...PartialOrderFields\n    __typename\n  }\n  partEvolutionInfo {\n    ...AxiePartEvolutionInfo\n    __typename\n  }\n  axpStatDay {\n    ...AxpStat\n    __typename\n  }\n  __typename\n}\n\nfragment RequiredAnAxieFields on Axie {\n  id\n  image\n  chain\n  name\n  genes\n  newGenes\n  owner\n  birthDate\n  bodyShape\n  class\n  stage\n  title\n  breedCount\n  hasMysticSuit\n  pureness\n  purity\n  axpInfo {\n    ...AxpInfo\n    __typename\n  }\n  battleInfo {\n    banned\n    banUntil\n    level\n    __typename\n  }\n  parts {\n    ...AxiePart\n    __typename\n  }\n  equipmentInstances {\n    ...EquipmentInstance\n    __typename\n  }\n  fortuneSlips {\n    total\n    __typename\n  }\n  __typename\n}\n\nfragment AxiePart on AxiePart {\n  id\n  name\n  class\n  type\n  specialGenes\n  stage\n  __typename\n}\n\nfragment AxpInfo on AxpInfo {\n  level\n  nextOnchainLevel\n  onchainLevel\n  shouldAscend\n  xp\n  xpToLevelUp\n  xpToAscend\n  __typename\n}\n\nfragment EquipmentInstance on EquipmentInstance {\n  id: tokenId\n  tokenId\n  owner\n  equipmentId\n  alias\n  equipmentType\n  slot\n  name\n  rarity\n  collections\n  equippedBy\n  __typename\n}\n\nfragment AxiePartEvolutionInfo on PartEvolutionInfo {\n  status\n  partType\n  finishTimestamp\n  __typename\n}\n\nfragment AxpStat on AxpStat {\n  axieId\n  axpAxieCapDay\n  totalGainedAxpDay\n  maxLevel\n  axpCocoConsumedCapDay\n  axpCocoConsumedDay\n  __typename\n}\n\nfragment PartialOrderFields on Order {\n  id\n  maker\n  kind\n  expiredAt\n  paymentToken\n  startedAt\n  basePrice\n  endedAt\n  endedPrice\n  expectedState\n  nonce\n  marketFeePercentage\n  signature\n  hash\n  duration\n  timeLeft\n  currentPrice\n  suggestedPrice\n  currentPriceUsd\n  assets {\n    erc\n    address\n    id\n    quantity\n    orderId\n    __typename\n  }\n  __typename\n}\n\nfragment AxieDelegationState on Axie {\n  id\n  owner\n  ownerProfile {\n    name\n    __typename\n  }\n  delegationState {\n    delegatedAt\n    delegatee\n    delegateeProfile {\n      name\n      __typename\n    }\n    expiryTimestamp\n    metadata {\n      allowDelegateeAscendAxie\n      allowDelegateeMetamorphAxie\n      allowDelegateeEvolveAxie\n      slipsReceiver\n      __typename\n    }\n    __typename\n  }\n  __typename\n}\n",
		"variables": {
  "criterias": [],
  "from": 0,
  "sort": "LevelDesc",
  "size": 24,
  "owner": null,
  "delegationFilters": [
    {
      "delegationStatus": "Delegated",
      "delegationAssignee": "%[1]s"
    },
    {
      "delegator": "%[1]s",
      "delegationStatus": "Delegated"
    },
    {
      "delegationStatus": "Expired",
      "delegator": "%[1]s"
    },
    {
      "delegator": "%[1]s",
      "delegationStatus": "NotDelegated"
    }
  ],
  "auctionType": "All",
  "criteria": {
    "bodyShapes": null,
    "breedCount": null,
    "classes": null,
    "numJapan": null,
    "numMystic": null,
    "numShiny": null,
    "numSummer": null,
    "numXmas": null,
    "numNightmare": null,
    "parts": null,
    "ppAquatic": null,
    "ppBeast": null,
    "ppBird": null,
    "ppBug": null,
    "ppDawn": null,
    "ppDusk": null,
    "ppMech": null,
    "ppPlant": null,
    "ppReptile": null,
    "pureness": null,
    "purity": null,
    "stages": null,
    "title": null,
    "primaryColor": null,
    "level": null,
    "numStage2Parts": null,
    "hp": null,
    "speed": null,
    "skill": null,
    "morale": null,
    "statuses": null
  }
}
	}`, data.Address)

	req, err := http.NewRequest("POST", verifyUrl, bytes.NewBuffer([]byte(body)))
	if err != nil {
		return types.AxiesResult{}, fmt.Errorf("erro ao criar requisição: %v", err)
	}

	req.Header.Add("accept", "*/*")
	req.Header.Add("authorization", fmt.Sprintf("Bearer %s", data.Token))
	req.Header.Add("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return types.AxiesResult{}, fmt.Errorf("erro ao enviar requisição: %v", err)
	}
	defer resp.Body.Close()

	var response types.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		fmt.Printf("Erro ao decodificar resposta: %v\n", err)
		return types.AxiesResult{}, fmt.Errorf("erro ao mapear resposta: %v", err)
	}

	if response.Data.Axies.Results == nil {
		return types.AxiesResult{}, fmt.Errorf("falha ao recuperar axies")
	}

	return response.Data.Axies, nil
}
