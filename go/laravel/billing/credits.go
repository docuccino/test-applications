package billing

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ChargeCredit takes an amount off a prepaid credit.
func ChargeCredit(ctx context.Context, credit *models.Credit, amount int64, reference string) (models.CreditCharge, error) {
	var charge models.CreditCharge
	if credit.FrozenBy != nil {
		return charge, fmt.Errorf("charging credit %d: %w", credit.ID, &FrozenError{Ticket: *credit.FrozenBy})
	}
	if credit.Expired(ctx) {
		return charge, ErrExpired
	}
	if amount > credit.Balance {
		return charge, &InsufficientFundsError{Balance: credit.Balance, Amount: amount}
	}

	if err := askIssuer(reference); err != nil {
		return charge, fmt.Errorf("asking the issuer about %s: %w", reference, err)
	}

	charge = models.CreditCharge{CreditID: credit.ID, Amount: amount, Reference: reference}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &charge); err != nil {
			return err
		}

		// The balance is checked again here, so two charges at once cannot spend it twice.
		taken, err := model.Query[models.Credit]().
			WhereEq("id", credit.ID).
			Where("balance", ">=", amount).
			Decrement(ctx, "balance", amount)
		if err != nil {
			return err
		}
		if taken == 0 {
			return &InsufficientFundsError{Balance: credit.Balance, Amount: amount}
		}

		return nil
	})
	if db.IsUniqueViolation(err) {
		return charge, web.Errorf(http.StatusConflict, "Reference %s was used before.", reference)
	}
	credit.Balance -= amount

	return charge, err
}

// askIssuer stands in for the company that issued the credit. Like Sandbox, it
// decides by what it is sent.
func askIssuer(reference string) error {
	switch reference {
	case "TEST-DECLINE":
		return &RefusedError{Code: "05"}
	case "TEST-LIMIT":
		return &RefusedError{Code: "65", After: 90 * time.Second}
	case "TEST-DOWN":
		return ErrNetworkDown
	}

	return nil
}
