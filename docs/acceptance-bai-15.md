# Kết quả nghiệm thu bài 15

Chạy ngày 22/12/2026 trên một bản sao sạch của repo (không có `go.work`), go1.27.4, PostgreSQL 16.16.

Phần chính: `PGStore` với `database/sql` + pgx ([pg_store.go](../internal/store/pg_store.go)), mượn sách trong một transaction ([pg_borrow.go](../internal/store/pg_borrow.go)), migration có phiên bản ([migrate.go](../internal/store/migrate.go)).

## 1. gofmt, go vet, go test

`GOLIB_TEST_DATABASE_URL` trỏ tới PostgreSQL 16 thật, nên test tầng store không bị bỏ qua.

```bash
gofmt -l .
```

```text
exit code: 0
```

```bash
go vet ./...
```

```text
exit code: 0
```

```bash
go test -race -count=1 ./...
```

```text
ok  	github.com/ductvh-3178/golib/cmd/chandemo	1.016s
?   	github.com/ductvh-3178/golib/cmd/checkisbn	[no test files]
ok  	github.com/ductvh-3178/golib/cmd/genbooks	1.014s
ok  	github.com/ductvh-3178/golib/cmd/golib	1.441s
ok  	github.com/ductvh-3178/golib/cmd/golib-api	1.014s
?   	github.com/ductvh-3178/golib/cmd/loopdemo	[no test files]
ok  	github.com/ductvh-3178/golib/cmd/ptrdemo	1.019s
?   	github.com/ductvh-3178/golib/cmd/typesdemo	[no test files]
ok  	github.com/ductvh-3178/golib/internal/apiclient	1.231s
ok  	github.com/ductvh-3178/golib/internal/catalog	1.050s
ok  	github.com/ductvh-3178/golib/internal/httpapi	12.821s
ok  	github.com/ductvh-3178/golib/internal/importer	1.122s
ok  	github.com/ductvh-3178/golib/internal/isbn	1.017s
ok  	github.com/ductvh-3178/golib/internal/remind	1.031s
ok  	github.com/ductvh-3178/golib/internal/shelf	1.012s
ok  	github.com/ductvh-3178/golib/internal/store	2.033s
?   	github.com/ductvh-3178/golib/migrations	[no test files]
exit code: 0
```

## 2. curl

DB mới, có sẵn hai bạn đọc: Alice (mã 1) và Bob (mã 2).

### Health

```bash
curl -i localhost:8080/health
```

```text
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 26

{"db":"up","status":"ok"}

```

### Thêm sách, rồi thêm lại cùng ISBN

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"copies":2}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Location: /books/1
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 144

{"id":1,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"genre":"fiction","copies":2,"available":2}

```

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"copies":2}'
```

```text
HTTP/1.1 409 Conflict
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 32

{"error":"isbn already exists"}

```

### Nhập nhiều sách

```bash
curl -i localhost:8080/books/import -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '[{"isbn":"9786041000002","title":"Vũ trụ","copies":1},{"isbn":"9786041000003","title":"Số Đỏ","copies":2},{"isbn":"9786041000004","title":"Tắt đèn","copies":2}]'
```

```text
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 15

{"imported":3}

```

Phần tử thứ 3 trùng ISBN thì không sách nào được nhập:

```bash
curl -i localhost:8080/books/import -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '[{"isbn":"9786041000005","title":"A","copies":1},{"isbn":"9786041000006","title":"B","copies":1},{"isbn":"9786041000001","title":"C","copies":1}]'
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 59

{"error":"sách thứ 2: duplicate ISBN (SQLSTATE 23505)"}

```

### Đọc sách

```bash
curl -s localhost:8080/books
```

```text
[{"id":1,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"genre":"fiction","copies":2,"available":2},{"id":3,"isbn":"9786041000002","title":"Vũ trụ","genre":"fiction","copies":1,"available":1},{"id":4,"isbn":"9786041000003","title":"Số Đỏ","genre":"fiction","copies":2,"available":2},{"id":5,"isbn":"9786041000004","title":"Tắt đèn","genre":"fiction","copies":2,"available":2}]

```

```bash
curl -i localhost:8080/books/1
```

```text
HTTP/1.1 200 OK
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 144

{"id":1,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"genre":"fiction","copies":2,"available":2}

```

```bash
curl -i localhost:8080/books/99
```

```text
HTTP/1.1 404 Not Found
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 27

{"error":"book not found"}

```

### Request sai

`id` không phải số (400), JSON hỏng (400), sai method (405), sai `Content-Type` (415), dữ liệu sai quy tắc (422):

```bash
curl -i localhost:8080/books/abc
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 42

{"error":"id must be a positive integer"}

```

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"isbn":}'
```

```text
HTTP/1.1 400 Bad Request
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 42

{"error":"JSON sai cú pháp ở byte 9"}

```

```bash
curl -i -X PUT localhost:8080/books
```

```text
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 19

Method Not Allowed

```

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: text/plain' -d '{}'
```

```text
HTTP/1.1 415 Unsupported Media Type
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 53

{"error":"Content-Type phải là application/json"}

```

```bash
curl -i localhost:8080/books -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"isbn":"123","title":"","copies":0}'
```

```text
HTTP/1.1 422 Unprocessable Entity
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 173

{"error":"dữ liệu không hợp lệ","fields":{"copies":"phải từ 1 đến 1000","isbn":"phải gồm đúng 13 chữ số","title":"không được để trống"}}

```

### Mượn sách

Bob mượn cuốn chỉ có một bản, sau đó Alice mượn cùng cuốn:

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-bob' -H 'Content-Type: application/json' -d '{"book_id":3}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 105

{"id":1,"book_id":3,"member_id":2,"borrowed_at":"2026-12-22T15:30:01.49295+07:00","due_at":"2027-01-05"}

```

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":3}'
```

```text
HTTP/1.1 409 Conflict
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 32

{"error":"no copies available"}

```

Alice mượn đủ 3 cuốn, cuốn thứ 4 bị từ chối:

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":1}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 106

{"id":2,"book_id":1,"member_id":1,"borrowed_at":"2026-12-22T15:30:01.517546+07:00","due_at":"2027-01-05"}

```

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":4}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 106

{"id":3,"book_id":4,"member_id":1,"borrowed_at":"2026-12-22T15:30:01.542498+07:00","due_at":"2027-01-05"}

```

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":5}'
```

```text
HTTP/1.1 201 Created
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 106

{"id":4,"book_id":5,"member_id":1,"borrowed_at":"2026-12-22T15:30:01.561619+07:00","due_at":"2027-01-05"}

```

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":1}'
```

```text
HTTP/1.1 409 Conflict
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 31

{"error":"loan limit reached"}

```

Sách không tồn tại, và thiếu khoá:

```bash
curl -i localhost:8080/loans -H 'X-API-Key: k-alice' -H 'Content-Type: application/json' -d '{"book_id":99}'
```

```text
HTTP/1.1 404 Not Found
Content-Type: application/json
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 27

{"error":"book not found"}

```

```bash
curl -i localhost:8080/loans -H 'Content-Type: application/json' -d '{"book_id":1}'
```

```text
HTTP/1.1 401 Unauthorized
Content-Type: application/json
Www-Authenticate: APIKey header="X-API-Key"
Date: Tue, 22 Dec 2026 08:30:01 GMT
Content-Length: 39

{"error":"missing or invalid API key"}

```

Trong DB chỉ có 4 phiếu của 4 lần mượn thành công:

```sql
SELECT id, book_id, member_id, borrowed_at, due_at FROM loans ORDER BY id
```

```text
 id | book_id | member_id |          borrowed_at          |         due_at         
----+---------+-----------+-------------------------------+------------------------
  1 |       3 |         2 | 2026-12-22 08:30:01.49295+00  | 2027-01-04 17:00:00+00
  2 |       1 |         1 | 2026-12-22 08:30:01.517546+00 | 2027-01-04 17:00:00+00
  3 |       4 |         1 | 2026-12-22 08:30:01.542498+00 | 2027-01-04 17:00:00+00
  4 |       5 |         1 | 2026-12-22 08:30:01.561619+00 | 2027-01-04 17:00:00+00
(4 rows)

```

`due_at` là 0 giờ (giờ Việt Nam) của ngày thứ 14; psql hiện theo UTC nên thấy 17:00 của ngày hôm trước.

```sql
SELECT id, title, copies, available FROM books ORDER BY id
```

```text
 id |        title        | copies | available 
----+---------------------+--------+-----------
  1 | Dế Mèn phiêu lưu ký |      2 |         1
  3 | Vũ trụ              |      1 |         0
  4 | Số Đỏ               |      2 |         1
  5 | Tắt đèn             |      2 |         1
(4 rows)

```

### Dữ liệu còn sau khi khởi động lại API

```bash
curl -s localhost:8080/books
```

```text
[{"id":1,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","author":"Tô Hoài","year":1941,"genre":"fiction","copies":2,"available":1},{"id":3,"isbn":"9786041000002","title":"Vũ trụ","genre":"fiction","copies":1,"available":0},{"id":4,"isbn":"9786041000003","title":"Số Đỏ","genre":"fiction","copies":2,"available":1},{"id":5,"isbn":"9786041000004","title":"Tắt đèn","genre":"fiction","copies":2,"available":1}]

```

```sql
SELECT version FROM schema_migrations ORDER BY version
```

```text
 version 
---------
       1
       2
(2 rows)

```

## 3. Mượn đồng thời

`TestConcurrentSameMember` cho một bạn đọc mượn 6 cuốn cùng lúc. Bỏ `FOR UPDATE` thì test hỏng 4/5 lần vì vượt hạn mức 3 cuốn; có khoá thì qua cả 5 lần.

![Bỏ và khôi phục FOR UPDATE](screenshots/golib-pg-no-for-update.png)

## 4. Ảnh chụp màn hình

- [Health khi DB bật và tắt](screenshots/golib-pg-health.png)
- [Sách còn sau khi chạy lại API](screenshots/golib-pg-books.png)
- [Transaction mượn sách](screenshots/golib-pg-loans.png)
- [Test với PostgreSQL thật, và SKIP khi thiếu biến môi trường](screenshots/golib-pg-concurrent.png)
- [Migrate hai lần](screenshots/golib-pg-migrate.png)
- [Nhập sách và year NULL](screenshots/golib-pg-import.png)
