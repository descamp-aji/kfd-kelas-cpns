-- Migration: 000001_init_schema.down.sql

DROP TABLE IF EXISTS exam_attempt_answers;
DROP TABLE IF EXISTS exam_attempts;
DROP TABLE IF EXISTS exam_questions;
DROP TABLE IF EXISTS exam_packages;
DROP TABLE IF EXISTS live_sessions;
DROP TABLE IF EXISTS lesson_progress;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS enrollments;
DROP TABLE IF EXISTS lessons;
DROP TABLE IF EXISTS sections;
DROP TABLE IF EXISTS courses;
DROP TABLE IF EXISTS users;
