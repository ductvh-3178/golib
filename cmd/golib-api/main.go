// Command golib-api serves an in-memory GoLib catalog and its loans over HTTP,
// with the admin routes also on a loopback-only port of their own.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ductvh-3178/golib/internal/catalog"
	"github.com/ductvh-3178/golib/internal/httpapi"
	"github.com/ductvh-3178/golib/internal/store"
)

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
	keys, err := apiKeys(logger)
	if err != nil {
		logger.Error("đọc "+keysEnv, "err", err)
		os.Exit(1)
	}
	books := seedBooks()
	api := httpapi.NewAPI(store.NewMemoryLibrary(books...), logger, keys)
	public := httpapi.NewServer(*addr, api.Handler())
	admin := httpapi.NewServer(*adminAddr, api.AdminHandler())
	logger.Info("golib-api đang chạy", "addr", *addr, "admin_addr", *adminAddr, "books", len(books))
	if err := httpapi.RunAll(ctx, public, admin); err != nil {
		logger.Error("server dừng vì lỗi", "err", err)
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

func seedBooks() []catalog.Book {
	return []catalog.Book{
		{ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
		{ISBN: "9786041000002", Title: "Vũ trụ", Author: "Carl Sagan", Year: 1980, Genre: catalog.Science, Copies: 1, Available: 1},
		{ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 3, Available: 3},
	}
}
