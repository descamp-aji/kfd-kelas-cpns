export type Role = 'student' | 'instructor' | 'admin';

export interface User {
  id: number;
  name: string;
  email: string;
  role: Role;
  created_at: string;
}

export interface AuthResponse {
  access_token: string;
  token_type: string;
  user: User;
}

export interface Course {
  id: number;
  instructor_id: number;
  title: string;
  slug: string;
  description: string;
  thumbnail_url?: string;
  price: number;
  is_published: boolean;
}

export interface Lesson {
  id: number;
  section_id: number;
  course_id?: number;
  title: string;
  content_type: 'video' | 'article' | 'quiz';
  video_url?: string;
  body_text?: string;
  duration_minutes: number;
  is_preview: boolean;
  sort_order: number;
}

export interface Section {
  id: number;
  course_id: number;
  title: string;
  sort_order: number;
  lessons?: Lesson[];
}

export interface CourseDetail {
  course: Course;
  sections: Section[];
}

export interface LessonCompletionResponse {
  lesson_id: number;
  course_id: number;
  is_completed: boolean;
  completed_lessons: number;
  total_lessons: number;
  progress_percent: number;
}

export interface Enrollment {
  id: number;
  user_id: number;
  course_id: number;
  status: 'active' | 'pending' | 'expired';
  enrolled_at?: string;
}

export interface Payment {
  id: number;
  user_id: number;
  course_id: number;
  enrollment_id: number;
  invoice_code: string;
  amount: number;
  payment_method: 'manual_transfer' | 'gateway';
  proof_url?: string;
  status: 'pending' | 'waiting_verification' | 'paid' | 'failed' | 'expired';
  verified_by?: number;
  paid_at?: string;
  created_at: string;
}

export interface CheckoutResponse {
  enrollment: Enrollment;
  payment?: Payment;
  instructions?: string;
}

export interface LiveSession {
  id: number;
  course_id: number;
  instructor_id: number;
  title: string;
  scheduled_start: string;
  scheduled_end: string;
  meeting_url?: string;
  recording_url?: string;
  status: 'scheduled' | 'live' | 'completed' | 'cancelled';
}

export interface ExamPackage {
  id: number;
  course_id: number;
  title: string;
  exam_type: 'practice' | 'tryout';
  duration_minutes: number;
  is_published: boolean;
}

export interface AttemptQuestion {
  id: number;
  category_code: 'TWK' | 'TIU' | 'TKP' | 'OTHER';
  question_text: string;
  options: { key: string; text: string }[];
  sort_order: number;
}

export interface StartAttemptResponse {
  attempt: {
    id: number;
    exam_package_id: number;
    started_at: string;
    status: 'in_progress' | 'submitted';
  };
  exam_title: string;
  duration_minutes: number;
  expires_at: string;
  questions: AttemptQuestion[];
}

export interface CategoryScoreSummary {
  category: 'TWK' | 'TIU' | 'TKP' | 'OTHER';
  total_questions: number;
  correct_count: number;
  score: number;
}

export interface QuestionReview {
  question_id: number;
  category_code: 'TWK' | 'TIU' | 'TKP' | 'OTHER';
  question_text: string;
  selected_option: string;
  correct_option: string;
  is_correct: boolean;
  score_earned: number;
  explanation?: string;
}

export interface SubmitAttemptResponse {
  total_score: number;
  category_scores: CategoryScoreSummary[];
  reviews: QuestionReview[];
}
