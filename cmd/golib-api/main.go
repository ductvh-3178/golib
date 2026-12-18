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
	st := store.NewSharedStore(books)
	reload := func() (int, error) {
		n, err := st.ReloadFrom(*dataFile)
		if err == nil {
			slog.Info("đã nạp lại catalog", "books", n)
		}
		return n, err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()
	srv := httpapi.NewServer(*addr, httpapi.NewHandler(st, reload))
	slog.Info("golib-api đang chạy", "addr", *addr, "books", len(books))
	if err := httpapi.Run(ctx, srv); err != nil {
		slog.Error("server dừng vì lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")
}
