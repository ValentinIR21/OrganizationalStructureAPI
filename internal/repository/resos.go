package repository

import (
	"context"
	"orgstruct/internal/models"
)

// DepRepository описывает методы для работы с подразделениями
type DepRepository interface {
	Create(ctx context.Context, depart *models.Department) error
	GetById(ctx context.Context, id int) (*models.Department, error)
	GetDetailed(ctx context.Context, id int, depth int, includeEmployees bool) (*models.Department, error)
	Update(ctx context.Context, depart *models.Department) error
	Delete(ctx context.Context, id uint) error

	// Методы для бизнес-логики
	TransferAllDescendantEmployees(rootID, toDepartID int) error
	IsDescendant(rootID, candidateID int) (bool, error)
	ExistsByNameAndParent(name string, parentID *int, excludeID int) (bool, error)
}

// EmplRepository описывает методы для работы с сотрудниками
type EmplRepository interface {
	Create(ctx context.Context, emp *models.Employee) error
	DepartmentExists(ctx context.Context, id int) (bool, error)
	Delete(ctx context.Context, id int) error
}
