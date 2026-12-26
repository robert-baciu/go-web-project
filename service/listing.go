package service

import (
	"context"
	"fmt"
	"strings"

	"bitswap/model"
	"bitswap/repository"
)

type ListingService struct {
	repo *repository.ListingRepository
}

func NewListingService(repo *repository.ListingRepository) *ListingService {
	return &ListingService{
		repo: repo,
	}
}

func (s *ListingService) Create(ctx context.Context, listing model.Listing) (model.Listing, error) {
	listing.Title = strings.TrimSpace(listing.Title)
	listing.Description = strings.TrimSpace(listing.Description)

	if listing.Title == "" {
		return model.Listing{}, fmt.Errorf("%w: title is empty", ErrInvalidField)
	}
	if listing.Price < 0 {
		return model.Listing{}, fmt.Errorf("%w: price is negative", ErrInvalidField)
	}
	if listing.Condition != "new" && listing.Condition != "used" {
		return model.Listing{}, fmt.Errorf("%w: condition must be new or used", ErrInvalidField)
	}

	created, err := s.repo.Create(ctx, listing)
	if err != nil {
		return model.Listing{}, err
	}

	return created, nil
}

func (s *ListingService) GetByID(ctx context.Context, id int) (model.Listing, error) {
	listing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Listing{}, err
	}

	return listing, nil
}

func (s *ListingService) Delete(ctx context.Context, id, userID int) error {
	listing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if listing.UserID != userID {
		return ErrForbidden
	}

	return s.repo.Delete(ctx, id)
}
