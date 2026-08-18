Kita pakai insurance cuma sebagai "arena bermain" untuk problem backend.

Aku sarankan kita mulai dari vehicle insurance claim karena modelnya intuitif.

1. Cerita bisnis paling sederhana

Bayangkan ada customer:

John punya asuransi mobil dengan coverage maksimal Rp100 juta.

Mobil John mengalami kecelakaan.

John mengajukan claim:

"Mobil saya rusak dan saya ingin mengajukan claim Rp20 juta."

Sistem kita perlu memproses:

Customer
   │
   │ owns
   ▼
Policy
   │
   │ claim against
   ▼
Claim

That's basically it.

Kita belum peduli:

jenis kecelakaan yang kompleks
bengkel
surveyor
fraud detection
AI
premium calculation
underwriting
profit perusahaan
risk scoring
reimbursement detail
regulatory compliance

Itu semua noise untuk tujuan belajar kita saat ini.

2. Entity Phase 1

Kita cukup punya 3 entity.

Customer
Customer
---------
id
name
email

Contoh:

1 | John Sung | john@gmail.com
Policy

Policy adalah kontrak asuransi yang dimiliki customer.

Policy
------
id
customer_id
coverage_amount
status

Misalnya:

1 | customer_id=1 | 100000000 | ACTIVE

Artinya John punya policy dengan coverage maksimal Rp100 juta.

Claim

Claim adalah permintaan pembayaran dari policy tersebut.

Claim
-----
id
policy_id
amount
description
status
created_at
updated_at

Contoh:

1 | policy=1 | 20000000 | "Front bumper damaged" | SUBMITTED
3. Workflow-nya juga kita bikin sesederhana mungkin

Claim punya lifecycle:

SUBMITTED
    │
    ▼
APPROVED
    │
    ▼
PAID

atau:

SUBMITTED
    │
    ▼
REJECTED

Jadi hanya ada 4 status:

SUBMITTED
APPROVED
REJECTED
PAID

Dan transition yang diperbolehkan:

SUBMITTED ──────> APPROVED
    │
    └────────────> REJECTED


APPROVED ────────> PAID

Tidak boleh:

PAID ────────────> APPROVED
REJECTED ────────> PAID
PAID ────────────> REJECTED

Ini sudah cukup untuk mulai belajar state machine sederhana di backend.

4. Lalu siapa yang approve?

Untuk Phase 1, anggap ada internal staff.

Kita bahkan tidak perlu bikin entity Staff/User dulu.

Misalnya:

POST /claims/123/approve

Backend mengubah:

SUBMITTED → APPROVED

Lalu:

POST /claims/123/pay

mengubah:

APPROVED → PAID

Nanti di fase yang lebih advanced, baru kita bisa bertanya:

"Bagaimana kalau approval dilakukan oleh service lain?"

Nah, itu baru menarik untuk distributed system.

5. Business rules kita batasi menjadi 5

Ini penting. Jangan tambahkan rule kalau belum dibutuhkan.

Rule #1 — Policy harus exist

Tidak boleh:

POST /claims


policy_id = 999

kalau policy 999 tidak ada.

Rule #2 — Policy harus ACTIVE

Kalau:

Policy status = EXPIRED

customer tidak boleh membuat claim baru.

Jadi:

ACTIVE   → boleh claim
EXPIRED  → tidak boleh
Rule #3 — Claim amount tidak boleh melebihi coverage

Misalnya:

coverage_amount = 100 juta

Claim:

20 juta → OK
80 juta → OK
100 juta → OK
120 juta → REJECT

Ini memberikan kita business validation yang cukup nyata.

Rule #4 — Hanya SUBMITTED yang boleh di-review
SUBMITTED → APPROVED
SUBMITTED → REJECTED

Tapi:

PAID → APPROVED

harus ditolak.

Rule #5 — Hanya APPROVED yang boleh dibayar
APPROVED → PAID

Sedangkan:

SUBMITTED → PAID

tidak boleh.

6. Maka API Phase 1 sebenarnya sedikit banget

Kita bisa mulai dengan:

POST   /customers
POST   /policies


POST   /claims
GET    /claims/{id}


POST   /claims/{id}/approve
POST   /claims/{id}/reject
POST   /claims/{id}/pay

Flow real-nya:

1. Create customer
       ↓
2. Create policy
       ↓
3. Submit claim
       ↓
4. Approve / Reject
       ↓
5. Pay

Contohnya:

POST /customers

↓

John

↓

POST /policies
customer_id: 1
coverage: 100000000

↓

POST /claims
policy_id: 1
amount: 20000000
description: "Car accident"

↓

Claim #1
status = SUBMITTED

↓

POST /claims/1/approve

↓

status = APPROVED

↓

POST /claims/1/pay

↓

status = PAID

Selesai.

Dan honestly, untuk Phase 1, itu sudah cukup.

7. Tapi justru dari sistem sesederhana ini kita bisa belajar banyak backend

Misalnya kita punya:

POST /claims

Di belakangnya:

HTTP Handler
      ↓
Claim Service
      ↓
Claim Repository
      ↓
MySQL

Kamu akan belajar:

HTTP
 ↓
routing
 ↓
request validation
 ↓
business logic
 ↓
database transaction
 ↓
SQL
 ↓
error handling
 ↓
response

Ini fundamental backend.

8. Dan nanti roadmap kita muncul secara natural

Sekarang:

POST /claims
      │
      ▼
Claim Service
      │
      ▼
MySQL

Semua synchronous.

Kemudian Phase 2 kita bikin problem:

"Setelah claim dibuat, ternyata proses review/assessment tidak perlu dilakukan dalam HTTP request."

Maka:

POST /claims
      │
      ▼
MySQL
      │
      ▼
Kafka
      │
      ▼
Claim Worker

Phase 3:

Kita menemukan bahwa policy logic, fraud logic, dan payment logic mulai punya lifecycle sendiri.

Maka:

             ┌────────────┐
             │   Claim    │
             └─────┬──────┘
                   │
        ┌──────────┼──────────┐
        ▼          ▼          ▼
     Policy      Fraud      Payment

Phase 4:

Lalu kita sengaja bikin failure.

Misalnya:

Claim Worker
     │
     │ process
     ▼
Payment Service
     │
     X
   timeout

Pertanyaan:

"Retry nggak?"

Retry.

"Kalau request pertama sebenarnya berhasil tapi response-nya timeout?"

Nah.

Boom. Kita punya duplicate payment problem.

Dari situ kita belajar:

Idempotency.

Ini jauh lebih meaningful daripada sekadar membaca artikel "What is idempotency?"

9. Jadi scope Phase 1 kita sebenarnya adalah ini
             ┌─────────────┐
             │   Customer  │
             └──────┬──────┘
                    │
                    │ 1:N
                    ▼
             ┌─────────────┐
             │   Policy    │
             └──────┬──────┘
                    │
                    │ 1:N
                    ▼
             ┌─────────────┐
             │    Claim    │
             └──────┬──────┘
                    │
              ┌─────┴─────┐
              ▼           ▼
          APPROVED     REJECTED
              │
              ▼
            PAID

Technology:

Go
 │
 ├── HTTP API
 ├── Service layer
 ├── Repository layer
 └── MySQL

Tidak ada:

Kafka       ❌
Redis       ❌
Docker      ❌
AWS         ❌
Kubernetes  ❌
Microservice ❌
Fraud AI    ❌

Dan menurutku ini level kompleksitas yang tepat untuk mulai.

Satu koreksi kecil terhadap cara kita belajar

Jangan anggap Phase 1 sebagai:

"Fase belajar Go."

Lebih tepat:

"Fase membangun backend system dengan Go."

Karena kamu sudah punya pengalaman Java/Spring. Kalau kita terlalu lama belajar syntax Go, itu opportunity cost yang buruk. Kita cukup pelajari Go ketika kebutuhan project memaksa kita mempelajarinya.

Misalnya:

"Kita butuh concurrent worker."

→ belajar goroutine/channel.

"Kita butuh graceful shutdown."

→ belajar context/signal.

"Kita butuh transaction."

→ belajar database/sql.

Dengan begitu project-driven learning, bukan tutorial-driven learning.