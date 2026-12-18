package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"github.com/kelas-cpns/api/internal/domain"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		logger.Error("DB_DSN environment variable is required")
		os.Exit(1)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Error("failed to open mysql", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("failed to connect mysql", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if err := runSeed(ctx, db, logger); err != nil {
		logger.Error("seed failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("seeding completed successfully")
}

func runSeed(ctx context.Context, db *sql.DB, logger *slog.Logger) error {
	const demoPassword = "Password123!"
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}
	passwordHash := string(hashBytes)

	// 1. Seed Users (admin, instructor, student)
	adminID, err := upsertUser(ctx, db, "Admin Kelas CPNS", "admin@kelascpns.id", passwordHash, domain.RoleAdmin)
	if err != nil {
		return err
	}
	instructorID, err := upsertUser(ctx, db, "Mentor Raka Pratama", "mentor@kelascpns.id", passwordHash, domain.RoleInstructor)
	if err != nil {
		return err
	}
	studentID, err := upsertUser(ctx, db, "Siti Rahmawati", "peserta@kelascpns.id", passwordHash, domain.RoleStudent)
	if err != nil {
		return err
	}
	logger.Info("users ready", slog.Uint64("admin_id", adminID), slog.Uint64("instructor_id", instructorID), slog.Uint64("student_id", studentID))

	// 2. Seed Courses (1 free, 1 paid)
	freeCourseID, err := upsertCourse(ctx, db, instructorID,
		"Pengantar Seleksi CPNS & Strategi SKD",
		"pengantar-cpns-gratis",
		"Kelas gratis untuk memahami alur seleksi CASN, passing grade SKD (TWK, TIU, TKP), serta latihan simulasi CAT mini.",
		0,
		true,
	)
	if err != nil {
		return err
	}

	paidCourseID, err := upsertCourse(ctx, db, instructorID,
		"Bimbel Intensif SKD CPNS 2026 (TWK, TIU, TKP)",
		"bimbel-intensif-skd-2026",
		"Program lengkap persiapan SKD CPNS: modul video & ringkasan materi asinkron, kelas live bedah soal mingguan, dan paket tryout CAT berwaktu.",
		299000,
		true,
	)
	if err != nil {
		return err
	}

	// 3. Seed Sections & Lessons for Free Course
	freeSecID, err := upsertSection(ctx, db, freeCourseID, "Bab 1: Mengenal SKD & Sistem CAT BKN", 1)
	if err != nil {
		return err
	}
	if err := ensureLesson(ctx, db, freeSecID,
		"Memahami Passing Grade TWK, TIU, dan TKP",
		domain.ContentTypeArticle,
		nil,
		strPtr("Seleksi Kompetensi Dasar (SKD) terdiri dari tiga subtes utama:\n1. TWK (Tes Wawasan Kebangsaan) — benar bernilai 5, salah/kosong 0.\n2. TIU (Tes Intelegensia Umum) — benar bernilai 5, salah/kosong 0.\n3. TKP (Tes Karakteristik Pribadi) — setiap opsi memiliki bobot 1 hingga 5."),
		10,
		true,
		1,
	); err != nil {
		return err
	}
	if err := ensureLesson(ctx, db, freeSecID,
		"Strategi Manajemen Waktu 100 Menit CAT",
		domain.ContentTypeVideo,
		strPtr("https://www.youtube.com/watch?v=dQw4w9WgXcQ"),
		strPtr("Tonton video strategi pembagian waktu agar seluruh soal TKP, TWK, dan TIU dapat diselesaikan tanpa kehabisan waktu."),
		15,
		false,
		2,
	); err != nil {
		return err
	}

	// 4. Seed Sections & Lessons for Paid Course
	paidSec1ID, err := upsertSection(ctx, db, paidCourseID, "Bab 1: Penguatan TWK (Pilar Negara & Bela Negara)", 1)
	if err != nil {
		return err
	}
	if err := ensureLesson(ctx, db, paidSec1ID,
		"Preview: Bedah Soal Penalaran Pancasila",
		domain.ContentTypeArticle,
		nil,
		strPtr("Soal TWK modern menekankan penalaran implementasi nilai Pancasila dalam konteks pelayanan publik dan kehidupan berbangsa."),
		12,
		true,
		1,
	); err != nil {
		return err
	}
	if err := ensureLesson(ctx, db, paidSec1ID,
		"Materi Inti: UUD 1945 & Amandemen",
		domain.ContentTypeArticle,
		nil,
		strPtr("Ringkasan pasal-pasal kunci UUD 1945 hasil amandemen I-IV beserta kewenangan lembaga tinggi negara (MPR, DPR, DPD, Presiden, MA, MK, BPK, KY)."),
		25,
		false,
		2,
	); err != nil {
		return err
	}

	paidSec2ID, err := upsertSection(ctx, db, paidCourseID, "Bab 2: Trik Cepat TIU & TKP HOTS", 2)
	if err != nil {
		return err
	}
	if err := ensureLesson(ctx, db, paidSec2ID,
		"Silogisme & Penalaran Analitis Cepat",
		domain.ContentTypeVideo,
		strPtr("https://www.youtube.com/watch?v=dQw4w9WgXcQ"),
		strPtr("Teknik eliminasi opsi pada soal silogisme, deret angka, dan perbandingan kuantitatif dalam waktu kurang dari 45 detik."),
		30,
		false,
		1,
	); err != nil {
		return err
	}

	// 5. Seed Active Enrollment for Demo Student on Free Course (Paid Course left unenrolled for checkout testing)
	if err := ensureEnrollment(ctx, db, studentID, freeCourseID, domain.EnrollmentStatusActive); err != nil {
		return err
	}

	// 6. Seed Live Sessions (Synchronous)
	now := time.Now().UTC().Truncate(time.Hour)
	if err := ensureLiveSession(ctx, db, freeCourseID, instructorID,
		"Live Orientasi & Tanya Jawab Alur CPNS",
		now.Add(24*time.Hour),
		now.Add(25*time.Hour),
		"https://meet.google.com/cpns-orientasi-demo",
	); err != nil {
		return err
	}
	if err := ensureLiveSession(ctx, db, paidCourseID, instructorID,
		"Bedah Soal Live: TWK Penalaran & Integritas",
		now.Add(48*time.Hour),
		now.Add(50*time.Hour),
		"https://meet.google.com/cpns-twk-live",
	); err != nil {
		return err
	}
	if err := ensureLiveSession(ctx, db, paidCourseID, instructorID,
		"Bedah Soal Live: TIU Hitung Cepat & TKP Anti-Radikalisme",
		now.Add(96*time.Hour),
		now.Add(98*time.Hour),
		"https://meet.google.com/cpns-tiu-tkp-live",
	); err != nil {
		return err
	}

	// 7. Seed Exam Packages & Questions (Free Course mini tryout + Paid Course full practice)
	freeExamID, err := upsertExamPackage(ctx, db, freeCourseID, "Mini Simulasi SKD CPNS (TWK, TIU, TKP)", domain.ExamTypePractice, 15, true)
	if err != nil {
		return err
	}
	if err := seedSampleQuestions(ctx, db, freeExamID); err != nil {
		return err
	}

	paidExamID, err := upsertExamPackage(ctx, db, paidCourseID, "Tryout Akbar SKD Paket #1", domain.ExamTypeTryout, 100, true)
	if err != nil {
		return err
	}
	if err := seedSampleQuestions(ctx, db, paidExamID); err != nil {
		return err
	}

	logger.Info("demo credentials (password: Password123!)",
		slog.String("admin", "admin@kelascpns.id"),
		slog.String("instructor", "mentor@kelascpns.id"),
		slog.String("student", "peserta@kelascpns.id"),
	)
	return nil
}

func upsertUser(ctx context.Context, db *sql.DB, name, email, passwordHash string, role domain.Role) (uint64, error) {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, email).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("select user %s: %w", email, err)
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO users (name, email, password_hash, role) VALUES (?, ?, ?, ?)`,
		name, email, passwordHash, role,
	)
	if err != nil {
		return 0, fmt.Errorf("insert user %s: %w", email, err)
	}
	lastID, err := res.LastInsertId()
	return uint64(lastID), err
}

func upsertCourse(ctx context.Context, db *sql.DB, instructorID uint64, title, slug, desc string, price uint64, published bool) (uint64, error) {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM courses WHERE slug = ?`, slug).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("select course %s: %w", slug, err)
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO courses (instructor_id, title, slug, description, price, is_published) VALUES (?, ?, ?, ?, ?, ?)`,
		instructorID, title, slug, desc, price, published,
	)
	if err != nil {
		return 0, fmt.Errorf("insert course %s: %w", slug, err)
	}
	lastID, err := res.LastInsertId()
	return uint64(lastID), err
}

func upsertSection(ctx context.Context, db *sql.DB, courseID uint64, title string, order uint32) (uint64, error) {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM sections WHERE course_id = ? AND title = ?`, courseID, title).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("select section %s: %w", title, err)
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO sections (course_id, title, sort_order) VALUES (?, ?, ?)`,
		courseID, title, order,
	)
	if err != nil {
		return 0, fmt.Errorf("insert section %s: %w", title, err)
	}
	lastID, err := res.LastInsertId()
	return uint64(lastID), err
}

func ensureLesson(ctx context.Context, db *sql.DB, sectionID uint64, title string, contentType domain.ContentType, videoURL, bodyText *string, duration uint32, preview bool, order uint32) error {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM lessons WHERE section_id = ? AND title = ?`, sectionID, title).Scan(&id)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("select lesson %s: %w", title, err)
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO lessons (section_id, title, content_type, video_url, body_text, duration_minutes, is_preview, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sectionID, title, contentType, videoURL, bodyText, duration, preview, order,
	)
	return err
}

func ensureEnrollment(ctx context.Context, db *sql.DB, userID, courseID uint64, status domain.EnrollmentStatus) error {
	_, err := db.ExecContext(ctx,
		`INSERT IGNORE INTO enrollments (user_id, course_id, status, enrolled_at) VALUES (?, ?, ?, NOW())`,
		userID, courseID, status,
	)
	return err
}

func ensureLiveSession(ctx context.Context, db *sql.DB, courseID, instructorID uint64, title string, start, end time.Time, meetingURL string) error {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM live_sessions WHERE course_id = ? AND title = ?`, courseID, title).Scan(&id)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("select live session %s: %w", title, err)
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO live_sessions (course_id, instructor_id, title, scheduled_start, scheduled_end, meeting_url, status) VALUES (?, ?, ?, ?, ?, ?, 'scheduled')`,
		courseID, instructorID, title, start, end, meetingURL,
	)
	return err
}

func upsertExamPackage(ctx context.Context, db *sql.DB, courseID uint64, title string, examType domain.ExamType, duration uint32, published bool) (uint64, error) {
	var id uint64
	err := db.QueryRowContext(ctx, `SELECT id FROM exam_packages WHERE course_id = ? AND title = ?`, courseID, title).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("select exam package %s: %w", title, err)
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO exam_packages (course_id, title, exam_type, duration_minutes, is_published) VALUES (?, ?, ?, ?, ?)`,
		courseID, title, examType, duration, published,
	)
	if err != nil {
		return 0, fmt.Errorf("insert exam package %s: %w", title, err)
	}
	lastID, err := res.LastInsertId()
	return uint64(lastID), err
}

func seedSampleQuestions(ctx context.Context, db *sql.DB, examPackageID uint64) error {
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM exam_questions WHERE exam_package_id = ?`, examPackageID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	questions := []struct {
		category    domain.ExamCategory
		text        string
		options     []domain.ExamOption
		correct     string
		explanation string
		order       uint32
	}{
		{
			category: domain.ExamCategoryTWK,
			text:     "Pasal 1 Ayat (1) UUD 1945 menyatakan bahwa Negara Indonesia ialah Negara Kesatuan yang berbentuk...",
			options: []domain.ExamOption{
				{Key: "A", Text: "Republik"},
				{Key: "B", Text: "Federasi"},
				{Key: "C", Text: "Monarki Konstitusional"},
				{Key: "D", Text: "Persemakmuran"},
				{Key: "E", Text: "Serikat"},
			},
			correct:     "A",
			explanation: "Sesuai Pasal 1 Ayat (1) UUD NRI Tahun 1945: 'Negara Indonesia ialah Negara Kesatuan, yang berbentuk Republik.'",
			order:       1,
		},
		{
			category: domain.ExamCategoryTWK,
			text:     "Lembaga negara yang berwenang menguji undang-undang terhadap Undang-Undang Dasar 1945 adalah...",
			options: []domain.ExamOption{
				{Key: "A", Text: "Mahkamah Agung"},
				{Key: "B", Text: "Mahkamah Konstitusi"},
				{Key: "C", Text: "Komisi Yudisial"},
				{Key: "D", Text: "Dewan Perwakilan Rakyat"},
				{Key: "E", Text: "Badan Pemeriksa Keuangan"},
			},
			correct:     "B",
			explanation: "Berdasarkan Pasal 24C Ayat (1) UUD 1945, Mahkamah Konstitusi berwenang mengadili pada tingkat pertama dan terakhir untuk menguji UU terhadap UUD.",
			order:       2,
		},
		{
			category: domain.ExamCategoryTIU,
			text:     "Tentukan angka berikutnya pada deret: 3, 6, 12, 24, 48, ...",
			options: []domain.ExamOption{
				{Key: "A", Text: "72"},
				{Key: "B", Text: "84"},
				{Key: "C", Text: "96"},
				{Key: "D", Text: "108"},
				{Key: "E", Text: "120"},
			},
			correct:     "C",
			explanation: "Pola deret geometri dengan rasio x2: 48 x 2 = 96.",
			order:       3,
		},
		{
			category: domain.ExamCategoryTIU,
			text:     "Semua ASN wajib menjaga netralitas. Sebagian peserta pelatihan adalah ASN. Kesimpulan yang paling tepat adalah...",
			options: []domain.ExamOption{
				{Key: "A", Text: "Semua peserta pelatihan wajib menjaga netralitas"},
				{Key: "B", Text: "Sebagian peserta pelatihan wajib menjaga netralitas"},
				{Key: "C", Text: "Tidak ada peserta pelatihan yang merupakan ASN"},
				{Key: "D", Text: "Semua yang menjaga netralitas adalah peserta pelatihan"},
				{Key: "E", Text: "Sebagian ASN tidak wajib menjaga netralitas"},
			},
			correct:     "B",
			explanation: "Dari premis universal ('Semua ASN wajib netral') dan premis partikular ('Sebagian peserta adalah ASN'), kesimpulan sah adalah 'Sebagian peserta pelatihan wajib menjaga netralitas'.",
			order:       4,
		},
		{
			category: domain.ExamCategoryTKP,
			text:     "Saat bertugas di loket pelayanan publik, seorang warga lansia tampak kebingungan mengisi formulir digital sementara antrean cukup panjang. Sikap Anda adalah...",
			options: []domain.ExamOption{
				{Key: "A", Text: "Membantu warga tersebut dengan ramah sambil mengarahkan petugas pendamping agar antrean tetap lancar", Score: 5},
				{Key: "B", Text: "Memandu warga tersebut mengisi formulir sampai selesai meski antrean sedikit melambat", Score: 4},
				{Key: "C", Text: "Memberikan brosur petunjuk pengisian agar ia mencoba sendiri terlebih dahulu", Score: 3},
				{Key: "D", Text: "Memintanya menunggu sampai antrean sepi baru dibantu", Score: 2},
				{Key: "E", Text: "Menyarankannya pulang dan meminta bantuan keluarga di rumah", Score: 1},
			},
			correct:     "A",
			explanation: "Aspek Pelayanan Publik: Opsi A mendapat skor 5 karena solutif, empatik terhadap kelompok rentan, dan tetap menjaga kelancaran antrean.",
			order:       5,
		},
		{
			category: domain.ExamCategoryTKP,
			text:     "Rekan kerja Anda mengeluhkan sistem aplikasi baru instansi karena dianggap rumit dan mengajak Anda kembali memakai pencatatan manual. Sikap Anda adalah...",
			options: []domain.ExamOption{
				{Key: "A", Text: "Mengajak rekan belajar fitur aplikasi baru bersama dan melaporkan kendala teknis ke tim TI", Score: 5},
				{Key: "B", Text: "Tetap memakai aplikasi baru dan menyarankan rekan untuk membiasakan diri", Score: 4},
				{Key: "C", Text: "Menggunakan aplikasi baru sekaligus mencatat manual sebagai cadangan", Score: 3},
				{Key: "D", Text: "Menunggu instruksi tegas dari atasan sebelum memutuskan", Score: 2},
				{Key: "E", Text: "Ikut menggunakan pencatatan manual karena lebih cepat", Score: 1},
			},
			correct:     "A",
			explanation: "Aspek Teknologi Informasi & Komunikasi (TIK) serta Jejaring Kerja: Opsi A mendapat skor 5 karena proaktif beradaptasi, kolaboratif, dan konstruktif.",
			order:       6,
		},
	}

	for _, q := range questions {
		rawOpts, err := json.Marshal(q.options)
		if err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO exam_questions (exam_package_id, category_code, question_text, options_json, correct_option, explanation, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			examPackageID, q.category, q.text, string(rawOpts), q.correct, q.explanation, q.order,
		); err != nil {
			return fmt.Errorf("insert question order %d: %w", q.order, err)
		}
	}
	return nil
}

func strPtr(s string) *string { return &s }
