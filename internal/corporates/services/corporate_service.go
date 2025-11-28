package services

import (
	"context"
	"errors"

	"abcen-api/hooks"
	"abcen-api/internal/corporates/models/dao"
	"abcen-api/internal/corporates/models/dto"
	"abcen-api/internal/corporates/repositories"
)

type CorporateService struct {
	corporateRepo repositories.CorporateRepositoryInterface
	hookManager   *hooks.HookManager
}

func NewCorporateService(corporateRepo repositories.CorporateRepositoryInterface, hookManager *hooks.HookManager) *CorporateService {
	return &CorporateService{
		corporateRepo: corporateRepo,
		hookManager:   hookManager,
	}
}

func (s *CorporateService) CreateCorporate(ctx context.Context, req *dto.CreateCorporateRequest) (*dao.Corporate, error) {
	corporate := &dao.Corporate{
		Name: req.Name,
	}

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreCreateHooks(ctx, "corporate_create", corporate); err != nil {
		return nil, err
	}

	err := s.corporateRepo.CreateCorporate(ctx, corporate)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostCreateHooks(ctx, "corporate_create", corporate, err); postHookErr != nil {
		return nil, postHookErr
	}

	if err != nil {
		return nil, err
	}
	return corporate, nil
}

func (s *CorporateService) GetCorporateByID(ctx context.Context, id uint) (*dao.Corporate, error) {
	corporate, err := s.corporateRepo.GetCorporateByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if corporate == nil {
		return nil, errors.New("corporate not found")
	}
	return corporate, nil
}

func (s *CorporateService) GetAllCorporates(ctx context.Context) ([]dao.Corporate, error) {
	return s.corporateRepo.GetAllCorporates(ctx)
}

func (s *CorporateService) UpdateCorporate(ctx context.Context, id uint, req *dto.UpdateCorporateRequest) (*dao.Corporate, error) {
	corporate, err := s.corporateRepo.GetCorporateByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if corporate == nil {
		return nil, errors.New("corporate not found")
	}

	corporate.Name = req.Name

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreUpdateHooks(ctx, "corporate_update", corporate); err != nil {
		return nil, err
	}

	err = s.corporateRepo.UpdateCorporate(ctx, corporate)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostUpdateHooks(ctx, "corporate_update", corporate, err); postHookErr != nil {
		return nil, postHookErr
	}

	if err != nil {
		return nil, err
	}
	return corporate, nil
}

func (s *CorporateService) DeleteCorporate(ctx context.Context, id uint) error {
	corporate, err := s.corporateRepo.GetCorporateByID(ctx, id)
	if err != nil {
		return err
	}
	if corporate == nil {
		return errors.New("corporate not found")
	}

	// Example of using a pre-hook
	if err := s.hookManager.ExecutePreDeleteHooks(ctx, "corporate_delete", corporate); err != nil {
		return err
	}

	err = s.corporateRepo.DeleteCorporate(ctx, id)

	// Example of using a post-hook
	if postHookErr := s.hookManager.ExecutePostDeleteHooks(ctx, "corporate_delete", corporate, err); postHookErr != nil {
		return postHookErr
	}

	return err
}
