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
		return errors.New("deposit amount must be > 0")
	}
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdraw amount must be > 0")
	}
	if u.Balance < amount {
		return fmt.Errorf("not enough funds: balance=%.2f, need=%.2f", u.Balance, amount)
	}
	u.Balance -= amount
	return nil
}

func printBalance(u User, action string) {
	fmt.Printf("%s | %s (%s) balance: %.2f\n", action, u.Name, u.ID, u.Balance)
}

func main() {
	
	alice := User{ID: "u1", Name: "Alice", Balance: 1000.00}
	bob := User{ID: "u2", Name: "Bob", Balance: 250.50}
	charlie := User{ID: "u3", Name: "Charlie", Balance: 0.00}

	printBalance(alice, "INIT")
	printBalance(bob, "INIT")
	printBalance(charlie, "INIT")
	fmt.Println("------")

	if err := alice.Deposit(200); err != nil {
		fmt.Println("Alice deposit error:", err)
	}
	printBalance(alice, "DEPOSIT +200")

	if err := charlie.Deposit(50); err != nil {
		fmt.Println("Charlie deposit error:", err)
	}
	printBalance(charlie, "DEPOSIT +50")
	fmt.Println("------")

	if err := bob.Withdraw(100); err != nil {
		fmt.Println("Bob withdraw error:", err)
	}
	printBalance(bob, "WITHDRAW -100")

	if err := charlie.Withdraw(100); err != nil {
		fmt.Println("Charlie withdraw error:", err)
	}
	printBalance(charlie, "WITHDRAW -100 (failed)")
	fmt.Println("------")
}