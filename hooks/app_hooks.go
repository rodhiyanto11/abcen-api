package hooks

import (
	"context"
	"log"
)

type AppHooks struct{}

func (h *AppHooks) LogDualQueryHook(ctx context.Context, results interface{}, err error) error {
	if err != nil {
		log.Printf("HOOK TRIGGERED (POST-QUERY): Aksi 'dual_query' gagal dengan error: %v", err)
	} else {
		log.Println("HOOK TRIGGERED (POST-QUERY): Aksi 'dual_query' berhasil dijalankan.")
	}
	return nil
}

func RegisterAppHooks(hm *HookManager) {
	localHook := AppHooks{}
	hm.RegisterPostQueryHook("dual_query", localHook.LogDualQueryHook)
	// Di masa depan, daftarkan hook lain di sini.
}
