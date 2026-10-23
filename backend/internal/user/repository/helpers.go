package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
)

// contactColumns maps a contact type to its column on investor_users and
// partner_users. Columns are only ever taken from here, never from input.
var contactColumns = map[string]string{
	config.PhoneNumber: "phone_number",
	config.Email:       "email",
}

// contactLabels is how each contact type is named in user-facing errors.
var contactLabels = map[string]string{
	config.PhoneNumber: "mobile number",
	config.Email:       "email",
}

// createIfAbsent inserts record unless a row already has the same value in
// uniqueColumn. Returns true if a row was inserted. Safe when two logins for the
// same contact run at once.
func createIfAbsent[T any](ctx context.Context, db *gorm.DB, record *T, uniqueColumn string) (bool, error) {
	result := db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: uniqueColumn}}, DoNothing: true}).
		Create(record)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

// attachContact sets a verified contact on a user row that doesn't have one of
// that type yet. The check and the write are one UPDATE, so two concurrent calls
// can't both succeed. Returns ErrContactAlreadySet if the user already has a
// contact of that type, and ContactInUseError if another user holds the value.
func attachContact(ctx context.Context, db *gorm.DB, model any, userID, contactType, value string) error {
	column, ok := contactColumns[contactType]
	if !ok {
		return fmt.Errorf("%w: unsupported contact type %q", apperrors.ErrInvalidInput, contactType)
	}
	result := db.WithContext(ctx).Model(model).
		Where("id = ? AND "+column+" IS NULL", userID).
		Update(column, value)
	if result.Error != nil {
		if isUniqueViolation(result.Error) {
			return &apperrors.ContactInUseError{ContactLabel: contactLabels[contactType]}
		}
		return fmt.Errorf("failed to attach contact: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return apperrors.ErrContactAlreadySet
	}
	return nil
}

// firstOrError loads the first row matching query into dest, returning notFound
// when there is none.
func firstOrError(db *gorm.DB, dest any, notFound error, query string, args ...any) error {
	err := db.Where(query, args...).First(dest).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound
	}
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == config.PGUniqueViolationCode
}
