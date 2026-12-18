import React, { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Course, CourseDetail, Lesson, LessonCompletionResponse } from '../types/api';

interface LearningRoomPageProps {
  selectedCourse: Course | null;
}

export const LearningRoomPage: React.FC<LearningRoomPageProps> = ({ selectedCourse }) => {
  const { token } = useAuth();
  const [detail, setDetail] = useState<CourseDetail | null>(null);
  const [activeLesson, setActiveLesson] = useState<Lesson | null>(null);
  const [progress, setProgress] = useState<LessonCompletionResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loadingLesson, setLoadingLesson] = useState(false);

  useEffect(() => {
    if (!selectedCourse) return;
    setError(null);
    api
      .getCourseBySlug(selectedCourse.slug, token)
      .then((d) => setDetail(d))
      .catch((err: Error) => setError(err.message));
  }, [selectedCourse, token]);

  const openLesson = async (lessonId: number) => {
    setError(null);
    setLoadingLesson(true);
    try {
      const data = await api.getLesson(lessonId, token);
      setActiveLesson(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Materi terkunci atau gagal dimuat');
      setActiveLesson(null);
    } finally {
      setLoadingLesson(false);
    }
  };

  const markCompleted = async () => {
    if (!token || !activeLesson) return;
    setError(null);
    try {
      const res = await api.completeLesson(activeLesson.id, token);
      setProgress(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Gagal memperbarui progres');
    }
  };

  if (!selectedCourse) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white p-6 text-sm text-slate-600">
        Pilih kelas dari Katalog terlebih dahulu untuk membuka Ruang Belajar Asinkron.
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {progress && (
        <div className="rounded-xl border border-indigo-200 bg-indigo-50 p-4">
          <div className="flex items-center justify-between text-sm font-semibold text-indigo-900">
            <span>Progres Belajar Kelas</span>
            <span>
              {progress.completed_lessons}/{progress.total_lessons} materi ({progress.progress_percent}%)
            </span>
          </div>
          <div className="mt-2 h-2.5 w-full overflow-hidden rounded-full bg-indigo-200">
            <div
              className="h-full bg-indigo-600 transition-all"
              style={{ width: `${Math.min(100, progress.progress_percent)}%` }}
            />
          </div>
        </div>
      )}

      {error && <p className="rounded-lg bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}

      <div className="grid gap-6 md:grid-cols-3">
        <aside className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
          <h2 className="text-base font-bold text-slate-900">{selectedCourse.title}</h2>
          <p className="mt-1 text-xs text-slate-500">Silabus Modul Asinkron</p>

          <div className="mt-4 space-y-4">
            {detail?.sections.map((section) => (
              <div key={section.id}>
                <h3 className="text-xs font-bold uppercase tracking-wide text-slate-500">
                  {section.title}
                </h3>
                <ul className="mt-2 space-y-1">
                  {section.lessons?.map((lesson) => (
                    <li key={lesson.id}>
                      <button
                        type="button"
                        onClick={() => void openLesson(lesson.id)}
                        className={`flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm transition ${
                          activeLesson?.id === lesson.id
                            ? 'bg-indigo-50 font-semibold text-indigo-700'
                            : 'hover:bg-slate-50 text-slate-700'
                        }`}
                      >
                        <span className="truncate">{lesson.title}</span>
                        <span className="ml-2 shrink-0 text-xs text-slate-400">
                          {lesson.is_preview ? 'Preview' : `${lesson.duration_minutes}m`}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </aside>

        <main className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm md:col-span-2">
          {loadingLesson && <p className="text-sm text-slate-500">Memuat materi...</p>}

          {!loadingLesson && !activeLesson && (
            <p className="text-sm text-slate-500">
              Pilih salah satu materi di sebelah kiri untuk mulai belajar. Materi non-preview membutuhkan
              enrollment berstatus aktif.
            </p>
          )}

          {activeLesson && (
            <div className="space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
                <div>
                  <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-semibold uppercase text-slate-600">
                    {activeLesson.content_type}
                  </span>
                  <h2 className="mt-1 text-xl font-bold text-slate-900">{activeLesson.title}</h2>
                </div>
                {token && (
                  <button
                    type="button"
                    onClick={() => void markCompleted()}
                    className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
                  >
                    Tandai Materi Selesai
                  </button>
                )}
              </div>

              {activeLesson.video_url && (
                <div className="rounded-lg bg-slate-900 p-4 text-sm text-slate-100">
                  <p className="text-xs text-slate-400">Tautan Video Pembelajaran:</p>
                  <a
                    href={activeLesson.video_url}
                    target="_blank"
                    rel="noreferrer"
                    className="mt-1 inline-block break-all text-indigo-300 underline"
                  >
                    {activeLesson.video_url}
                  </a>
                </div>
              )}

              {activeLesson.body_text && (
                <div className="prose max-w-none whitespace-pre-line text-sm leading-relaxed text-slate-700">
                  {activeLesson.body_text}
                </div>
              )}
            </div>
          )}
        </main>
      </div>
    </div>
  );
};
