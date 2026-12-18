// Command golib-api serves the catalog in data/books.csv over HTTP.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/ductvh-3178/golib/internal/httpapi"
	"github.com/ductvh-3178/golib/internal/store"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "địa chỉ lắng nghe")
	dataFile := flag.String("data", "data/books.csv", "file catalog CSV")
	flag.Parse()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))

	books, err := store.LoadFile(*dataFile)
	if err != nil {
		slog.Error("nạp catalog", "err", err)
		os.Exit(1)
	}
	st := store.NewMemoryStore()
	for _, b := range books {
		st.Add(b)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := httpapi.NewServer(*addr, httpapi.NewMux(st))
	slog.Info("golib-api đang chạy", "addr", *addr, "books", len(books))
	if err := httpapi.Run(ctx, srv); err != nil {
		slog.Error("server dừng vì lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")
}
