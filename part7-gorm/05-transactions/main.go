package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Account represents a bank account for transaction demos.
type Account struct {
	ID      uint    `gorm:"primaryKey"`
	Name    string  `gorm:"type:varchar(100);not null"`
	Balance float64 `gorm:"type:decimal(15,2);not null;default:0"`
}

func main() {
	dsn := "host=localhost user=postgres password=postgres dbname=gorm_demo port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}

	db.AutoMigrate(&Account{})
	db.Where("1 = 1").Delete(&Account{})

	// Create two accounts
	alice := Account{Name: "Alice", Balance: 1000.00}
	bob := Account{Name: "Bob", Balance: 500.00}
	db.Create(&alice)
	db.Create(&bob)
	fmt.Printf("Created accounts: Alice=%.2f, Bob=%.2f\n\n", alice.Balance, bob.Balance)

	// ───────── CALLBACK-BASED TRANSACTION ─────────
	fmt.Println("=== Callback-based Transaction ===")
	err = db.Transaction(func(tx *gorm.DB) error {
		// Debit Alice
		if err := tx.Model(&Account{}).Where("id = ?", alice.ID).
			Update("balance", gorm.Expr("balance - ?", 200)).Error; err != nil {
			return err // rollback
		}

		// Credit Bob
		if err := tx.Model(&Account{}).Where("id = ?", bob.ID).
			Update("balance", gorm.Expr("balance + ?", 200)).Error; err != nil {
			return err // rollback
		}

		return nil // commit
	})
	if err != nil {
		fmt.Printf("Transaction failed: %v\n", err)
	}

	db.First(&alice, alice.ID)
	db.First(&bob, bob.ID)
	fmt.Printf("After callback tx: Alice=%.2f, Bob=%.2f\n\n", alice.Balance, bob.Balance)

	// ───────── CALLBACK TRANSACTION WITH ROLLBACK ─────────
	fmt.Println("=== Callback Transaction with Rollback ===")
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Account{}).Where("id = ?", alice.ID).
			Update("balance", gorm.Expr("balance - ?", 5000)).Error; err != nil {
			return err
		}

		// Simulate error
		return fmt.Errorf("insufficient funds check failed")
	})
	if err != nil {
		fmt.Printf("Transaction rolled back: %v\n", err)
	}

	db.First(&alice, alice.ID)
	fmt.Printf("Alice balance unchanged: %.2f\n\n", alice.Balance)

	// ───────── MANUAL TRANSACTION ─────────
	fmt.Println("=== Manual Transaction ===")
	tx := db.Begin()
	if tx.Error != nil {
		log.Fatal(tx.Error)
	}

	if err := tx.Model(&Account{}).Where("id = ?", alice.ID).
		Update("balance", gorm.Expr("balance - ?", 100)).Error; err != nil {
		tx.Rollback()
		fmt.Printf("Manual tx rolled back: %v\n", err)
	} else if err := tx.Model(&Account{}).Where("id = ?", bob.ID).
		Update("balance", gorm.Expr("balance + ?", 100)).Error; err != nil {
		tx.Rollback()
		fmt.Printf("Manual tx rolled back: %v\n", err)
	} else {
		if err := tx.Commit().Error; err != nil {
			fmt.Printf("Commit failed: %v\n", err)
		} else {
			fmt.Println("Manual tx committed successfully")
		}
	}

	db.First(&alice, alice.ID)
	db.First(&bob, bob.ID)
	fmt.Printf("After manual tx: Alice=%.2f, Bob=%.2f\n\n", alice.Balance, bob.Balance)

	// ───────── SAVEPOINTS (Nested Transactions) ─────────
	fmt.Println("=== Savepoints (Nested Transactions) ===")
	err = db.Transaction(func(tx *gorm.DB) error {
		// Outer transaction: debit Alice
		if err := tx.Model(&Account{}).Where("id = ?", alice.ID).
			Update("balance", gorm.Expr("balance - ?", 100)).Error; err != nil {
			return err
		}

		// Savepoint
		if err := tx.SavePoint("sp1").Error; err != nil {
			return err
		}

		// Nested operation: credit Bob
		if err := tx.Model(&Account{}).Where("id = ?", bob.ID).
			Update("balance", gorm.Expr("balance + ?", 100)).Error; err != nil {
			return err
		}

		// Rollback to savepoint (undo Bob's credit)
		if err := tx.RollbackTo("sp1").Error; err != nil {
			return err
		}

		// After rollback to savepoint, Alice was debited but Bob was NOT credited
		// Now do a different credit
		if err := tx.Model(&Account{}).Where("id = ?", bob.ID).
			Update("balance", gorm.Expr("balance + ?", 50)).Error; err != nil {
			return err
		}

		return nil // commit outer
	})
	if err != nil {
		fmt.Printf("Savepoint tx failed: %v\n", err)
	}

	db.First(&alice, alice.ID)
	db.First(&bob, bob.ID)
	fmt.Printf("After savepoint tx: Alice=%.2f, Bob=%.2f\n\n", alice.Balance, bob.Balance)

	// ───────── ACCOUNT TRANSFER EXAMPLE ─────────
	fmt.Println("=== Transfer Function ===")
	transfer(db, alice.ID, bob.ID, 150.00)
	transfer(db, bob.ID, alice.ID, 50.00)

	db.First(&alice, alice.ID)
	db.First(&bob, bob.ID)
	fmt.Printf("Final: Alice=%.2f, Bob=%.2f\n", alice.Balance, bob.Balance)
}

func transfer(db *gorm.DB, fromID, toID uint, amount float64) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Check sender balance
		var sender Account
		if err := tx.First(&sender, fromID).Error; err != nil {
			return fmt.Errorf("sender not found: %w", err)
		}
		if sender.Balance < amount {
			return fmt.Errorf("insufficient funds: %.2f < %.2f", sender.Balance, amount)
		}

		// Debit sender
		if err := tx.Model(&Account{}).Where("id = ?", fromID).
			Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
			return err
		}

		// Credit receiver
		if err := tx.Model(&Account{}).Where("id = ?", toID).
			Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
			return err
		}

		fmt.Printf("  Transferred %.2f from account %d to %d\n", amount, fromID, toID)
		return nil
	})
}
