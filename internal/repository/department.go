package repository

import (
	"context"
	"orgstruct/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{db: db}
}

func (r *DepartmentRepository) Create(ctx context.Context, depart *models.Department) error {
	return r.db.WithContext(ctx).Create(depart).Error
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id int) (*models.Department, error) {
	var depart models.Department
	err := r.db.WithContext(ctx).First(&depart, id).Error
	return &depart, err
}

func (r *DepartmentRepository) GetByIDWithTree(ctx context.Context, id int, depth int, includeEmployees bool) (*models.Department, error) {
	var dept models.Department
	if err := r.db.WithContext(ctx).First(&dept, id).Error; err != nil {
		return nil, err
	}
	if err := r.loadChildren(ctx, &dept, depth, includeEmployees); err != nil {
		return nil, err
	}
	return &dept, nil
}

// рекурсивно подгружаем дочерние элементы до нужной глубины.
func (r *DepartmentRepository) loadChildren(ctx context.Context, dept *models.Department, depth int, includeEmployees bool) error {
	if includeEmployees {
		if err := r.db.WithContext(ctx).Where("department_id = ?", dept.ID).Order("created_at").Find(&dept.Employees).Error; err != nil {
			return err
		}
	}

	if depth <= 0 {
		return nil
	}

	if err := r.db.WithContext(ctx).Where("parent_id = ?", dept.ID).Find(&dept.Children).Error; err != nil {
		return err
	}

	for i := range dept.Children {
		if err := r.loadChildren(ctx, &dept.Children[i], depth-1, includeEmployees); err != nil {
			return err
		}
	}
	return nil
}

func (r *DepartmentRepository) Update(ctx context.Context, depart *models.Department) error {
	return r.db.WithContext(ctx).Save(depart).Error
}

func (r *DepartmentRepository) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, id).Error
}

// рекурсивно переводим сотрудников всего поддерева в целевой отдел.
func (r *DepartmentRepository) TransferAllDescendantEmployees(ctx context.Context, rootID, toDeptID int) error {
	var descendantIDs []int

	// WITH RECURSIVE — стандартный способ обходить деревья в PostgreSQL.
	// Запрос строит поддерево вниз от rootID и возвращает все ID.
	query := `
		WITH RECURSIVE subtree AS (
			SELECT id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id FROM departments d
			INNER JOIN subtree s ON d.parent_id = s.id
		)
		SELECT id FROM subtree
	`
	if err := r.db.WithContext(ctx).Raw(query, rootID).Scan(&descendantIDs).Error; err != nil {
		return err
	}

	if len(descendantIDs) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("department_id IN ?", descendantIDs).
		Update("department_id", toDeptID).Error
}

// проверяем, является ли candidateID потомком rootID.
// Используется для защиты от циклов при PATCH /departments/{id}.
func (r *DepartmentRepository) IsDescendant(ctx context.Context, rootID, candidateID int) (bool, error) {
	var count int64
	query := `
		WITH RECURSIVE subtree AS (
			SELECT id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id FROM departments d
			INNER JOIN subtree s ON d.parent_id = s.id
		)
		SELECT COUNT(*) FROM subtree WHERE id = ?
	`
	if err := r.db.WithContext(ctx).Raw(query, rootID, candidateID).Scan(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// проверяем уникальность имени среди других отделов
// excludeID — ID самого отдела при обновлении, чтобы он не конфликтовал сам с собой.
func (r *DepartmentRepository) ExistsByNameAndParent(ctx context.Context, name string, parentID *int, excludeID int) (bool, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&models.Department{}).
		Where("name = ? AND id != ?", name, excludeID)

	if parentID == nil {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", *parentID)
	}

	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
