# ---- Stage 1: Build ----
# 使用官方的 Go 映像檔作為建置環境
FROM golang:1.22-alpine AS builder

# 設定工作目錄
WORKDIR /app

# 複製 go.mod 和 go.sum 檔案並下載依賴套件
# 這樣可以利用 Docker 的快取機制，只有在依賴變更時才重新下載
COPY go.mod go.sum ./
RUN go mod download

# 複製所有專案原始碼
COPY . .

# 編譯 Go 應用程式，-o app 表示輸出名為 app 的執行檔
# `CGO_ENABLED=0` 和 `GOOS=linux` 確保我們編譯出一個可以在任何 Linux 環境獨立運行的靜態執行檔。
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o app .

# ---- Stage 2: Deploy ----
# 使用一個極小的 Alpine 映像檔作為最終運行的環境
FROM alpine:latest

# 設定工作目錄
WORKDIR /root/

# 說明：這是多階段建置最神奇的指令！
#       `--from=builder` 告訴 Docker：「請回到我們之前那個叫做 `builder` 的專業廚房」。
#       `/app/app` 是「請從廚房的 `/app` 工作檯上，只把那個編譯好的 `app` 執行檔拿出來」。
#       `.` 的意思是「放到我這個新餐盒的當前目錄下（/root/）」。
COPY --from=builder /app/app .

# 說明：這是一個「文件」性質的指令。它告訴看這個 Dockerfile 的人（以及 Docker）：
#       「這個容器裡的應用程式，預期會使用 8080 Port」。
#       注意：它本身「不會」自動把 Port 開放給外部，那需要 `docker run -p` 或 `docker-compose.yml` 來設定。
EXPOSE 8080

# 容器啟動時要執行的指令
CMD ["./app"]