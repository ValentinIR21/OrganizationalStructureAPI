package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"orgstruct/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func noopLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
}

func neverCalledGetByID(t *testing.T) func(context.Context, int) (*models.Department, error) {
	return func(_ context.Context, id int) (*models.Department, error) {
		t.Errorf("GetByID не должен был вызываться (id=%d)", id)
		return nil, nil
	}
}

// Create
func TestDeptService_Create(t *testing.T) {
	tests := []struct {
		name  string
		input CreateDeptInput
		// что вернёт mock при проверке существования родителя
		parentExists bool
		parentErr    error
		// что вернёт mock при проверке уникальности имени
		nameExists    bool
		nameExistsErr error
		// что вернёт mock при сохранении
		createErr error
		wantErr   bool
		targetErr error
	}{
		{
			name:       "успешное создание корневого отдела",
			input:      CreateDeptInput{Name: "Engineering"},
			nameExists: false,
			wantErr:    false,
		},
		{
			name:      "пустое имя",
			input:     CreateDeptInput{Name: ""},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:      "имя из пробелов — обрезается в пустую строку",
			input:     CreateDeptInput{Name: "   "},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:      "имя длиннее 200 символов",
			input:     CreateDeptInput{Name: string(make([]byte, 201))},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:         "родитель не существует",
			input:        CreateDeptInput{Name: "Backend", ParentID: intPtr(99)},
			parentExists: false,
			parentErr:    errors.New("record not found"),
			wantErr:      true,
			targetErr:    ErrNotFound,
		},
		{
			name:       "дублирующееся имя в том же родителе",
			input:      CreateDeptInput{Name: "Backend"},
			nameExists: true,
			wantErr:    true,
			targetErr:  ErrConflict,
		},
		{
			name:          "ошибка БД при проверке уникальности",
			input:         CreateDeptInput{Name: "Backend"},
			nameExistsErr: errors.New("db connection lost"),
			wantErr:       true,
		},
		{
			name:      "ошибка БД при создании",
			input:     CreateDeptInput{Name: "Backend"},
			createErr: errors.New("insert failed"),
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockDeptRepo{
				getByIDFn: func(_ context.Context, id int) (*models.Department, error) {
					if tt.parentErr != nil {
						return nil, tt.parentErr
					}
					return &models.Department{ID: id}, nil
				},
				existsByNameAndParentFn: func(_ context.Context, _ string, _ *int, _ int) (bool, error) {
					return tt.nameExists, tt.nameExistsErr
				},
				createFn: func(_ context.Context, d *models.Department) error {
					if tt.createErr != nil {
						return tt.createErr
					}
					d.ID = 1 // симулируем автоинкремент
					return nil
				},
			}

			svc := NewDeptService(repo, noopLogger())
			got, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.targetErr != nil {
					assert.True(t, errors.Is(err, tt.targetErr),
						"ожидали ошибку %v, получили %v", tt.targetErr, err)
				}
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.NotNil(t, got)
				// после TrimSpace имя должно совпадать
				assert.Equal(t, tt.input.Name, got.Name)
			}
		})
	}
}

// Get
func TestDeptService_Get(t *testing.T) {
	existingDept := &models.Department{
		ID:   1,
		Name: "Engineering",
		Children: []models.Department{
			{ID: 2, Name: "Backend"},
		},
	}

	tests := []struct {
		name       string
		input      GetDeptInput
		repoResult *models.Department
		repoErr    error
		wantErr    bool
		targetErr  error
	}{
		{
			name:       "успешное получение с деревом",
			input:      GetDeptInput{ID: 1, Depth: 2, IncludeEmployees: true},
			repoResult: existingDept,
			wantErr:    false,
		},
		{
			name:      "отдел не найден",
			input:     GetDeptInput{ID: 999, Depth: 1},
			repoErr:   errors.New("record not found"),
			wantErr:   true,
			targetErr: ErrNotFound,
		},
		{
			name:       "depth < 1 — приводится к 1",
			input:      GetDeptInput{ID: 1, Depth: 0},
			repoResult: existingDept,
			wantErr:    false,
		},
		{
			name:       "depth > 5 — приводится к 5",
			input:      GetDeptInput{ID: 1, Depth: 10},
			repoResult: existingDept,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockDeptRepo{
				getByIDWithTreeFn: func(_ context.Context, id int, depth int, includeEmployees bool) (*models.Department, error) {
					// Проверяем что depth в допустимых пределах
					assert.GreaterOrEqual(t, depth, 1)
					assert.LessOrEqual(t, depth, 5)
					return tt.repoResult, tt.repoErr
				},
			}

			svc := NewDeptService(repo, noopLogger())
			got, err := svc.Get(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.targetErr != nil {
					assert.True(t, errors.Is(err, tt.targetErr))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.repoResult, got)
			}
		})
	}
}

// Update
func TestDeptService_Update(t *testing.T) {
	baseDept := &models.Department{ID: 1, Name: "Engineering", ParentID: nil}

	tests := []struct {
		name         string
		input        UpdateDeptInput
		getByIDErr   error
		isDescendant bool
		isDescErr    error
		nameExists   bool
		updateErr    error
		wantErr      bool
		targetErr    error
	}{
		{
			name:    "успешное переименование",
			input:   UpdateDeptInput{ID: 1, Name: strPtr("Backend Team")},
			wantErr: false,
		},
		{
			name:       "отдел не найден",
			input:      UpdateDeptInput{ID: 999},
			getByIDErr: errors.New("not found"),
			wantErr:    true,
			targetErr:  ErrNotFound,
		},
		{
			name:      "попытка сделать себя своим родителем",
			input:     UpdateDeptInput{ID: 1, ParentID: ptrPtr(1)},
			wantErr:   true,
			targetErr: ErrConflict,
		},
		{
			name:         "попытка создать цикл в дереве",
			input:        UpdateDeptInput{ID: 1, ParentID: ptrPtr(2)},
			isDescendant: true,
			wantErr:      true,
			targetErr:    ErrConflict,
		},
		{
			name:       "конфликт имён у нового родителя",
			input:      UpdateDeptInput{ID: 1, ParentID: ptrPtr(3)},
			nameExists: true,
			wantErr:    true,
			targetErr:  ErrConflict,
		},
		{
			name:      "пустое имя",
			input:     UpdateDeptInput{ID: 1, Name: strPtr("")},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:    "перенос в корень (parent_id = null)",
			input:   UpdateDeptInput{ID: 1, ParentID: ptrPtrNil()},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockDeptRepo{
				getByIDFn: func(_ context.Context, id int) (*models.Department, error) {
					if tt.getByIDErr != nil {
						return nil, tt.getByIDErr
					}
					// Копируем чтобы тесты не влияли друг на друга
					d := *baseDept
					return &d, nil
				},
				isDescendantFn: func(_ context.Context, rootID, candidateID int) (bool, error) {
					return tt.isDescendant, tt.isDescErr
				},
				existsByNameAndParentFn: func(_ context.Context, _ string, _ *int, _ int) (bool, error) {
					return tt.nameExists, nil
				},
				updateFn: func(_ context.Context, d *models.Department) error {
					return tt.updateErr
				},
			}

			svc := NewDeptService(repo, noopLogger())
			got, err := svc.Update(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.targetErr != nil {
					assert.True(t, errors.Is(err, tt.targetErr),
						"ожидали %v, получили %v", tt.targetErr, err)
				}
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, got)
			}
		})
	}
}

// Delete
func TestDeptService_Delete(t *testing.T) {
	existingDept := &models.Department{ID: 1, Name: "Engineering"}

	tests := []struct {
		name        string
		input       DeleteDeptInput
		getErr      error
		transferErr error
		deleteErr   error
		wantErr     bool
		targetErr   error
	}{
		{
			name:    "cascade — успешно",
			input:   DeleteDeptInput{ID: 1, Mode: "cascade"},
			wantErr: false,
		},
		{
			name:      "cascade — отдел не найден",
			input:     DeleteDeptInput{ID: 999, Mode: "cascade"},
			getErr:    errors.New("not found"),
			wantErr:   true,
			targetErr: ErrNotFound,
		},
		{
			name:      "некорректный mode",
			input:     DeleteDeptInput{ID: 1, Mode: "drop"},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:      "reassign без reassign_to_department_id",
			input:     DeleteDeptInput{ID: 1, Mode: "reassign"},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:    "reassign — успешно",
			input:   DeleteDeptInput{ID: 1, Mode: "reassign", ReassignToDepartmentID: intPtr(2)},
			wantErr: false,
		},
		{
			name:      "reassign — целевой отдел не найден",
			input:     DeleteDeptInput{ID: 1, Mode: "reassign", ReassignToDepartmentID: intPtr(999)},
			wantErr:   true,
			targetErr: ErrNotFound,
		},
		{
			name:        "reassign — ошибка при переносе сотрудников",
			input:       DeleteDeptInput{ID: 1, Mode: "reassign", ReassignToDepartmentID: intPtr(2)},
			transferErr: errors.New("db error"),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockDeptRepo{
				getByIDFn: func(_ context.Context, id int) (*models.Department, error) {
					if tt.getErr != nil && id == 1 {
						return nil, tt.getErr
					}
					// Целевой отдел (id=2) существует, если нет явной ошибки для него
					if id == 999 {
						return nil, errors.New("not found")
					}
					return existingDept, nil
				},
				transferAllDescendantEmployeesFn: func(_ context.Context, rootID, toDeptID int) error {
					return tt.transferErr
				},
				deleteFn: func(_ context.Context, id int) error {
					return tt.deleteErr
				},
			}

			svc := NewDeptService(repo, noopLogger())
			err := svc.Delete(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.targetErr != nil {
					assert.True(t, errors.Is(err, tt.targetErr),
						"ожидали %v, получили %v", tt.targetErr, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Create
func TestEmplService_Create(t *testing.T) {
	tests := []struct {
		name          string
		input         CreateEmplInput
		deptExists    bool
		deptExistsErr error
		createErr     error
		wantErr       bool
		targetErr     error
	}{
		{
			name:       "успешное создание сотрудника",
			input:      CreateEmplInput{DepartmentID: 1, FullName: "Ivan Ivanov", Position: "Go Developer"},
			deptExists: true,
			wantErr:    false,
		},
		{
			name:      "пустой full_name",
			input:     CreateEmplInput{DepartmentID: 1, FullName: "", Position: "Dev"},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:      "пустая position",
			input:     CreateEmplInput{DepartmentID: 1, FullName: "Ivan", Position: ""},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:      "full_name только из пробелов",
			input:     CreateEmplInput{DepartmentID: 1, FullName: "   ", Position: "Dev"},
			wantErr:   true,
			targetErr: ErrBadRequest,
		},
		{
			name:       "отдел не существует",
			input:      CreateEmplInput{DepartmentID: 999, FullName: "Ivan", Position: "Dev"},
			deptExists: false,
			wantErr:    true,
			targetErr:  ErrNotFound,
		},
		{
			name:          "ошибка БД при проверке отдела",
			input:         CreateEmplInput{DepartmentID: 1, FullName: "Ivan", Position: "Dev"},
			deptExistsErr: errors.New("connection reset"),
			wantErr:       true,
		},
		{
			name:       "ошибка БД при создании сотрудника",
			input:      CreateEmplInput{DepartmentID: 1, FullName: "Ivan", Position: "Dev"},
			deptExists: true,
			createErr:  errors.New("insert failed"),
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockEmplRepo{
				departmentExistsFn: func(_ context.Context, id int) (bool, error) {
					return tt.deptExists, tt.deptExistsErr
				},
				createFn: func(_ context.Context, emp *models.Employee) error {
					if tt.createErr != nil {
						return tt.createErr
					}
					emp.ID = 42
					return nil
				},
			}

			svc := NewEmplService(repo, noopLogger())
			got, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr {
				require.Error(t, err)
				if tt.targetErr != nil {
					assert.True(t, errors.Is(err, tt.targetErr),
						"ожидали %v, получили %v", tt.targetErr, err)
				}
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.input.DepartmentID, got.DepartmentID)
			}
		})
	}
}

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }

func ptrPtr(v int) **int {
	p := &v
	return &p
}

func ptrPtrNil() **int {
	var p *int = nil
	return &p
}
