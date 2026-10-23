package service

import (
	"context"

	"gorm.io/gorm"
)

// GormTransactionRunner is the TransactionRunner backed by GORM.
type GormTransactionRunner struct {
	db *gorm.DB
}

func NewGormTransactionRunner(db *gorm.DB) *GormTransactionRunner {
	return &GormTransactionRunner{db: db}
}

func (r *GormTransactionRunner) InTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
