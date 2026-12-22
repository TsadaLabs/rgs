package wallet

type Request struct {
	Action   string `json:"action"`
	Player   string `json:"player_id"`
	Session  string `json:"session_id"`
	Game     string `json:"game_id"`
	Currency string `json:"currency"`
	ID       string `json:"transaction_id,omitempty"`
	Round    string `json:"round_id,omitempty"`
	Bet      string `json:"bet_transaction_id,omitempty"`
	Amount   string `json:"amount,omitempty"`
}

type Receipt struct {
	Status    string `json:"status,omitempty"`
	ID        string `json:"transaction_id,omitempty"`
	Reference string `json:"operator_transaction_id,omitempty"`
	Balance   string `json:"balance,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Reason    string `json:"reason,omitempty"`
}
