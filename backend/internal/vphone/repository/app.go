package repository

import (
	"context"
	"errors"
	"strings"

	"gaas-platform/backend/internal/vphone/app"
	"gorm.io/gorm"
)

// GormAppRepository implements app.Repository with GORM
type GormAppRepository struct {
	db *gorm.DB
}

// NewGormAppRepository creates a new app repository
func NewGormAppRepository(db *gorm.DB) *GormAppRepository {
	return &GormAppRepository{db: db}
}

// CreateApp creates a new app
func (r *GormAppRepository) CreateApp(ctx context.Context, app *app.App) error {
	return r.db.WithContext(ctx).Create(app).Error
}

// GetApp gets an app by ID
func (r *GormAppRepository) GetApp(ctx context.Context, id string) (*app.App, error) {
	var a app.App
	if err := r.db.WithContext(ctx).First(&a, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

// GetAppByPackage gets an app by package name
func (r *GormAppRepository) GetAppByPackage(ctx context.Context, packageName string) (*app.App, error) {
	var a app.App
	if err := r.db.WithContext(ctx).First(&a, "package_name = ?", packageName).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

// ListApps lists apps with filter
func (r *GormAppRepository) ListApps(ctx context.Context, filter app.AppFilter) ([]*app.App, error) {
	query := r.db.WithContext(ctx).Model(&app.App{})
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	if filter.Search != "" {
		search := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(package_name) LIKE ?", search, search, search)
	}

	var apps []*app.App
	if err := query.Find(&apps).Error; err != nil {
		return nil, err
	}
	return apps, nil
}

// UpdateApp updates an app
func (r *GormAppRepository) UpdateApp(ctx context.Context, app *app.App) error {
	return r.db.WithContext(ctx).Save(app).Error
}

// DeleteApp deletes an app
func (r *GormAppRepository) DeleteApp(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&app.App{}, "id = ?", id).Error
}

// CreateInstanceApp creates an instance app record
func (r *GormAppRepository) CreateInstanceApp(ctx context.Context, ia *app.InstanceApp) error {
	return r.db.WithContext(ctx).Create(ia).Error
}

// GetInstanceApp gets an instance app by instance ID and package name
func (r *GormAppRepository) GetInstanceApp(ctx context.Context, instanceID string, packageName string) (*app.InstanceApp, error) {
	var ia app.InstanceApp
	if err := r.db.WithContext(ctx).Where("instance_id = ? AND package_name = ?", instanceID, packageName).First(&ia).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ia, nil
}

// ListInstanceApps lists all instance apps for an instance
func (r *GormAppRepository) ListInstanceApps(ctx context.Context, instanceID string) ([]*app.InstanceApp, error) {
	var apps []*app.InstanceApp
	if err := r.db.WithContext(ctx).Where("instance_id = ?", instanceID).Find(&apps).Error; err != nil {
		return nil, err
	}
	return apps, nil
}

// UpdateInstanceApp updates an instance app
func (r *GormAppRepository) UpdateInstanceApp(ctx context.Context, ia *app.InstanceApp) error {
	return r.db.WithContext(ctx).Save(ia).Error
}

// DeleteInstanceApp deletes an instance app
func (r *GormAppRepository) DeleteInstanceApp(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&app.InstanceApp{}, "id = ?", id).Error
}
