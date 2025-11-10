# Git Commands Guide

## การ Push ครั้งแรก

### 1. สร้าง Repository บน GitHub/GitLab
- ไปที่ GitHub.com หรือ GitLab.com
- กดปุ่ม "New repository"
- ตั้งชื่อ repository เป็น `temp-backend`
- เลือก Public หรือ Private ตามต้องการ
- **ไม่ต้องเลือก** Initialize with README (เพราะเรามีไฟล์แล้ว)

### 2. เพิ่ม Remote Repository
```bash
# สำหรับ GitHub
git remote add origin https://github.com/yourusername/temp-backend.git

# สำหรับ GitLab
git remote add origin https://gitlab.com/yourusername/temp-backend.git

# หรือใช้ SSH (ถ้าตั้งค่า SSH key แล้ว)
git remote add origin git@github.com:yourusername/temp-backend.git
```

### 3. Push ขึ้น Repository
```bash
# Push และตั้งค่า upstream branch
git push -u origin main

# หรือถ้ายังใช้ master branch
git push -u origin master
```

## คำสั่ง Git ที่ใช้บ่อย

### ตรวจสอบสถานะ
```bash
git status
git log --oneline
```

### เพิ่มไฟล์และ Commit
```bash
git add .
git commit -m "Your commit message"
git push
```

### ดู Remote Repository
```bash
git remote -v
```

### สร้าง Branch ใหม่
```bash
git checkout -b feature/new-feature
git push -u origin feature/new-feature
```

### Merge กับ Main Branch
```bash
git checkout main
git merge feature/new-feature
git push
```

## ตัวอย่างการใช้งาน

### การเพิ่มฟีเจอร์ใหม่
```bash
# สร้าง branch สำหรับฟีเจอร์ใหม่
git checkout -b feature/database-integration

# แก้ไขโค้ด...

# Commit การเปลี่ยนแปลง
git add .
git commit -m "✨ Add database integration with PostgreSQL"

# Push branch ขึ้น remote
git push -u origin feature/database-integration

# สร้าง Pull Request ผ่าน Web UI
```

### การแก้ bug
```bash
# สร้าง branch สำหรับแก้ bug
git checkout -b fix/cors-header-issue

# แก้ไขโค้ด...

# Commit การเปลี่ยนแปลง
git add .
git commit -m "🐛 Fix CORS header configuration"

# Push และสร้าง Pull Request
git push -u origin fix/cors-header-issue
```

## การตั้งค่า Git (ครั้งเดียว)

```bash
# ตั้งค่าชื่อและอีเมล
git config --global user.name "Your Name"
git config --global user.email "your.email@example.com"

# ตั้งค่า default branch เป็น main
git config --global init.defaultBranch main

# ตั้งค่า editor
git config --global core.editor "code --wait"  # สำหรับ VS Code
```

## Tips

1. **ใช้ Commit Message ที่มีความหมาย**
   - ✨ สำหรับฟีเจอร์ใหม่
   - 🐛 สำหรับแก้ bug
   - 📚 สำหรับอัปเดตเอกสาร
   - 🔧 สำหรับการปรับแต่งหรือ refactor

2. **Commit บ่อยๆ** แต่ละ commit ควรมีการเปลี่ยนแปลงที่สมบูรณ์

3. **ใช้ .gitignore** เพื่อไม่ให้ไฟล์ที่ไม่จำเป็นถูก track

4. **ตรวจสอบก่อน commit**
   ```bash
   git diff
   git status
   ```

## เกิดปัญหาแล้วทำยังไง?

### ยกเลิก commit ล่าสุด (แต่เก็บการเปลี่ยนแปลง)
```bash
git reset --soft HEAD~1
```

### ยกเลิกการเปลี่ยนแปลงที่ยังไม่ commit
```bash
git checkout -- filename
git checkout .  # ยกเลิกทั้งหมด
```

### ดึงการเปลี่ยนแปลงล่าสุดจาก remote
```bash
git pull origin main
```
