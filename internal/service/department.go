package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog" // Импортируем slog
	"strings"

	"orgstruct/internal/models"
	"orgstruct/internal/repository"
)

var (
	ErrNotFound   = errors.New("не найдено")
	ErrConflict   = errors.New("конфликт")
	ErrBadRequest = errors.New("некорректный запрос")
)

type DeptService interface {
	Create(ctx context.Context, input CreateDeptInput) (*models.Department, error)
	Get(ctx context.Context, input GetDeptInput) (*models.Department, error)
	Update(ctx context.Context, input UpdateDeptInput) (*models.Department, error)
	Delete(ctx context.Context, input DeleteDeptInput) error
}

type deptService struct {
	repo   repository.DepRepository
	logger *slog.Logger
}

func NewDeptService(repo repository.DepRepository, logger *slog.Logger) DeptService {
	return &deptService{
		repo:   repo,
		logger: logger,
	}
}

type CreateDeptInput struct {
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id"`
}

type GetDeptInput struct {
	ID               int
	Depth            int
	IncludeEmployees bool
}

type UpdateDeptInput struct {
	ID       int
	Name     *string `json:"name"`
	ParentID **int   `json:"parent_id"`
}

type DeleteDeptInput struct {
	ID                     int
	Mode                   string
	ReassignToDepartmentID *int
}

func (s *deptService) Create(ctx context.Context, input CreateDeptInput) (*models.Department, error) {
	name := strings.TrimSpace(input.Name)
	s.logger.Info("(service) Попытка создания подразделения", "name", name, "parent_id", input.ParentID)

	if name == "" || len(name) > 200 {
		s.logger.Warn("(service) Некорректное имя подразделения", "name", name)
		return nil, fmt.Errorf("%w: name должен быть от 1 до 200 символов", ErrBadRequest)
	}

	if input.ParentID != nil {
		if _, err := s.repo.GetByID(ctx, *input.ParentID); err != nil {
			s.logger.Warn("(service) Родительское подразделение не найдено", "parent_id", *input.ParentID)
			return nil, fmt.Errorf("%w: родительское подразделение", ErrNotFound)
		}
	}

	exists, err := s.repo.ExistsByNameAndParent(ctx, name, input.ParentID, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		s.logger.Warn("(service) Конфликт имен подразделений", "name", name, "parent_id", input.ParentID)
		return nil, fmt.Errorf("%w: подразделение с таким именем уже существует у этого родителя", ErrConflict)
	}

	dept := &models.Department{
		Name:     name,
		ParentID: input.ParentID,
	}
	if err := s.repo.Create(ctx, dept); err != nil {
		s.logger.Error("(service) Ошибка при сохранении подразделения", "error", err)
		return nil, err
	}

	s.logger.Info("(service) Подразделение успешно создано", "id", dept.ID, "name", dept.Name)
	return dept, nil
}

func (s *deptService) Get(ctx context.Context, input GetDeptInput) (*models.Department, error) {
	s.logger.Info("(service) Запрос на получение подразделения", "id", input.ID, "depth", input.Depth)

	if input.Depth < 1 {
		input.Depth = 1
	}
	if input.Depth > 5 {
		input.Depth = 5
	}

	dept, err := s.repo.GetByIDWithTree(ctx, input.ID, input.Depth, input.IncludeEmployees)
	if err != nil {
		s.logger.Warn("(service) Подразделение не найдено", "id", input.ID)
		return nil, fmt.Errorf("%w: подразделение", ErrNotFound)
	}

	return dept, nil
}

func (s *deptService) Update(ctx context.Context, input UpdateDeptInput) (*models.Department, error) {
	s.logger.Info("(service) Попытка обновления подразделения", "id", input.ID)

	dept, err := s.repo.GetByID(ctx, input.ID)
	if err != nil {
		s.logger.Warn("(service) Подразделение для обновления не найдено", "id", input.ID)
		return nil, fmt.Errorf("%w: подразделение", ErrNotFound)
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" || len(name) > 200 {
			return nil, fmt.Errorf("%w: name должен быть от 1 до 200 символов", ErrBadRequest)
		}
		s.logger.Info("(service) Изменение имени подразделения", "id", dept.ID, "old", dept.Name, "new", name)
		dept.Name = name
	}

	if input.ParentID != nil {
		newParentID := *input.ParentID
		s.logger.Info("(service) Попытка смены родителя", "id", dept.ID, "new_parent_id", newParentID)

		if newParentID != nil && *newParentID == dept.ID {
			return nil, fmt.Errorf("%w: подразделение не может быть своим родителем", ErrConflict)
		}

		if newParentID != nil {
			isDesc, err := s.repo.IsDescendant(ctx, dept.ID, *newParentID)
			if err != nil {
				return nil, err
			}
			if isDesc {
				s.logger.Warn("(service) Попытка циклического перемещения", "id", dept.ID, "target_parent", *newParentID)
				return nil, fmt.Errorf("%w: нельзя переместить подразделение внутрь его собственного поддерева", ErrConflict)
			}

			if _, err := s.repo.GetByID(ctx, *newParentID); err != nil {
				return nil, fmt.Errorf("%w: родительское подразделение", ErrNotFound)
			}
		}

		exists, err := s.repo.ExistsByNameAndParent(ctx, dept.Name, newParentID, dept.ID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: подразделение с таким именем уже существует у целевого родителя", ErrConflict)
		}

		dept.ParentID = newParentID
	}

	if err := s.repo.Update(ctx, dept); err != nil {
		s.logger.Error("(service) Ошибка при обновлении в БД", "id", dept.ID, "error", err)
		return nil, err
	}

	s.logger.Info("(service) Подразделение успешно обновлено", "id", dept.ID)
	return dept, nil
}

func (s *deptService) Delete(ctx context.Context, input DeleteDeptInput) error {
	s.logger.Info("(service) Запрос на удаление подразделения", "id", input.ID, "mode", input.Mode)

	if _, err := s.repo.GetByID(ctx, input.ID); err != nil {
		s.logger.Warn("(service) Подразделение для удаления не найдено", "id", input.ID)
		return fmt.Errorf("%w: подразделение", ErrNotFound)
	}

	switch input.Mode {
	case "cascade":
		s.logger.Info("(service) Каскадное удаление", "id", input.ID)
		return s.repo.Delete(ctx, input.ID)

	case "reassign":
		if input.ReassignToDepartmentID == nil {
			return fmt.Errorf("%w: reassign_to_department_id обязателен при mode=reassign", ErrBadRequest)
		}

		targetID := *input.ReassignToDepartmentID
		s.logger.Info("(service) Удаление с переназначением сотрудников", "id", input.ID, "target_id", targetID)

		if _, err := s.repo.GetByID(ctx, targetID); err != nil {
			s.logger.Warn("(service) Целевое подразделение для переназначения не найдено", "target_id", targetID)
			return fmt.Errorf("%w: целевое подразделение для reassign", ErrNotFound)
		}

		if err := s.repo.TransferAllDescendantEmployees(ctx, input.ID, targetID); err != nil {
			s.logger.Error("(service) Ошибка при переносе сотрудников", "id", input.ID, "error", err)
			return err
		}

		return s.repo.Delete(ctx, input.ID)

	default:
		s.logger.Warn("(service) Некорректный режим удаления", "mode", input.Mode)
		return fmt.Errorf("%w: mode должен быть 'cascade' или 'reassign'", ErrBadRequest)
	}
}
