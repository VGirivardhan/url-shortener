-- Setup script for URL Shortener database
-- Run this script as a PostgreSQL superuser to create the database and user
-- Create database
CREATE DATABASE urlshortener;
-- Create user (optional, you can use existing postgres user)
CREATE USER urlshortener_user WITH PASSWORD 'password';
-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE urlshortener TO urlshortener_user;
-- Connect to the database to set up schema permissions
\ c urlshortener;
-- Grant schema permissions
GRANT ALL ON SCHEMA public TO urlshortener_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO urlshortener_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO urlshortener_user;
-- Show created database
\ l