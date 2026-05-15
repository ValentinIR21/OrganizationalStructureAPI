package service

import (
	"context"
	"orgstruct/internal/models"
)

type mockDeptRepo struct {
	createFn                         func(ctx context.Context, d *models.Department) error
	getByIDFn                        func(ctx context.Context, id int) (*models.Department, error)
	getByIDWithTreeFn                func(ctx context.Context, id int, depth int, includeEmployees bool) (*models.Department, error)
	updateFn                         func(ctx context.Context, d *models.Department) error
	deleteFn                         func(ctx context.Context, id int) error
	transferAllDescendantEmployeesFn func(ctx context.Context, rootID, toDeptID int) error
	isDescendantFn                   func(ctx context.Context, rootID, candidateID int) (bool, error)
	existsByNameAndParentFn          func(ctx context.Context, name string, parentID *int, excludeID int) (bool, error)
}

func (m *mockDeptRepo) Create(ctx context.Context, d *models.Department) error {
	return m.createFn(ctx, d)
}
func (m *mockDeptRepo) GetByID(ctx context.Context, id int) (*models.Department, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDeptRepo) GetByIDWithTree(ctx context.Context, id int, depth int, includeEmployees bool) (*models.Department, error) {
	return m.getByIDWithTreeFn(ctx, id, depth, includeEmployees)
}
func (m *mockDeptRepo) Update(ctx context.Context, d *models.Department) error {
	return m.updateFn(ctx, d)
}
func (m *mockDeptRepo) Delete(ctx context.Context, id int) error {
	return m.deleteFn(ctx, id)
}
func (m *mockDeptRepo) TransferAllDescendantEmployees(ctx context.Context, rootID, toDeptID int) error {
	return m.transferAllDescendantEmployeesFn(ctx, rootID, toDeptID)
}
func (m *mockDeptRepo) IsDescendant(ctx context.Context, rootID, candidateID int) (bool, error) {
	return m.isDescendantFn(ctx, rootID, candidateID)
}
func (m *mockDeptRepo) ExistsByNameAndParent(ctx context.Context, name string, parentID *int, excludeID int) (bool, error) {
	return m.existsByNameAndParentFn(ctx, name, parentID, excludeID)
}

type mockEmplRepo struct {
	createFn           func(ctx context.Context, emp *models.Employee) error
	departmentExistsFn func(ctx context.Context, id int) (bool, error)
}

func (m *mockEmplRepo) Create(ctx context.Context, emp *models.Employee) error {
	return m.createFn(ctx, emp)
}
func (m *mockEmplRepo) DepartmentExists(ctx context.Context, id int) (bool, error) {
	return m.departmentExistsFn(ctx, id)
}
