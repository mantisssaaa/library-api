PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS books (
  id TEXT PRIMARY KEY,
  title TEXT,
  author TEXT,
  isbn TEXT,
  year INTEGER,
  status TEXT
);
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  name TEXT,
  email TEXT UNIQUE,
  password_hash TEXT,
  role TEXT,
  registration_date TEXT
);
CREATE TABLE IF NOT EXISTS issues (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  book_id TEXT,
  user_id TEXT,
  issue_date TEXT,
  due_date TEXT,
  return_date TEXT,
  FOREIGN KEY(book_id) REFERENCES books(id),
  FOREIGN KEY(user_id) REFERENCES users(id)
);