-- mLITE Initial Schema Rollback Migration
-- Drops all tables in reverse order of creation

-- Drop activity_logs table (has foreign key to users)
DROP TABLE IF EXISTS activity_logs;

-- Drop settings table
DROP TABLE IF EXISTS settings;

-- Drop modules table
DROP TABLE IF EXISTS modules;

-- Drop users table (has foreign key to departments)
DROP TABLE IF EXISTS users;

-- Drop departments table
DROP TABLE IF EXISTS departments;