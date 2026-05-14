package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"orgstruct/internal/models"
	"orgstruct/internal/repository"
)

type EmplService interface {
	Create(ctx context.Context, input CreateEmplInput) (*models.Employee, error)
}

type emplService struct {
	repo   repository.EmplRepository
	logger *slog.Logger
}

func NewEmplService(repo repository.EmplRepository, logger *slog.Logger) EmplService {
	return &emplService{
		repo:   repo,
		logger: logger,
	}
}

type CreateEmplInput struct {
	DepartmentID int
	FullName     string     `json:"full_name"`
	Position     string     `json:"position"`
	HiredAt      *time.Time `json:"hired_at"`
}

func (s *emplService) Create(ctx context.Context, input CreateEmplInput) (*models.Employee, error) {
	fullName := strings.TrimSpace(input.FullName)
	position := strings.TrimSpace(input.Position)

	s.logger.Info("(service) Попытка создания сотрудника",
		"full_name", fullName,
		"dept_id", input.DepartmentID,
	)

	// Валидация данных
	if fullName == "" || len(fullName) > 200 {
		s.logger.Warn("(service) Некорректное имя сотрудника", "full_name", fullName)
		return nil, fmt.Errorf("%w: full_name должен быть от 1 до 200 символов", ErrBadRequest)
	}
	if position == "" || len(position) > 200 {
		s.logger.Warn("(service) Некорректная позиция сотрудника", "position", position)
		return nil, fmt.Errorf("%w: position должен быть от 1 до 200 символов", ErrBadRequest)
	}

	// Проверка существования отдела
	exists, err := s.repo.DepartmentExists(ctx, input.DepartmentID)
	if err != nil {
		s.logger.Error("(service) Ошибка при проверке существования отдела", "dept_id", input.DepartmentID, "error", err)
		return nil, err
	}
	if !exists {
		s.logger.Warn("(service) Подразделение не найдено", "dept_id", input.DepartmentID)
		return nil, fmt.Errorf("%w: подразделение", ErrNotFound)
	}

	emp := &models.Employee{
		DepartmentID: input.DepartmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      input.HiredAt,
	}

	// Сохранение в базу
	if err := s.repo.Create(ctx, emp); err != nil {
		s.logger.Error("(service) Ошибка при сохранении сотрудника в БД", "error", err)
		return nil, err
	}

	s.logger.Info("(service) Сотрудник успешно создан", "id", emp.ID, "dept_id", emp.DepartmentID)
	return emp, nil
}
