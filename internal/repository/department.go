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

func (r *DepartmentRepository) GetById(ctx context.Context, id int) (*models.Department, error) {

	var depart models.Department

	err := r.db.WithContext(ctx).First(&depart, id).Error

	return &depart, err
}

func (r *DepartmentRepository) GetByWithThree(ctx context.Context, id int, depart int, employees bool) (*models.Department, error) {
	var dept models.Department

	if err := r.db.WithContext(ctx).First(&dept, id).Error; err != nil {
		return nil, err
	}

	if err := r.loadChildren(r.db, &dept, depart, employees); err != nil {
		return nil, err
	}
	return &dept, nil
}

// loadChildren — рекурсивно подгружает дочерние элементы до нужной глубины
func (r *DepartmentRepository) loadChildren(db *gorm.DB, dept *models.Department, depth int, includeEmployees bool) error {
	if includeEmployees {
		if err := db.Where("department_id = ?", dept.ID).
			Order("created_at").
			Find(&dept.Employees).Error; err != nil {
			return err
		}
	}

	if depth <= 0 {
		return nil
	}

	if err := db.Where("parent_id = ?", dept.ID).Find(&dept.Children).Error; err != nil {
		return err
	}

	for i := range dept.Children {
		if err := r.loadChildren(db, &dept.Children[i], depth-1, includeEmployees); err != nil {
			return err
		}
	}
	return nil
}

func (r *DepartmentRepository) Update(ctx context.Context, depart *models.Department) error {
	return r.db.WithContext(ctx).Save(depart).Error
}

func (r *DepartmentRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, id).Error
}

func (r *DepartmentRepository) TransferEmployees(ctx context.Context, fromDepartID, toDepartID uint) error {
	return r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("department_id = ?", fromDepartID).
		Update("department_id", toDepartID).Error
}

// рекурсивно переводит сотрудников всего поддерева
func (r *DepartmentRepository) TransferAllDescendantEmployees(rootID, toDepartID int) error {
	var descendantID []int
	query := `
		WITH RECURSIVE subtree AS (
			SELECT id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id FROM departments d
			INNER JOIN subtree s ON d.parent_id = s.id
		)
		SELECT id FROM subtree
	`
	if err := r.db.Raw(query, rootID).Scan(&descendantID).Error; err != nil {
		return err
	}

	if len(descendantID) == 0 {
		return nil
	}

	return r.db.Model(&models.Employee{}).
		Where("department_id IN ?", descendantID).
		Update("department_id", toDepartID).Error
}

// IsDescendant проверяет, является ли candidateID потомком rootID
func (r *DepartmentRepository) IsDescendant(rootID, candidateID int) (bool, error) {
	var count int
	query := `
		WITH RECURSIVE subtree AS (
			SELECT id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id FROM departments d
			INNER JOIN subtree s ON d.parent_id = s.id
		)
		SELECT COUNT(*) FROM subtree WHERE id = ?
	`
	if err := r.db.Raw(query, rootID, candidateID).Scan(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// проверяет уникальность имени
func (r *DepartmentRepository) ExistsByNameAndParent(name string, parentID *int, excludeID int) (bool, error) {
	var count int64
	q := r.db.Model(&models.Department{}).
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

func (r *DepartmentRepository) Close() error {

	sqlDB, err := r.db.DB()

	if err != nil {
		return nil
	}

	return sqlDB.Close()
}
