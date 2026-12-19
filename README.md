# Workflow Approval

API untuk mengelola workflow, langkah workflow, dan permintaan persetujuan.

## Cara menjalankan aplikasi

Prasyarat: Go 1.27 atau lebih baru dan server MySQL yang dapat diakses.

1. Buat database MySQL dan pengguna yang memiliki izin untuk membuat serta
   mengubah tabel di database tersebut.
2. Salin konfigurasi contoh dan isi nilai koneksi pada file `.env`:

   ```sh
   cp env.example .env
   ```

3. Jalankan aplikasi dari direktori proyek:

   ```sh
   go mod download
   go run .
   ```

Server berjalan di `http://localhost:8080`. Dokumentasi Swagger tersedia di
`http://localhost:8080/swagger/index.html`.

Untuk menjalankan pengujian:

```sh
go test ./...
```

## Konfigurasi database

Aplikasi menggunakan MySQL dan membaca file `.env` dari direktori kerja:

| Variabel      | Keterangan                      |
| ------------- | ------------------------------- |
| `DB_HOST`     | Host server MySQL               |
| `DB_PORT`     | Port server MySQL               |
| `DB_USERNAME` | Nama pengguna MySQL             |
| `DB_PASSWORD` | Kata sandi MySQL                |
| `DB_DATABASE` | Nama database yang sudah dibuat |

File `.env` harus tersedia meskipun variabel lingkungan telah diatur. GORM
menjalankan `AutoMigrate` untuk tabel workflow, workflow step, dan request saat
aplikasi dimulai. Jangan menyimpan kredensial database di repositori.

## Daftar endpoint API

Semua endpoint berada pada `http://localhost:8080`. Parameter `{id}` adalah
UUID. Endpoint yang menerima body menggunakan JSON.

| Metode | Endpoint                 | Keterangan                                                                  |
| ------ | ------------------------ | --------------------------------------------------------------------------- |
| `POST` | `/workflows`             | Membuat workflow; body: `{"name":"Purchase Approval"}`                      |
| `GET`  | `/workflows`             | Menampilkan semua workflow                                                  |
| `GET`  | `/workflows/{id}`        | Menampilkan workflow berdasarkan ID                                         |
| `POST` | `/workflows/{id}/steps`  | Membuat step; body berisi `workflow_id`, `level`, `actor`, dan `conditions` |
| `GET`  | `/workflows/{id}/steps`  | Menampilkan step untuk workflow                                             |
| `POST` | `/requests`              | Membuat request; body berisi `workflow_id`, `current_step`, dan `amount`    |
| `GET`  | `/requests/{id}`         | Menampilkan request berdasarkan ID                                          |
| `POST` | `/requests/{id}/approve` | Menyetujui request yang berstatus `PENDING`                                 |
| `POST` | `/requests/{id}/reject`  | Menolak request yang berstatus `PENDING`                                    |

Saat membuat workflow step, `workflow_id` mengacu kepada UUID yang bisa dilihat melalui `GET /workflows`. Masukkan dalam body dan gunakan ID yang sama
dengan parameter URL. Implementasi saat ini memvalidasi bentuk ID dalam parameter URL, tetapi menggunakan `workflow_id` dari body untuk menyimpan step.

Respons JSON menggunakan field `success`, `data`, dan `error`; kode kesalahan
HTTP bergantung pada endpoint dan jenis kesalahan.

## Penjelasan design decision

**Automatic advancements and approvals**

- Request baru harus memiliki `current_step: 1` dan `amount` lebih besar dari 0.
  Saat request dibuat, step diurutkan berdasarkan `level`. Request maju ke step
  berikutnya jika `amount` lebih besar dari atau sama dengan nilai numerik `conditions.min_amount`
  pada step saat ini; proses berulang sampai syarat tidak terpenuhi atau step
  terakhir tercapai.
- Request otomatis `APPROVED` jika mencapai step terakhir dan `amount` lebih
  besar dari atau sama dengan `min_amount` step tersebut, atau jika step terakhir
  tidak memiliki `min_amount`. Selain itu, request tetap `PENDING` pada level
  yang dicapai. Step sebelum step terakhir yang diperiksa harus memiliki
  `min_amount` numerik, misalnya `{"min_amount": 1000000}`; nilai yang hilang
  atau bukan angka menyebabkan error. Nilai `min_amount` pada step terakhir
  juga harus numerik jika tersedia.
- Aturan step terakhir juga berlaku untuk workflow dengan satu step di level 1;
  jika tidak ada step, request tetap `PENDING` di level 1.

Implementasi:

```go
func (s *RequestService) Create(r *model.RequestDTO) (*model.Request, error) {
	if r.CurrentStep != 1 {
		return nil, fmt.Errorf("current step must be 1 or null for new request")
	}

	if r.Amount <= 0 {
		return nil, fmt.Errorf("request amount must be greater than 0")
	}

	workflowSteps, err := s.workflowStepRepo.GetWhere(map[string]interface{}{"workflow_id": r.WorkflowID})

	if err != nil {
		return nil, fmt.Errorf("failed to get workflow steps: %w", err)
	}

	sort.Slice(workflowSteps, func(i, j int) bool {
		return workflowSteps[i].Level < workflowSteps[j].Level
	})

	amount := new(big.Float).SetUint64(uint64(r.Amount))
	currentStep := r.CurrentStep
	status := model.RequestStatusPending

	for step := 0; step+1 < len(workflowSteps); step++ {
		minimum, ok := workflowSteps[step].Conditions["min_amount"].(float64)
		if !ok {
			return nil, fmt.Errorf("workflow step %d must have a numeric min_amount", workflowSteps[step].Level)
		}
		if amount.Cmp(new(big.Float).SetFloat64(minimum)) < 0 {
			break
		}
		currentStep = workflowSteps[step+1].Level
	}

	if len(workflowSteps) > 0 && currentStep == workflowSteps[len(workflowSteps)-1].Level {
		lastStep := workflowSteps[len(workflowSteps)-1]
		minimumValue, exists := lastStep.Conditions["min_amount"]
		if !exists {
			status = model.RequestStatusApproved
		} else {
			lastMinimum, ok := minimumValue.(float64)
			if !ok {
				return nil, fmt.Errorf("workflow step %d must have a numeric min_amount", lastStep.Level)
			}
			if amount.Cmp(new(big.Float).SetFloat64(lastMinimum)) >= 0 {
				status = model.RequestStatusApproved
			}
		}
	}

	r.CurrentStep = currentStep
	request := r.ToModel()
	request.Status = status
	return s.requestRepo.Create(request)
}
```

Testing:

```go
func TestRequestServiceCreateAdvancesWorkflowLevels(t *testing.T) {
  //...

  // Berikut adalah WorkflowStep beserta minimum amount nya
	steps := []stepRow{
    {1, `{"min_amount":100}`},
		{2, `{"min_amount":200}`},
		{3, `{"min_amount":300}`},
	}

  // Berikut adalah Request yang dibuat terhadap workflow dengan steps di atas. Perhatikan `amount` dan `wantStatus`.
	tests := []testCase{
		{name: "single step auto-approved", amount: 100, steps: []stepRow{{1, `{}`}}, wantStep: 1, wantStatus: model.RequestStatusApproved},
		{name: "single step below threshold stays pending", amount: 100, steps: []stepRow{{1, `{"min_amount":1000}`}}, wantStep: 1, wantStatus: model.RequestStatusPending},
		{name: "single step equal to threshold auto-approves", amount: 100, steps: []stepRow{{1, `{"min_amount":100}`}}, wantStep: 1, wantStatus: model.RequestStatusApproved},
		{name: "missing final threshold auto-approves", amount: 100, steps: []stepRow{{1, `{"min_amount":100}`}, {2, `{}`}}, wantStep: 2, wantStatus: model.RequestStatusApproved},
		{name: "missing final threshold auto-approves above previous threshold", amount: 201, steps: []stepRow{{1, `{"min_amount":100}`}, {2, `{}`}}, wantStep: 2, wantStatus: model.RequestStatusApproved},
		{name: "below first threshold", amount: 99, steps: steps, wantStep: 1, wantStatus: model.RequestStatusPending},
		{name: "equal to first threshold", amount: 100, steps: steps, wantStep: 2, wantStatus: model.RequestStatusPending},
		{name: "above first threshold", amount: 101, steps: steps, wantStep: 2, wantStatus: model.RequestStatusPending},
		{name: "equal to second threshold", amount: 200, steps: steps, wantStep: 3, wantStatus: model.RequestStatusPending},
		{name: "highest level below its threshold", amount: 201, steps: steps, wantStep: 3, wantStatus: model.RequestStatusPending},
		{name: "equal to highest threshold", amount: 300, steps: steps, wantStep: 3, wantStatus: model.RequestStatusApproved},
		{name: "above highest threshold", amount: 301, steps: steps, wantStep: 3, wantStatus: model.RequestStatusApproved},
	}

	/...
}
```

**Concurrency pada `APPROVED` dan `REJECTED` yang parallel**

- Request baru disimpan dengan status `PENDING` atau otomatis `APPROVED` sesuai
  aturan step di atas. Operasi approve dan reject hanya menerima request yang
  masih `PENDING` dan menyimpan status akhir `APPROVED` atau `REJECTED`.
- Mutex pada `RequestService` menserialkan operasi approve dan reject melalui
  instance service yang sama.

Implementasi

```go
func (s *RequestService) Approve(id string) (*model.Request, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // Semua proses menunggu mutex di sini

	request, err := s.requestRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusApproved
	if err := s.requestRepo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

func (s *RequestService) Reject(id string) (*model.Request, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock() // Semua proses menunggu mutex di sini

	request, err := s.requestRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if request.Status != model.RequestStatusPending {
		return nil, fmt.Errorf("request is not pending")
	}

	request.Status = model.RequestStatusRejected
	if err := s.requestRepo.Save(request); err != nil {
		return nil, err
	}
	return request, nil
}

```

Testing:

```go

func TestRequestServiceConcurrentApprove(t *testing.T) {
	// Tes untuk APPROVED pada 1 request secara parallel.
}

func TestRequestServiceConcurrentReject(t *testing.T) {
	// Tes untuk REJECTED pada 1 request secara parallel.
        // Sebenarnya tidak perlu, tapi jadi efek samping dari concurrency pada approval.
        // (Lihat Trade-off di bawah.)
}

func TestRequestServiceConcurrentApproveAndReject(t *testing.T) {
  // Tes untuk APPROVED dan REJECTED pada 1 request secara parallel
}
```

**Database dan model**

- Data Transfer Objects (DTO) jugha dibuatkan untuk memudahkan bentuk response dan request.
- GORM menangani akses MySQL dan migrasi skema.
- Pasangan `workflow_id` dan `level` pada entitas workflow step memiliki indeks unik (**pairwise-unique**).

**Testing**
Pengujian unit menggunakan mock SQL.

## Asumsi, trade-off dan afterthoughts

- **Trade-off**: Status `APPROVED` dan `REJECTED` adalah terminal: tidak bisa berganti ke status lain jika mencapai salah satu status ini.
  Karena proses approval harus concurrent, dan tidak boleh dipengaruhi oleh rejection yang bersamaan, maka rejection juga harus concurrent.
  Alhasil, trade-off nya adalah rejection juga ikut menjadi concurrent.

- **Asumsi**: Setiap workflow step yang diperiksa hanya berdasarkan perbandingan amount dan min_amount. Tidak ada jenis kondisi lain.

- **Trade-off** Mutex hanya berlaku dalam satu instance service, bukan antarproses atau
  antarserver. Alhasil, jika ada dua atau lebih server/instance API ini yang menjalankan approval/rejection secara bersamaan,
  database akan mencerminkan hasil yang tidak konsisten dengan jika hanya ada satu instance.
- **Asumsi**: Operasi `Save` dan `Delete` tidak perlu menggunakan mutex.

- **Afterthought**: Endpoint belum menerapkan autentikasi atau otorisasi aktor. Beberapa kesalahan
  bisnis dan request yang tidak ditemukan pada endpoint approve/reject saat ini
  dikembalikan sebagai HTTP 500.

- **Afterthought**: Handler pembuatan workflow saat ini dapat panic setelah penyimpanan berhasil
  karena memeriksa pesan dari error yang bernilai `nil`. Akibatnya respons
  sukses tidak terkirim meskipun workflow mungkin sudah tersimpan.
