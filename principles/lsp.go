package principles

import "errors"

type BankCard interface {
	pay(amount int64) error
}

type TBCBankCard struct {
	balance int64
}

func (c *TBCBankCard) pay(amount int64) error {
	if c.balance < amount {
		return errors.New("TBC: insufficient funds")
	}
	c.balance -= amount
	return nil
}

type BOGBankCard struct {
	balance int64
}

func (c *BOGBankCard) pay(amount int64) error {
	if c.balance < amount {
		return errors.New("BOG: insufficient funds")
	}
	c.balance -= amount
	return nil
}

func checkout(bankCard BankCard, amount int64) error {
	return bankCard.pay(amount)
}

func RunLSP() error {
	bank := "BOG" // or "TBC"
	amount := int64(100)

	var card BankCard

	switch bank {
	case "BOG":
		card = &BOGBankCard{balance: 500}
	case "TBC":
		card = &TBCBankCard{balance: 300}
	default:
		return errors.New("unknown bank")
	}

	return checkout(card, amount)
}
