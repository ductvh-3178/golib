# So sánh `importer.Group` với `errgroup.Group`

Đối chiếu `internal/importer/group.go` với mã nguồn `golang.org/x/sync/errgroup` v0.23.0.

Phần giống nhau: `WithContext`, `Go`, `Wait`; giữ lỗi đầu tiên; huỷ context khi có lỗi hoặc khi `Wait` trả về; giá trị zero dùng được nhưng không huỷ gì.

| # | Điểm khác | `importer.Group` | `errgroup.Group` |
|---|---|---|---|
| 1 | Giới hạn số goroutine | Không có, gọi `Go` bao nhiêu lần thì chạy bấy nhiêu goroutine | `SetLimit(n)`; khi đủ `n`, `Go` chặn đến lúc có chỗ trống |
| 2 | Thử chạy mà không chờ | Không có | `TryGo(f) bool` trả `false` ngay nếu đã đủ giới hạn |
| 3 | Nguyên nhân huỷ | Dùng `context.WithCancel`, nên `context.Cause(ctx)` chỉ trả `context canceled` | Dùng `context.WithCancelCause`, nên `context.Cause(ctx)` trả đúng lỗi đầu tiên, ví dụ `kho-b: checksum mismatch` |

Khi số nguồn nhập lớn hoặc cần biết vì sao bị huỷ thì nên dùng `errgroup`. Bản tự viết đủ cho vài nguồn và không thêm thư viện ngoài.
