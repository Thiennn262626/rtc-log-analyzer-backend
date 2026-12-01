# Hệ thống phân tích Log

## Nội dung: Xây dựng hệ thống phân tích chất lượng cuộc họp từ các chỉ số webrtc-stats

**Mục tiêu:** Đưa ra chẩn đoán tổng quan cho chất lượng âm thanh user và cuộc họp (đưa ra 3-5 câu hỏi và trả lời bằng thông số)

**Tính năng cần có:**
* Login/logout
* Quản lý tài khoản
* Quản lý cuộc họp
* Phân tích file json từ S3
* Dashboard các thông số, chẩn đoán chất lượng

**Chi tiết:**
* Đầu vào danh sách các file từ S3 storage là dạng json raw của các thông số rtc stats của 1 user do FE gửi lên.

* Xây dựng các chart phân tích từng chỉ số theo phút và tổng quan theo user/cuộc họp - tập trung vào các thông số audio:

* "packetsSent", "packetsReceived", "packetsLost",

* "bytesSent", "bytesReceived",

* "jitter", "jitterBufferDelay", "jitterBufferEmittedCount",

* "concealedSamples", "silentConcealedSamples", "concealmentEvents",

* "audioLevel", "audio_rtt_ms",

* "totalSamplesReceived","totalAudioEnergy", "totalAudioEnergy"

* Chấm điểm theo thang 100 các thông số trên và lấy trung bình
* Thông số cần tính thêm: MOS
* Lưu các record đã tổng hợp vào db

**Công nghệ:**
* BE: Golang, Fiber, MongoDB, S3, Clickhouse ...
* FE: dùng ReactJS

**Lưu ý:**
* Sử dụng lib và golang phiên bản mới nhất.
* Build Dockerfile

## Kế hoạch & Time line dự kiến

**Giai đoạn 1 (23/11-04/12):**
* Khởi tạo base project.
* Phân tích file json từ S3.
* Phân tích thông số phòng họp theo timeline.

**Giai đoạn 2 (07/12-11/12):**
* R&D các công thức phân tích chỉ số (tối thiểu 3) cho 1 người, 1 phòng. So sánh các công thức
* API chart cho các thông số.

**Giai đoạn 3 (14/12-18/12):**
* Quản lý công thức: Lựa chọn công thức để phân tích trên tập các data.
* Bổ sung các chức năng được đề xuất thêm
  *==> DEMO lần 1: 18/12* (Tập trung trình bày core features)

**Giai đoạn 4 (21/12-25/12):**
* Login/logout
* Quản lý tài khoản
* Quản lý cuộc họp

**Giai đoạn 5 (28/12-15/01):**
* UI & Demo
  *==> DEMO lần 2: 15/1* (Hoàn thiện sản phẩm)


1. File metrics được gửi từ FE lên ServiceA và lưu vào MinIO (Chỗ này anh không cần phải làm và coi ServiceA như 1 third-party)

2. Anh có thể thiết kế cách ServiceA đưa dữ liệu về các record này cho dịch vụ của anh. (Tự insert vào 1 table DB anh design hoặc 1 cách nào đó)

3. Dịch vụ của anh sẽ đọc dữ liệu cập nhật các file mới lên để hiển thị cho user thực hiện thao tác phân tích file.


===> Anh có thể tập trung xử lý phần core trước, flow này thì có thể hoàn thiện sau nha anh 