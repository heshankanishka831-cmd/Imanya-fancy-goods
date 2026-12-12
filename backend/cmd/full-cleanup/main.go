package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"distribution-management/internal/config"
	"distribution-management/internal/platform/database"
	"distribution-management/internal/platform/logger"

	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if _, err := logger.InitLogger(cfg.ServerEnv); err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.SqlDB.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var tables []string
	if err := db.DB.WithContext(ctx).Raw(`
		SELECT tablename FROM pg_tables
		WHERE schemaname = 'public'
		ORDER BY tablename
	`).Scan(&tables).Error; err != nil {
		log.Fatal(err)
	}

	backup := make(map[string]interface{})
	for _, t := range tables {
		var rows []map[string]interface{}
		if err := db.DB.WithContext(ctx).Table(t).Find(&rows).Error; err == nil {
			backup[t] = rows
		}
	}
	backupPath := `C:\Users\Heshan - Work\.gemini\antigravity\brain\b89153bf-ef1a-4321-b4c0-5107a6c9a16d\scratch\full_cleanup_backup.json`
	f, err := os.Create(backupPath)
	if err != nil {
		log.Fatal(err)
	}
	_ = json.NewEncoder(f).Encode(backup)
	_ = f.Close()
	fmt.Printf("Backup written to %s\n", backupPath)

	err = db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		deletes := []struct {
			table string
			query string
		}{
			{"order_payment_history", "DELETE FROM order_payment_history"},
			{"order_status_history", "DELETE FROM order_status_history"},
			{"order_items", "DELETE FROM order_items"},
			{"orders", "DELETE FROM orders"},
			{"cart_items", "DELETE FROM cart_items"},
			{"carts", "DELETE FROM carts"},
			{"stock_movements", "DELETE FROM stock_movements"},
			{"product_stock", "DELETE FROM product_stock"},
			{"product_images", "DELETE FROM product_images"},
			{"products", "DELETE FROM products"},
			{"categories", "DELETE FROM categories"},
			{"goods_receipt_items", "DELETE FROM goods_receipt_items"},
			{"goods_receipts", "DELETE FROM goods_receipts"},
			{"purchase_order_items", "DELETE FROM purchase_order_items"},
			{"purchase_orders", "DELETE FROM purchase_orders"},
			{"suppliers", "DELETE FROM suppliers"},
			{"email_otp_verifications", "DELETE FROM email_otp_verifications"},
			{"audit_logs", "DELETE FROM audit_logs"},
			{"customers", "DELETE FROM customers"},
			{"users", "DELETE FROM users WHERE LOWER(email) <> 'imanyafancygoods@gmail.com'"},
		}
		fmt.Println("=== DELETED ROWS ===")
		for _, d := range deletes {
			res := tx.Exec(d.query)
			if res.Error != nil {
				return fmt.Errorf("%s: %w", d.table, res.Error)
			}
			fmt.Printf("%-30s %d\n", d.table, res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	var userCount int64
	var email string
	var roleID int
	var isActive bool
	db.DB.WithContext(ctx).Table("users").Count(&userCount)
	db.DB.WithContext(ctx).Table("users").Select("email").Limit(1).Scan(&email)
	db.DB.WithContext(ctx).Table("users").Select("role_id").Limit(1).Scan(&roleID)
	db.DB.WithContext(ctx).Table("users").Select("is_active").Limit(1).Scan(&isActive)
	fmt.Printf("Final remaining users=%d, email=%s, role_id=%d, is_active=%v\n", userCount, email, roleID, isActive)
}
