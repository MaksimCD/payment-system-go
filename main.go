package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

func (u *User) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid amount")
	}
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid amount")
	}
	if u.Balance < amount {
		return errors.New("insufficient funds")
	}
	u.Balance -= amount
	return nil
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users        map[string]User
	Transactions []Transaction
}

func NewPaymentSystem() *PaymentSystem {
	return &PaymentSystem{
		Users:        make(map[string]User),
		Transactions: make([]Transaction, 0),
	}
}

func (ps *PaymentSystem) AddUser(u User) error {
	if u.ID == "" {
		return errors.New("empty user id")
	}
	if _, exists := ps.Users[u.ID]; exists {
		return errors.New("user already exists")
	}
	ps.Users[u.ID] = u
	return nil
}

func (ps *PaymentSystem) AddTransaction(t Transaction) error {
	if t.FromID == " " || t.ToID == " " {
		return errors.New("empty user id")
	}
	if t.Amount <= 0 {
		return errors.New("invalid amount")
	}
	ps.Transactions = append(ps.Transactions, t)
	return nil
}

func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	fromUser, ok := ps.Users[t.FromID]
	if !ok {
		return errors.New("from user not found")
	}
	toUser, ok := ps.Users[t.ToID]
	if !ok {
		return errors.New("to user not found")
	}
	if err := (&fromUser).Withdraw(t.Amount); err != nil {
		return err
	}
	if err := (&toUser).Deposit(t.Amount); err != nil {
		return err
	}

	ps.Users[t.FromID] = fromUser
	ps.Users[t.ToID] = toUser

	return nil
}

func main() {
	ps := NewPaymentSystem()

	_ = ps.AddUser(User{ID: "u1", Name: "Alice", Balance: 1000})
	_ = ps.AddUser(User{ID: "u2", Name: "Bob", Balance: 250.50})
	_ = ps.AddUser(User{ID: "u3", Name: "Charlie", Balance: 50})

	_ = ps.AddTransaction(Transaction{FromID: "u1", ToID: "u2", Amount: 200})
	_ = ps.AddTransaction(Transaction{FromID: "u2", ToID: "u3", Amount: 100})
	_ = ps.AddTransaction(Transaction{FromID: "u3", ToID: "u1", Amount: 999})

	for i, tx := range ps.Transactions {
		fmt.Printf("TX #%d: %s -> %s (%.2f)\n", i+1, tx.FromID, tx.ToID, tx.Amount)

		if err := ps.ProcessingTransactions(tx); err != nil {
			fmt.Println("error:", err)
		}

		fmt.Printf("balances: u1=%.2f, u2=%.2f, u3=%.2f\n",
			ps.Users["u1"].Balance,
			ps.Users["u2"].Balance,
			ps.Users["u3"].Balance,
		)
		fmt.Println("------")
	}
}
