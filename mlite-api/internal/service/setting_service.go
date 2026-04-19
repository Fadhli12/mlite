// Package service provides business logic layer for mLITE API
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/basoro/mlite-api/internal/model"
	"github.com/basoro/mlite-api/internal/repository"
)

var (
	ErrSettingNotFound = errors.New("setting not found")
)

// SettingService provides business logic for setting operations
type SettingService struct {
	repo repository.SettingRepository
}

// NewSettingService creates a new SettingService instance
func NewSettingService(repo repository.SettingRepository) *SettingService {
	return &SettingService{
		repo: repo,
	}
}

// Get retrieves a setting by module and key
func (s *SettingService) Get(ctx context.Context, module, key string) (*model.Setting, error) {
	setting, err := s.repo.GetByKey(ctx, module, key)
	if err != nil {
		return nil, ErrSettingNotFound
	}
	return setting, nil
}

// GetByModule retrieves all settings for a module
func (s *SettingService) GetByModule(ctx context.Context, module string) ([]model.Setting, error) {
	return s.repo.GetByModule(ctx, module)
}

// GetAll retrieves all settings
func (s *SettingService) GetAll(ctx context.Context) ([]model.Setting, error) {
	return s.repo.GetAll(ctx)
}

// Set creates or updates a setting
func (s *SettingService) Set(ctx context.Context, module, key, value, settingType string) error {
	// Validate type
	if settingType == "" {
		settingType = model.SettingTypeText
	}

	validTypes := map[string]bool{
		model.SettingTypeText:    true,
		model.SettingTypeNumber:  true,
		model.SettingTypeBoolean: true,
		model.SettingTypeSelect:  true,
		model.SettingTypeJSON:    true,
	}
	if !validTypes[settingType] {
		return errors.New("invalid setting type")
	}

	setting := &model.Setting{
		Module: module,
		Key:    key,
		Value:  value,
		Type:   settingType,
	}

	return s.repo.Upsert(ctx, setting)
}

// SetWithDetails creates or updates a setting with all details
func (s *SettingService) SetWithDetails(ctx context.Context, setting *model.Setting) error {
	// Validate type
	if setting.Type == "" {
		setting.Type = model.SettingTypeText
	}

	settingType := &model.Setting{Type: setting.Type}
	if !settingType.IsValidType() {
		return errors.New("invalid setting type")
	}

	return s.repo.Upsert(ctx, setting)
}

// SetBatch creates or updates multiple settings
func (s *SettingService) SetBatch(ctx context.Context, settings []SettingInput) error {
	if len(settings) == 0 {
		return nil
	}

	// Convert to model.Setting slice
	modelSettings := make([]model.Setting, len(settings))
	for i, input := range settings {
		if input.Type == "" {
			input.Type = model.SettingTypeText
		}

		settingType := &model.Setting{Type: input.Type}
		if !settingType.IsValidType() {
			return fmt.Errorf("invalid setting type for %s.%s", input.Module, input.Key)
		}

		modelSettings[i] = model.Setting{
			Module: input.Module,
			Key:    input.Key,
			Value:  input.Value,
			Type:   input.Type,
		}
		if input.Options != "" {
			modelSettings[i].Options = sql.NullString{String: input.Options, Valid: true}
		}
	}

	return s.repo.UpsertBatch(ctx, modelSettings)
}

// Delete removes a setting
func (s *SettingService) Delete(ctx context.Context, module, key string) error {
	return s.repo.DeleteByKey(ctx, module, key)
}

// GetSettingsMap returns settings as a map grouped by module
func (s *SettingService) GetSettingsMap(ctx context.Context, module string) (map[string]map[string]SettingDetail, error) {
	var settings []model.Setting
	var err error

	if module != "" {
		settings, err = s.repo.GetByModule(ctx, module)
	} else {
		settings, err = s.repo.GetAll(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get settings: %w", err)
	}

	// Group by module
	result := make(map[string]map[string]SettingDetail)
	for _, setting := range settings {
		if result[setting.Module] == nil {
			result[setting.Module] = make(map[string]SettingDetail)
		}

		key := setting.Key
		// Create setting key as "module.key" for full path
		if module == "" {
			key = setting.Key
		}

		result[setting.Module][key] = SettingDetail{
			Value:   setting.Value,
			Type:    setting.Type,
			Module:  setting.Module,
			Options: setting.Options.String,
		}
	}

	return result, nil
}

// SettingInput represents input for batch setting updates
type SettingInput struct {
	Module  string `json:"module"`
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type,omitempty"`
	Options string `json:"options,omitempty"`
}

// SettingDetail represents setting detail for API response
type SettingDetail struct {
	Value   string `json:"value"`
	Type    string `json:"type"`
	Module  string `json:"module"`
	Options string `json:"options,omitempty"`
}
