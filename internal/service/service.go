package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pararti/effective-mobile/internal/models"
	"github.com/pararti/effective-mobile/internal/repository"
)

type Service struct {
	repoSub *repository.SubscriptionsRepo
	repoSvc *repository.ServicesRepo
	logger  *slog.Logger
}

func New(sub *repository.SubscriptionsRepo, svcRepo *repository.ServicesRepo, l *slog.Logger) *Service {
	return &Service{repoSub: sub, repoSvc: svcRepo, logger: l}
}

func (s *Service) Create(ctx context.Context, in *models.Subscription, serviceNameOpt *string, autoCreate bool) (*models.Subscription, error) {
	if in.Price < 0 {
		return nil, models.ErrInvalidPrice
	}
	sid, err := s.ResolveServiceID(ctx, &in.ServiceID, serviceNameOpt, autoCreate)
	if err != nil {
		return nil, err
	}
	in.ServiceID = sid
	if err := s.repoSub.Create(ctx, in); err != nil {
		return nil, err
	}

	if svc, err := s.repoSvc.GetByID(ctx, sid); err == nil {
		in.ServiceName = svc.Name
	}
	return in, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	return s.repoSub.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, in *models.Subscription, serviceNameOpt *string, autoCreate bool) (*models.Subscription, error) {
	if in.Price < 0 {
		return nil, models.ErrInvalidPrice
	}
	sid, err := s.ResolveServiceID(ctx, &in.ServiceID, serviceNameOpt, autoCreate)
	if err != nil {
		return nil, err
	}
	in.ServiceID = sid
	out, err := s.repoSub.Update(ctx, id, in)
	if err != nil {
		return nil, err
	}
	if svc, err := s.repoSvc.GetByID(ctx, sid); err == nil {
		out.ServiceName = svc.Name
	}
	return out, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repoSub.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, f repository.ListFilter) ([]models.Subscription, error) {
	return s.repoSub.List(ctx, f)
}

func (s *Service) Total(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int64, error) {
	if to.Before(from) {
		return 0, errors.New("invalid period: to < from")
	}
	return s.repoSub.Total(ctx, from, to, userID, serviceName)
}

func (s *Service) ResolveServiceID(ctx context.Context, id *uuid.UUID, name *string, autoCreate bool) (uuid.UUID, error) {
	switch {
	case id != nil:
		if _, err := s.repoSvc.GetByID(ctx, *id); err != nil {
			return uuid.Nil, err
		}
		return *id, nil
	case name != nil && strings.TrimSpace(*name) != "":
		if svc, err := s.repoSvc.GetByName(ctx, *name); err == nil {
			return svc.ID, nil
		}
		if autoCreate {
			svc, err := s.repoSvc.Create(ctx, *name)
			if err != nil {
				return uuid.Nil, err
			}
			return svc.ID, nil
		}
		return uuid.Nil, fmt.Errorf("service not found: %s", *name)
	default:
		return uuid.Nil, fmt.Errorf("either service_id or service_name is required")
	}
}

// Services CRUD

func (s *Service) CreateService(ctx context.Context, name string) (*models.Service, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if svc, err := s.repoSvc.GetByName(ctx, name); err == nil {
		return svc, nil
	}
	return s.repoSvc.Create(ctx, name)
}

func (s *Service) GetServiceByID(ctx context.Context, id uuid.UUID) (*models.Service, error) {
	return s.repoSvc.GetByID(ctx, id)
}

func (s *Service) UpdateService(ctx context.Context, id uuid.UUID, name string) (*models.Service, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	return s.repoSvc.Update(ctx, id, name)
}

func (s *Service) DeleteService(ctx context.Context, id uuid.UUID) error {
	return s.repoSvc.Delete(ctx, id)
}

func (s *Service) ListServices(ctx context.Context, q string, limit, offset int) ([]models.Service, error) {
	return s.repoSvc.List(ctx, q, limit, offset)
}
