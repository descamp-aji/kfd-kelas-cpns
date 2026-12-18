import React, { useEffect, useState } from 'react';
import { api } from '../api/client';
import { useAuth } from '../context/AuthContext';
import type { Course, LiveSession } from '../types/api';

interface LiveSessionsPageProps {
  selectedCourse: Course | null;
}

export const LiveSessionsPage: React.FC<LiveSessionsPageProps> = ({ selectedCourse }) => {
  const { token } = useAuth();
  const [sessions, setSessions] = useState<LiveSession[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!token || !selectedCourse) return;
    setLoading(true);
    setError(null);
    api
      .listLiveSessions(selectedCourse.id, token)
      .then((data) => setSessions(data || []))
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false));
  }, [selectedCourse, token]);

  if (!token || !selectedCourse) {
    return (
      <div className="rounded-xl border border-slate-200 bg-white p-6 text-sm text-slate-600">
        Masuk ke akun Anda dan pilih kelas dari Katalog untuk melihat jadwal kelas live / bedah soal.
      </div>
    );
  }

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
      <h2 className="text-xl font-bold text-slate-900">Jadwal Sesi Live — {selectedCourse.title}</h2>
      <p className="mt-1 text-sm text-slate-500">
        Terurut berdasarkan waktu mulai terdekat. Akses tersedia bagi peserta dengan enrollment aktif.
      </p>

      {loading && <p className="mt-4 text-sm text-slate-500">Memuat jadwal live...</p>}
      {error && <p className="mt-4 rounded-lg bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}

      {!loading && !error && sessions.length === 0 && (
        <p className="mt-4 text-sm text-slate-500">Belum ada jadwal sesi live untuk kelas ini.</p>
      )}

      <div className="mt-5 space-y-3">
        {sessions.map((s) => (
          <div
            key={s.id}
            className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-slate-200 p-4"
          >
            <div>
              <span className="rounded-full bg-indigo-50 px-2.5 py-0.5 text-xs font-semibold uppercase text-indigo-700">
                {s.status}
              </span>
              <h3 className="mt-1 font-bold text-slate-900">{s.title}</h3>
              <p className="text-xs text-slate-500">
                {new Date(s.scheduled_start).toLocaleString('id-ID')} —{' '}
                {new Date(s.scheduled_end).toLocaleString('id-ID')}
              </p>
            </div>

            <div className="flex gap-2">
              {s.meeting_url && (
                <a
                  href={s.meeting_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-indigo-700"
                >
                  Masuk Kelas Live
                </a>
              )}
              {s.recording_url && (
                <a
                  href={s.recording_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                >
                  Tonton Rekaman
                </a>
              )}
            </div>
          </div>
        ))}
      </div>
    </section>
  );
};
