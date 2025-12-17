package shared

import "fmt"

// CreditCardExpiredException represents a non-retriable business error
type CreditCardExpiredException struct {
	CardNumber string
	ExpiryDate string
	Message    string
}

func (e *CreditCardExpiredException) Error() string {
	return fmt.Sprintf("Credit card expired: %s (expiry: %s) - %s", 
		maskCardNumber(e.CardNumber), e.ExpiryDate, e.Message)
}

// InsufficientFundsException represents insufficient funds error
type InsufficientFundsException struct {
	Amount    float64
	Available float64
	Message   string
}

func (e *InsufficientFundsException) Error() string {
	return fmt.Sprintf("Insufficient funds: requested %.2f, available %.2f - %s",
		e.Amount, e.Available, e.Message)
}

// InventoryAPIDownException represents a temporary API failure
type InventoryAPIDownException struct {
	Message string
}

func (e *InventoryAPIDownException) Error() string {
	return fmt.Sprintf("Inventory API temporarily unavailable: %s", e.Message)
}

// maskCardNumber masks most digits of the card number for security
func maskCardNumber(cardNumber string) string {
	if len(cardNumber) < 4 {
		return "****"
	}
	return "****-****-****-" + cardNumber[len(cardNumber)-4:]
}

