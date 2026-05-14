package repository

import (
	"context"
	"orgstruct/internal/models"
)

type DepRepository interface {
	Create(ctx context.Context, depart *models.Department) error
	GetByID(ctx context.Context, id int) (*models.Department, error)
	GetByIDWithTree(ctx context.Context, id int, depth int, includeEmployees bool) (*models.Department, error)
	Update(ctx context.Context, depart *models.Department) error
	Delete(ctx context.Context, id int) error

	TransferAllDescendantEmployees(ctx context.Context, rootID, toDeptID int) error
	IsDescendant(ctx context.Context, rootID, candidateID int) (bool, error)
	ExistsByNameAndParent(ctx context.Context, name string, parentID *int, excludeID int) (bool, error)
}

type EmplRepository interface {
	Create(ctx context.Context, emp *models.Employee) error
	DepartmentExists(ctx context.Context, id int) (bool, error)
}
