# 🚀 Go Fiber Backend Project

เสร็จสิ้นการตั้งค่าโปรเจค Backend ด้วย Go + Fiber framework เรียบร้อยแล้ว!

## 📁 โครงสร้างโปรเจค

```
temp-backend/
├── main.go                 # ไฟล์หลักของแอปพลิเคชัน
├── go.mod                  # Go modules
├── go.sum                  # Go modules checksum
├── README.md               # เอกสารหลัก
├── Makefile               # คำสั่งสำหรับบิลด์และรัน
├── start.sh               # สคริปต์เริ่มต้นเซิร์ฟเวอร์
├── .air.toml              # การตั้งค่า hot reload
├── .env.example           # ตัวอย่างการตั้งค่าสภาพแวดล้อม
├── .gitignore             # ไฟล์ที่ไม่ต้องการใน Git
├── public/
│   └── index.html         # หน้าเว็บต้อนรับ
├── docs/
│   └── ADVANCED.md        # เอกสารฟีเจอร์ขั้นสูง
└── examples/
    └── advanced_main.go   # ตัวอย่างโค้ดขั้นสูง
```

## 🏃‍♂️ วิธีใช้งาน

### เริ่มต้นเซิร์ฟเวอร์
```bash
# วิธีที่ 1: ใช้ Go โดยตรง
go run main.go

# วิธีที่ 2: ใช้สคริปต์
./start.sh

# วิธีที่ 3: ใช้ Makefile
make run
```

### ทดสอบ API
```bash
# Health check
curl http://localhost:3000/api/v1/health

# Hello endpoint
curl "http://localhost:3000/api/v1/hello?name=Thailand"

# สร้างผู้ใช้
curl -X POST -H "Content-Type: application/json" \
     -d '{"name":"John","email":"john@example.com"}' \
     http://localhost:3000/api/v1/users
```

## 🌟 ฟีเจอร์ที่รวมอยู่

- ⚡ **ประสิทธิภาพสูง**: ใช้ Fasthttp engine
- 🛡️ **Middleware**: CORS, Logger, Recovery
- 📝 **API Documentation**: RESTful endpoints
- 🎨 **Beautiful UI**: หน้าเว็บต้อนรับ
- 🔧 **Development Tools**: Hot reload, Makefile
- 📚 **Advanced Examples**: ตัวอย่างโค้ดขั้นสูง
- 🐳 **Production Ready**: คำแนะนำสำหรับ production

## 🔗 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/health` | Health check |
| GET | `/api/v1/hello` | Hello world with query params |
| POST | `/api/v1/users` | Create new user |
| GET | `/api/v1/users/:id` | Get user by ID |

## 🛠️ คำสั่งที่มีประโยชน์

```bash
# พัฒนาแบบ hot reload (ต้องติดตั้ง air ก่อน)
make dev

# สร้างไฟล์ executable
make build

# รันการทดสอบ
make test

# ทำความสะอาดไฟล์ build
make clean

# ดูข้อมูลโปรเจค
make info
```

## 📖 เอกสารเพิ่มเติม

- `README.md` - เอกสารการใช้งานพื้นฐาน
- `docs/ADVANCED.md` - ฟีเจอร์ขั้นสูงและเทคนิคต่างๆ
- `examples/advanced_main.go` - ตัวอย่างโค้ดขั้นสูง

## 🚀 ขั้นตอนต่อไป

1. **Database Integration**: เชื่อมต่อกับ PostgreSQL หรือ MongoDB
2. **Authentication**: เพิ่ม JWT authentication
3. **Validation**: ใช้ validator library
4. **Testing**: เขียน unit tests และ integration tests
5. **Docker**: สร้าง Docker container
6. **Deploy**: นำขึ้น Cloud platform

เซิร์ฟเวอร์พร้อมใช้งานที่: http://localhost:3000

Happy coding! 🎉
