package hooks

import (
	"context"
	"database/sql"
	"fmt"
)

// Hook types
type (
	DB                *sql.DB
	PreHookFunc       func(ctx context.Context, entity interface{}) error
	PostHookFunc      func(ctx context.Context, entity interface{}, err error) error
	PreQueryHookFunc  func(ctx context.Context, query interface{}) error
	PostQueryHookFunc func(ctx context.Context, results interface{}, err error) error
)

// HookManager manages hooks for a service, grouped by action
type HookManager struct {
	preCreateHooks  map[string][]PreHookFunc
	postCreateHooks map[string][]PostHookFunc
	preUpdateHooks  map[string][]PreHookFunc
	postUpdateHooks map[string][]PostHookFunc
	preDeleteHooks  map[string][]PreHookFunc
	postDeleteHooks map[string][]PostHookFunc
	preQueryHooks   map[string][]PreQueryHookFunc
	postQueryHooks  map[string][]PostQueryHookFunc
}

// NewHookManager creates a new HookManager
func NewHookManager() *HookManager {
	return &HookManager{
		preCreateHooks:  make(map[string][]PreHookFunc),
		postCreateHooks: make(map[string][]PostHookFunc),
		preUpdateHooks:  make(map[string][]PreHookFunc),
		postUpdateHooks: make(map[string][]PostHookFunc),
		preDeleteHooks:  make(map[string][]PreHookFunc),
		postDeleteHooks: make(map[string][]PostHookFunc),
		preQueryHooks:   make(map[string][]PreQueryHookFunc),
		postQueryHooks:  make(map[string][]PostQueryHookFunc),
	}
}

// ---------------- REGISTER HOOKS ----------------

func (hm *HookManager) RegisterPreCreateHook(action string, hook PreHookFunc) {
	hm.preCreateHooks[action] = append(hm.preCreateHooks[action], hook)
}

func (hm *HookManager) RegisterPostCreateHook(action string, hook PostHookFunc) {
	hm.postCreateHooks[action] = append(hm.postCreateHooks[action], hook)
}

func (hm *HookManager) RegisterPreUpdateHook(action string, hook PreHookFunc) {
	hm.preUpdateHooks[action] = append(hm.preUpdateHooks[action], hook)
}

func (hm *HookManager) RegisterPostUpdateHook(action string, hook PostHookFunc) {
	hm.postUpdateHooks[action] = append(hm.postUpdateHooks[action], hook)
}

func (hm *HookManager) RegisterPreDeleteHook(action string, hook PreHookFunc) {
	hm.preDeleteHooks[action] = append(hm.preDeleteHooks[action], hook)
}

func (hm *HookManager) RegisterPostDeleteHook(action string, hook PostHookFunc) {
	hm.postDeleteHooks[action] = append(hm.postDeleteHooks[action], hook)
}

func (hm *HookManager) RegisterPreQueryHook(action string, hook PreQueryHookFunc) {
	hm.preQueryHooks[action] = append(hm.preQueryHooks[action], hook)
}

func (hm *HookManager) RegisterPostQueryHook(action string, hook PostQueryHookFunc) {
	hm.postQueryHooks[action] = append(hm.postQueryHooks[action], hook)
}

// ---------------- EXECUTE HOOKS ----------------

func (hm *HookManager) ExecutePreCreateHooks(ctx context.Context, action string, entity interface{}) error {
	for _, hook := range hm.preCreateHooks[action] {
		if err := hook(ctx, entity); err != nil {
			return fmt.Errorf("pre-create hook (%s) failed: %w", action, err)
		}
	}
	return nil
}

func (hm *HookManager) ExecutePostCreateHooks(ctx context.Context, action string, entity interface{}, err error) error {
	var finalErr = err
	for _, hook := range hm.postCreateHooks[action] {
		if hookErr := hook(ctx, entity, finalErr); hookErr != nil {
			finalErr = fmt.Errorf("%v; post-create hook (%s) failed: %w", finalErr, action, hookErr)
		}
	}
	return finalErr
}

func (hm *HookManager) ExecutePreUpdateHooks(ctx context.Context, action string, entity interface{}) error {
	for _, hook := range hm.preUpdateHooks[action] {
		if err := hook(ctx, entity); err != nil {
			return fmt.Errorf("pre-update hook (%s) failed: %w", action, err)
		}
	}
	return nil
}

func (hm *HookManager) ExecutePostUpdateHooks(ctx context.Context, action string, entity interface{}, err error) error {
	var finalErr = err
	for _, hook := range hm.postUpdateHooks[action] {
		if hookErr := hook(ctx, entity, finalErr); hookErr != nil {
			finalErr = fmt.Errorf("%v; post-update hook (%s) failed: %w", finalErr, action, hookErr)
		}
	}
	return finalErr
}

func (hm *HookManager) ExecutePreDeleteHooks(ctx context.Context, action string, entity interface{}) error {
	for _, hook := range hm.preDeleteHooks[action] {
		if err := hook(ctx, entity); err != nil {
			return fmt.Errorf("pre-delete hook (%s) failed: %w", action, err)
		}
	}
	return nil
}

func (hm *HookManager) ExecutePostDeleteHooks(ctx context.Context, action string, entity interface{}, err error) error {
	var finalErr = err
	for _, hook := range hm.postDeleteHooks[action] {
		if hookErr := hook(ctx, entity, finalErr); hookErr != nil {
			finalErr = fmt.Errorf("%v; post-delete hook (%s) failed: %w", finalErr, action, hookErr)
		}
	}
	return finalErr
}

func (hm *HookManager) ExecutePreQueryHooks(ctx context.Context, action string, query interface{}) error {
	for _, hook := range hm.preQueryHooks[action] {
		if err := hook(ctx, query); err != nil {
			return fmt.Errorf("pre-query hook (%s) failed: %w", action, err)
		}
	}
	return nil
}

func (hm *HookManager) ExecutePostQueryHooks(ctx context.Context, action string, results interface{}, err error) error {
	var finalErr = err
	for _, hook := range hm.postQueryHooks[action] {
		if hookErr := hook(ctx, results, finalErr); hookErr != nil {
			finalErr = fmt.Errorf("%v; post-query hook (%s) failed: %w", finalErr, action, hookErr)
		}
	}
	return finalErr
}
