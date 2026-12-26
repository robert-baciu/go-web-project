package repository

import (
	"context"
	"errors"

	"bitswap/model"

	"gorm.io/gorm"
)

type ListingRepository struct {
	db *gorm.DB
}

func NewListingRepository(db *gorm.DB) *ListingRepository {
	return &ListingRepository{db: db}
}

func (r *ListingRepository) Create(ctx context.Context, listing model.Listing) (model.Listing, error) {
	err := r.db.WithContext(ctx).Create(&listing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Listing{}, ErrNotFound
	}

	return listing, nil
}

func (r *ListingRepository) GetByID(ctx context.Context, id int) (model.Listing, error) {
	var listing model.Listing
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&listing).Error; err != nil {
		return model.Listing{}, translateError(err)
	}

	return listing, nil
}

func (r *ListingRepository) Delete(ctx context.Context, id int) error {
	res := r.db.WithContext(ctx).Delete(&model.Listing{}, id)
	if res.Error != nil {
		return translateError(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
