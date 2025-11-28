package database

import (
	"abcen-api/hooks"
	"context"
	"fmt"
	"gorm.io/gorm"
	"log"
	"time"
)

type DBWrapper struct {
	DB          *gorm.DB
	HookManager *hooks.HookManager
}

func NewDBWrapper(db *gorm.DB, hookManager *hooks.HookManager) *DBWrapper {
	w := &DBWrapper{
		DB:          db,
		HookManager: hookManager,
	}

	//w.registerCallbacks()
	return w
}

func (w *DBWrapper) registerCallbacks() {
	cb := w.DB.Callback()

	// Hapus callback yang lama agar tidak terdaftar double
	cb.Query().Remove("hook:before_query")
	cb.Query().Remove("hook:after_query")

	cb.Query().Before("gorm:query").Register("hook:before_query", func(tx *gorm.DB) {
		ctx := tx.Statement.Context
		if ctx == nil {
			ctx = context.Background()
		}

		query := tx.Statement.SQL.String()
		if err := w.HookManager.ExecutePreQueryHooks(ctx, "query", query); err != nil {
			log.Printf("Error ~> PreQueryHook error: %v", err)
		}

		tx.Statement.Context = context.WithValue(ctx, "start_time", time.Now())
	})

	cb.Query().After("gorm:query").Register("hook:after_query", func(tx *gorm.DB) {
		ctx := tx.Statement.Context
		if ctx == nil {
			ctx = context.Background()
		}

		results := tx.Statement.Dest
		err := tx.Error

		startTime, ok := ctx.Value("start_time").(time.Time)
		if !ok {
			startTime = time.Now()
		}
		duration := time.Since(startTime)

		if err2 := w.HookManager.ExecutePostQueryHooks(ctx, "query", results, err); err2 != nil {
			log.Printf("Errpr ~> PostQueryHook error: %v", err2)
		}

		log.Printf("Success ~> Query selesai dalam %v", duration)
	})
}

func (w *DBWrapper) RawQueryWithAction(ctx context.Context, action string, sql string, dest interface{}, args ...interface{}) error {
	start := time.Now()

	if w.HookManager != nil {
		if err := w.HookManager.ExecutePreQueryHooks(ctx, action, sql); err != nil {
			return fmt.Errorf("pre-query hook failed: %w", err)
		}
	}

	res := w.DB.WithContext(ctx).Raw(sql, args...).Scan(dest)
	err := res.Error

	if w.HookManager != nil {
		if err2 := w.HookManager.ExecutePostQueryHooks(ctx, action, dest, err); err2 != nil {
			return fmt.Errorf("post-query hook failed: %w", err2)
		}
	}

	duration := time.Since(start)
	if err != nil {
		log.Printf("Error ~> [%s] RawQueryWithAction gagal dalam %v: %v", action, duration, err)
	} else {
		log.Printf("Success ~> [%s] RawQueryWithAction selesai dalam %v", action, duration)
	}
	log.Printf("[DEBUG] SQL: %s | Args: %#v", sql, args)

	return err
}
