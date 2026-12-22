// Command golib-api serves the GoLib catalog and its loans over HTTP from
// the PostgreSQL database in DATABASE_URL, with the admin routes also on a
// loopback-only port of their own.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ductvh-3178/golib/internal/httpapi"
	"github.com/ductvh-3178/golib/internal/store"
)

const dsnEnv = "DATABASE_URL"

var _ httpapi.Store = (*store.PGStore)(nil)

func main() {
	addr := flag.String("addr", "localhost:8080", "địa chỉ lắng nghe của API public")
	adminAddr := flag.String("admin-addr", "127.0.0.1:9090", "địa chỉ lắng nghe của API quản trị, chỉ nên là loopback")
	flag.Parse()
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()
	if os.Getenv(dsnEnv) == "" {
		fmt.Fprintln(os.Stderr, dsnEnv+" chưa đặt")
		os.Exit(1)
	}
	db, err := store.OpenDB(ctx, os.Getenv(dsnEnv))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()
	if err := store.Migrate(ctx, db); err != nil {
		fmt.Fprintln(os.Stderr, err)
		db.Close()
		os.Exit(1)
	}
	keys, err := apiKeys(logger)
	if err != nil {
		logger.Error("đọc "+keysEnv, "err", err)
		db.Close()
		os.Exit(1)
	}
	api := httpapi.NewAPI(store.NewPGStore(db), logger, keys)
	public := httpapi.NewServer(*addr, api.Handler())
	admin := httpapi.NewServer(*adminAddr, api.AdminHandler())
	logger.Info("golib-api đang chạy", "addr", *addr, "admin_addr", *adminAddr)
	if err := httpapi.RunAll(ctx, public, admin); err != nil {
		logger.Error("server dừng vì lỗi", "err", err)
		db.Close()
		os.Exit(1)
	}
	logger.Info("đã tắt êm")
}

const keysEnv = "GOLIB_API_KEYS"

// apiKeys reads key=memberID pairs from GOLIB_API_KEYS. Without the variable
// it falls back to the exercise's sample keys, which anyone can read here.
func apiKeys(logger *slog.Logger) (map[string]int, error) {
	s, ok := os.LookupEnv(keysEnv)
	if !ok {
		logger.Warn(keysEnv + " chưa đặt, dùng hai khoá mẫu của bài tập")
		return map[string]int{"k-alice": 1, "k-bob": 2}, nil
	}
	return httpapi.ParseAPIKeys(s)
}
