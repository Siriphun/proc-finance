package finance

import "github.com/siriphun/proc-finance/app/finance/types"

type Processor struct{}

func NewProcessor() *Processor {
	return &Processor{}
}

func (p *Processor) CalculateSummary(txns []types.Transaction) (float64, float64, float64) {
	var income, expense float64
	for _, t := range txns {
		switch t.Type {
		case "income":
			income += t.Amount
		case "expense":
			expense += t.Amount
		}
	}
	return income, expense, income - expense
}
