package types

// ProfileData é uma struct compartilhada
type ProfileData struct {
	ID           int
	Profile      string
	Token        string
	RefreshToken string
	Address      string
}

type Account struct {
	ID         int    `json:"id"`
	User       string `json:"user"`
	Email      string `json:"email"`
	Address    string `json:"address"`
	Token      string `json:"token"`
	Password   string `json:"password"`
	PrivateKey string `json:"privateKey"`
	AxieToFeed int64  `json:"axie-to-feed"`
	Error      string `json:"error,omitempty"`
}

type Axie struct {
	Id    string `json:"id"`
	Class string `json:"class"`
	Image string `json:"image"`
}

type Quest struct {
	Type       string      `json:"type"`
	Title      string      `json:"title"`
	Status     string      `json:"status"`
	Tier       interface{} `json:"tier"`
	Category   interface{} `json:"category"`
	Points     int         `json:"points"`
	MAxsReward int         `json:"mAxsReward"`
	Board      string      `json:"board"`
	Variant    Variant     `json:"variant"`
}

type AxiesResult struct {
	Results []Axie `json:"results"`
	Total   int    `json:"total"`
}

type PremierTicketProgress struct {
	Amount       int `json:"amount"`
	PointsEarned int `json:"pointsEarned"`
	PointsNeeded int `json:"pointsNeeded"`
}

type UserQuests struct {
	Quests                []Quest                `json:"quests"`
	PremierTicketProgress *PremierTicketProgress `json:"premierTicketProgress"`
}

type Data struct {
	UserQuests        UserQuests  `json:"userQuests"`
	Axies             AxiesResult `json:"axies"`
	VerifyQuest       *Quest      `json:"verifyQuest"`
	InitPremierQuests []Quest     `json:"initPremierQuests"`
}

type Error struct {
	Message string `json:"message"`
}

type Variant struct {
	ID string `json:"id"`
}

type Response struct {
	Data   Data    `json:"data"`
	Errors []Error `json:"errors"`
}

type RefreshResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Error        int    `json:"error"`
}

type UserQuestData struct {
	ID       int         `json:"id"`
	Profile  ProfileData `json:"profile"`
	Axies    AxiesResult `json:"axies"`
	Standard []Quest     `json:"standard"`
	Premier  []Quest     `json:"premier"`
}

type ClaimTicketsResponse struct {
	Data struct {
		ClaimPremierTicket int `json:"claimPremierTicket"`
	} `json:"data"`
	Errors []Error `json:"errors"`
}

type ClaimAxsResponse struct {
	Signature      string `json:"signature"`
	TotalAmount    int64  `json:"total_amount"`
	TotalAmountTxt string `json:"total_amount_txt"`
	UpdatedAt      int64  `json:"updated_at"`
	Nonce          int    `json:"nonce"`
	ValidFrom      int64  `json:"valid_from"`
	RefServiceCode string `json:"ref_service_code"`
	TokenAddress   string `json:"token_address"`
}

type UnlockPremierQuestsResponse struct {
	Data struct {
		UnlockPremierQuests bool `json:"unlockPremierQuests"`
	} `json:"data"`
	Errors []Error `json:"errors"`
}
