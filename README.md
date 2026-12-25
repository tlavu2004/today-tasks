# Today Tasks

Ứng dụng quản lý việc cá nhân dùng Go, Gin và SQLite. Giao diện web hỗ trợ thêm, sửa, hoàn thành, lọc và xóa công việc.

## Chạy trên máy

Cài Go 1.25.2 trở lên. Tại thư mục gốc của repo, chạy:

```sh
go run ./cmd/server
```

Mở [Today Tasks](http://127.0.0.1:8080). Ứng dụng tự tạo file `today-tasks.db` trong thư mục hiện tại và giữ dữ liệu qua các lần khởi động. Nhấn Ctrl+C để dừng.

## API

| Phương thức | Đường dẫn | Chức năng |
| --- | --- | --- |
| GET | /tasks | Xem danh sách |
| POST | /tasks | Tạo với JSON `{"title":"Học Go"}` |
| PATCH | /tasks/:id | Cập nhật `title` hoặc `completed` |
| DELETE | /tasks/:id | Xóa theo ID |

Chạy `go test ./...` để kiểm tra các package.
