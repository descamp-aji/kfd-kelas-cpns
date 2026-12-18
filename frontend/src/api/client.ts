import type {
  AuthResponse,
  CheckoutResponse,
  Course,
  CourseDetail,
  ExamPackage,
  Lesson,
  LessonCompletionResponse,
  LiveSession,
  Payment,
  Role,
  StartAttemptResponse,
  SubmitAttemptResponse,
  User,
} from '../types/api';

const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api/v1';

async function request<T>(path: string, options: RequestInit = {}, token?: string | null): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> | undefined),
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const json = await res.json().catch(() => ({}));
  if (!res.ok) {
    const message = json?.error?.message || `Request failed (${res.status})`;
    throw new Error(message);
  }
  return json.data as T;
}

export const api = {
  register: (body: { name: string; email: string; password: string }) =>
    request<AuthResponse>('/auth/register', { method: 'POST', body: JSON.stringify(body) }),

  login: (body: { email: string; password: string }) =>
    request<AuthResponse>('/auth/login', { method: 'POST', body: JSON.stringify(body) }),

  listCourses: () => request<Course[]>('/courses'),

  getCourseBySlug: (slug: string, token?: string | null) =>
    request<CourseDetail>(`/courses/${encodeURIComponent(slug)}`, {}, token),

  checkoutCourse: (courseId: number, token: string) =>
    request<CheckoutResponse>(`/courses/${courseId}/checkout`, { method: 'POST' }, token),

  confirmPayment: (invoiceCode: string, proofUrl: string, token: string) =>
    request<Payment>(
      `/payments/${encodeURIComponent(invoiceCode)}/confirm`,
      { method: 'POST', body: JSON.stringify({ proof_url: proofUrl }) },
      token,
    ),

  getLesson: (lessonId: number, token?: string | null) =>
    request<Lesson>(`/lessons/${lessonId}`, {}, token),

  completeLesson: (lessonId: number, token: string) =>
    request<LessonCompletionResponse>(`/lessons/${lessonId}/complete`, { method: 'POST' }, token),

  listLiveSessions: (courseId: number, token: string) =>
    request<LiveSession[]>(`/courses/${courseId}/live-sessions`, {}, token),

  listExams: (courseId: number, token: string) =>
    request<ExamPackage[]>(`/courses/${courseId}/exams`, {}, token),

  startAttempt: (examId: number, token: string) =>
    request<StartAttemptResponse>(`/exams/${examId}/attempts`, { method: 'POST' }, token),

  submitAttempt: (
    attemptId: number,
    answers: { question_id: number; selected_option: string }[],
    token: string,
  ) =>
    request<SubmitAttemptResponse>(
      `/attempts/${attemptId}/submit`,
      { method: 'POST', body: JSON.stringify({ answers }) },
      token,
    ),

  adminListPayments: (token: string, status?: string) =>
    request<Payment[]>(`/admin/payments${status ? `?status=${encodeURIComponent(status)}` : ''}`, {}, token),

  adminVerifyPayment: (paymentId: number, approve: boolean, token: string) =>
    request<Payment>(
      `/admin/payments/${paymentId}/verify`,
      { method: 'PATCH', body: JSON.stringify({ approve }) },
      token,
    ),

  adminListUsers: (token: string) => request<User[]>('/admin/users', {}, token),

  adminUpdateUserRole: (userId: number, role: Role, token: string) =>
    request<{ user_id: number; role: Role }>(
      `/admin/users/${userId}/role`,
      { method: 'PATCH', body: JSON.stringify({ role }) },
      token,
    ),
};
