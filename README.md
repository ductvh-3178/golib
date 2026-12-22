# GoLib

Dịch vụ quản lý thư viện viết bằng Go: sách, bạn đọc, phiếu mượn, lưu trong PostgreSQL 16.

- `PGStore` (`internal/store`) dùng `database/sql` với driver `pgx`.
- Mượn sách chạy trong một transaction: khoá bạn đọc và sách bằng `FOR UPDATE`, tối đa 3 cuốn mỗi người, không mượn khi hết bản.
- Schema nằm trong `migrations/`, API tự áp các file còn thiếu mỗi khi khởi động.

Kết quả nghiệm thu: [docs/acceptance-bai-15.md](docs/acceptance-bai-15.md).

## Chạy

Cần Go 1.27 và Docker.

```bash
docker run -d --name golib-db \
  -e POSTGRES_USER=golib -e POSTGRES_PASSWORD=golib -e POSTGRES_DB=golib \
  -p 5432:5432 postgres:16

export DATABASE_URL='postgres://golib:golib@localhost:5432/golib?sslmode=disable'
go run ./cmd/golib-api
```

Cổng 5432 đã có chương trình khác dùng thì đổi sang cổng trống, ví dụ `-p 5434:5432`, và sửa cổng trong `DATABASE_URL`.
Nếu API báo `ping db:` ngay sau `docker run`, đợi PostgreSQL khởi động vài giây rồi chạy lại.

API nghe ở `localhost:8080`, phần quản trị ở `127.0.0.1:9090`. Thêm hai bạn đọc để thử mượn sách:

```bash
docker exec golib-db psql -U golib -c "INSERT INTO members (name, email) VALUES ('Alice', 'alice@example.com'), ('Bob', 'bob@example.com')"
```

| Biến môi trường | Ý nghĩa |
|---|---|
| `DATABASE_URL` | Bắt buộc, địa chỉ PostgreSQL |
| `GOLIB_API_KEYS` | Các cặp `khoá=mã bạn đọc`, ví dụ `k-an=1,k-binh=2`. Chưa đặt thì dùng hai khoá mẫu `k-alice=1,k-bob=2`, chỉ hợp khi chạy thử |
| `GOLIB_TEST_DATABASE_URL` | PostgreSQL dành cho test |

## API

Dấu ✔ là cần header `X-API-Key`. Người mượn được xác định theo khoá, không lấy từ body.

| Endpoint | Khoá | Trả về |
|---|---|---|
| `GET /health` | | 200, hoặc 503 khi DB không phản hồi |
| `GET /books`, `GET /books/{id}` | | 200, 404 |
| `POST /books` | ✔ | 201, 409 khi trùng ISBN, 422 khi dữ liệu sai |
| `POST /books/import` | ✔ | 200, nhập cả mảng hoặc không nhập gì; 400 khi trùng ISBN |
| `DELETE /books/{id}` | ✔ | 204, 409 khi sách đang hoặc từng được mượn |
| `POST /loans` | ✔ | 201, 404, 409 khi hết bản hoặc đủ 3 cuốn |
| `POST /events` | | 200, 422 |
| `GET /admin/stats` | ✔ | 200 |

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' \
  -d '{"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"copies":2}'
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":1}'
```

## Test

Test tầng store chạy trên PostgreSQL thật và **xoá sạch dữ liệu** của DB đó, nên dùng container riêng:

```bash
docker run -d --name golib-db-test \
  -e POSTGRES_USER=golib -e POSTGRES_PASSWORD=golib -e POSTGRES_DB=golib \
  -p 5433:5432 postgres:16

export GOLIB_TEST_DATABASE_URL='postgres://golib:golib@localhost:5433/golib?sslmode=disable'
gofmt -l .
go vet ./...
go test -race -count=1 -p 1 ./...
```

Chưa đặt `GOLIB_TEST_DATABASE_URL` thì các test cần DB được bỏ qua (SKIP).
