package types

type Transaction struct {
	Type   string  `json:"type"`   // "income" หรือ "expense"
	Amount float64 `json:"amount"` // จำนวนเงิน
}
