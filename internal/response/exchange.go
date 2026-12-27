package response

import "currency-exchange/internal/entity"

type Exchange struct {
	BaseCurrency    entity.Currency `json:"baseCurrency"`
	TargetCurrency  entity.Currency `json:"targetCurrency"`
	Rate            float64         `json:"rate"`
	Amount          float64         `json:"amount"`
	ConvertedAmount float64         `json:"convertedAmount"`
}
