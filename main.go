package main

import (
	"errors"
	"fmt"
	"sync"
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
	mu           sync.Mutex
}

func NewPaymentSystem() *PaymentSystem {
	return &PaymentSystem{
		Users:        make(map[string]User),
		Transactions: make([]Transaction, 0),
	}
}
func (ps *PaymentSystem) AddUser(u User) {
	ps.Users[u.ID] = u
}

func (ps *PaymentSystem) AddTransaction(t Transaction) {
	ps.Transactions = append(ps.Transactions, t)
}

func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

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

func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for t := range ch {
		if err := ps.ProcessingTransactions(t); err != nil {
			fmt.Println("error:", err)
		}
	}
}

func main() {
	ps := NewPaymentSystem()

	ps.AddUser(User{ID: "u1", Name: "Alice", Balance: 1000})
	ps.AddUser(User{ID: "u2", Name: "Bob", Balance: 250})
	ps.AddUser(User{ID: "u3", Name: "Charlie", Balance: 50})

	ps.AddTransaction(Transaction{FromID: "u1", ToID: "u2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "u2", ToID: "u3", Amount: 100})
	ps.AddTransaction(Transaction{FromID: "u3", ToID: "u1", Amount: 30})
	ps.AddTransaction(Transaction{FromID: "u1", ToID: "u3", Amount: 50})
	ps.AddTransaction(Transaction{FromID: "u2", ToID: "u1", Amount: 70})

	ch := make(chan Transaction, len(ps.Transactions))

	var wg sync.WaitGroup

	workerCount := 3

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go ps.Worker(ch, &wg)
	}

	for _, t := range ps.Transactions {
		ch <- t
	}

	close(ch)
	wg.Wait()

	fmt.Println("Final balances:")
	for _, u := range ps.Users {
		fmt.Printf("%s: %.2f\n", u.Name, u.Balance)
	}
}
