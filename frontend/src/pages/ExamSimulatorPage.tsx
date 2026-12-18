import React, { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type {
  Course,
  ExamPackage,
  StartAttemptResponse,
  SubmitAttemptResponse,
} from '../types/api';

interface ExamSimulatorPageProps {
  selectedCourse: Course | null;
}

export const ExamSimulatorPage: React.FC<ExamSimulatorPageProps> = ({ selectedCourse }) => {
  const { token } = useAuth();
  const [packages, setPackages] = useState<ExamPackage[]>([]);
  const [activeAttempt, setActiveAttempt] = useState<StartAttemptResponse | null>(null);
  const [answers, setAnswers] = useState<Record<number, string>>({});
  const [currentIdx, setCurrentIdx] = useState(0);
  const [remainingSec, setRemainingSec] = useState(0);
  const [result, setResult] = useState<SubmitAttemptResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!token || !selectedCourse) return;
    setError(null);
    api
      .listExams(selectedCourse.id, token)
      .then((data) => setPackages(data || []))
      .catch((err: Error) => setError(err.message));
  }, [selectedCourse, token]);

  useEffect(() => {
    if (!activeAttempt || result) return;
    const tick = () => {
      const diff = Math.max(
        0,
        Math.floor((new Date(activeAttempt.expires_at).getTime() - Date.now()) / 1000),
      );
      setRemainingSec(diff);
    };
    tick();
    const timer = window.setInterval(tick, 1000);
    return () => window.clearInterval(timer);
  }, [activeAttempt, result]);

  const startExam = async (examId: number) => {
    if (!token) return;
    setError(null);
    setResult(null);
    setAnswers({});
    setCurrentIdx(0);
    setBusy(true);
    try {
      const res = await api.startAttempt(examId, token);
      setActiveAttempt(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memulai simulasi');
    } finally {
      setBusy(false);
    }
  };

  const submitExam = async () => {
    if (!token || !activeAttempt) return;
    setError(null);
    setBusy(true);
    try {
      const payload = Object.entries(answers).map(([qId, selected_option]) => ({
        question_id: Number(qId),
        selected_option,
      }));
      const res = await api.submitAttempt(activeAttempt.attempt.id, payload, token);
      setResult(res);
      setActiveAttempt(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal mengumpulkan jawaban');
    } finally {
      setBusy(false);
    }
  };

  const formatTimer = (sec: number) => {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  };

  if (!token || !selectedCourse) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white p-6 text-sm text-slate-600">
        Masuk ke akun Anda dan pilih kelas dari Katalog untuk mengikuti Latihan & Simulasi CAT CPNS.
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {error && <p className="rounded-lg bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}

      {!activeAttempt && !result && (
        <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
          <h2 className="text-xl font-bold">Paket Latihan & Tryout — {selectedCourse.title}</h2>
          <div className="mt-4 grid gap-4 md:grid-cols-2">
            {packages.map((pkg) => (
              <div
                key={pkg.id}
                className="flex items-center justify-between rounded-lg border border-slate-200 p-4"
              >
                <div>
                  <span className="rounded bg-indigo-50 px-2 py-0.5 text-xs font-semibold uppercase text-indigo-700">
                    {pkg.exam_type}
                  </span>
                  <h3 className="mt-1 font-bold text-slate-900">{pkg.title}</h3>
                  <p className="text-xs text-slate-500">Durasi: {pkg.duration_minutes} menit</p>
                </div>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void startExam(pkg.id)}
                  className="rounded-lg bg-indigo-600 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-700"
                >
                  Mulai Simulasi
                </button>
              </div>
            ))}
            {packages.length === 0 && (
              <p className="text-sm text-slate-500">Belum ada paket soal dipublikasikan.</p>
            )}
          </div>
        </section>
      )}

      {activeAttempt && (
        <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
          <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-4">
            <div>
              <h2 className="text-lg font-bold">{activeAttempt.exam_title}</h2>
              <p className="text-xs text-slate-500">
                Terjawab {Object.keys(answers).length} dari {activeAttempt.questions.length} soal
              </p>
            </div>
            <div className="flex items-center gap-3">
              <span
                className={`rounded-lg px-3 py-1.5 font-mono text-sm font-bold ${
                  remainingSec <= 300 ? 'bg-rose-100 text-rose-700' : 'bg-indigo-50 text-indigo-700'
                }`}
              >
                Sisa Waktu: {formatTimer(remainingSec)}
              </span>
              <button
                type="button"
                disabled={busy}
                onClick={() => void submitExam()}
                className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
              >
                Selesai & Nilai
              </button>
            </div>
          </div>

          {activeAttempt.questions[currentIdx] && (
            <div className="mt-5 space-y-4">
              <div className="flex items-center gap-2">
                <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-bold text-slate-700">
                  Soal {currentIdx + 1} / {activeAttempt.questions.length}
                </span>
                <span className="rounded bg-blue-50 px-2 py-0.5 text-xs font-bold text-blue-700">
                  {activeAttempt.questions[currentIdx].category_code}
                </span>
              </div>

              <p className="text-base font-medium text-slate-900">
                {activeAttempt.questions[currentIdx].question_text}
              </p>

              <div className="space-y-2">
                {activeAttempt.questions[currentIdx].options.map((opt) => {
                  const qId = activeAttempt.questions[currentIdx].id;
                  const selected = answers[qId] === opt.key;
                  return (
                    <button
                      key={opt.key}
                      type="button"
                      onClick={() => setAnswers((prev) => ({ ...prev, [qId]: opt.key }))}
                      className={`flex w-full items-center gap-3 rounded-lg border px-4 py-3 text-left text-sm transition ${
                        selected
                          ? 'border-indigo-600 bg-indigo-50 font-semibold text-indigo-900'
                          : 'border-slate-200 hover:bg-slate-50'
                      }`}
                    >
                      <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-current text-xs font-bold">
                        {opt.key}
                      </span>
                      <span>{opt.text}</span>
                    </button>
                  );
                })}
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 pt-3">
                <div className="flex flex-wrap gap-1.5">
                  {activeAttempt.questions.map((q, idx) => (
                    <button
                      key={q.id}
                      type="button"
                      onClick={() => setCurrentIdx(idx)}
                      className={`h-8 w-8 rounded text-xs font-bold ${
                        idx === currentIdx
                          ? 'bg-indigo-600 text-white'
                          : answers[q.id]
                            ? 'bg-emerald-100 text-emerald-800'
                            : 'bg-slate-100 text-slate-600'
                      }`}
                    >
                      {idx + 1}
                    </button>
                  ))}
                </div>

                <div className="flex gap-2">
                  <button
                    type="button"
                    disabled={currentIdx === 0}
                    onClick={() => setCurrentIdx((i) => Math.max(0, i - 1))}
                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold disabled:opacity-40"
                  >
                    Sebelumnya
                  </button>
                  <button
                    type="button"
                    disabled={currentIdx >= activeAttempt.questions.length - 1}
                    onClick={() =>
                      setCurrentIdx((i) => Math.min(activeAttempt.questions.length - 1, i + 1))
                    }
                    className="rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-semibold text-white disabled:opacity-40"
                  >
                    Berikutnya
                  </button>
                </div>
              </div>
            </div>
          )}
        </section>
      )}

      {result && (
        <section className="space-y-5 rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-100 pb-4">
            <div>
              <h2 className="text-xl font-bold text-slate-900">Hasil Simulasi SKD CPNS</h2>
              <p className="text-sm text-slate-500">Rekap skor total dan rincian per subtes</p>
            </div>
            <div className="rounded-xl bg-indigo-600 px-5 py-3 text-center text-white">
              <p className="text-xs uppercase tracking-wider text-indigo-100">Total Skor</p>
              <p className="text-2xl font-extrabold">{result.total_score}</p>
            </div>
          </div>

          <div className="grid gap-3 sm:grid-cols-3">
            {result.category_scores.map((cat) => (
              <div key={cat.category} className="rounded-lg border border-slate-200 bg-slate-50 p-4">
                <p className="text-xs font-bold uppercase text-indigo-700">{cat.category}</p>
                <p className="mt-1 text-2xl font-bold text-slate-900">{cat.score}</p>
                <p className="text-xs text-slate-500">
                  Benar {cat.correct_count} dari {cat.total_questions} soal
                </p>
              </div>
            ))}
          </div>

          <div className="space-y-3">
            <h3 className="text-base font-bold">Pembahasan Soal</h3>
            {result.reviews.map((rev, idx) => (
              <div key={rev.question_id} className="rounded-lg border border-slate-200 p-4 text-sm">
                <div className="flex items-center justify-between">
                  <span className="font-bold text-slate-900">
                    #{idx + 1} [{rev.category_code}]
                  </span>
                  <span
                    className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                      rev.is_correct
                        ? 'bg-emerald-50 text-emerald-700'
                        : 'bg-amber-50 text-amber-700'
                    }`}
                  >
                    Skor: +{rev.score_earned}
                  </span>
                </div>
                <p className="mt-2 text-slate-800">{rev.question_text}</p>
                <p className="mt-2 text-xs text-slate-600">
                  Jawaban Anda: <strong>{rev.selected_option || '-'}</strong> | Kunci:{' '}
                  <strong>{rev.correct_option}</strong>
                </p>
                {rev.explanation && (
                  <p className="mt-2 rounded bg-slate-50 p-2.5 text-xs text-slate-700">
                    <strong>Pembahasan:</strong> {rev.explanation}
                  </p>
                )}
              </div>
            ))}
          </div>

          <button
            type="button"
            onClick={() => setResult(null)}
            className="rounded-lg border border-slate-300 px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
          >
            Kembali ke Daftar Paket
          </button>
        </section>
      )}
    </div>
  );
};
