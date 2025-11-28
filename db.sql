CREATE TABLE corporates (
                            id SERIAL PRIMARY KEY,
                            corporate_code VARCHAR(50) UNIQUE NOT NULL,
                            corporate_name VARCHAR(200) NOT NULL,
                            address TEXT,
                            phone VARCHAR(50),
                            created_at TIMESTAMP DEFAULT NOW(),
                            updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE departments (
                             id SERIAL PRIMARY KEY,
                             department_name VARCHAR(200) NOT NULL,
                             corporate_id INT NOT NULL REFERENCES corporates(id) ON DELETE CASCADE,
                             created_at TIMESTAMP DEFAULT NOW(),
                             updated_at TIMESTAMP DEFAULT NOW()
);
CREATE TABLE import_logs (
                             id SERIAL PRIMARY KEY,
                             file_name VARCHAR(255),
                             description TEXT,
                             imported_at TIMESTAMP DEFAULT NOW(),
                             imported_by VARCHAR(120)
);
CREATE TABLE employees (
                           id SERIAL PRIMARY KEY,
                           employee_code VARCHAR(50) NOT NULL,
                           full_name VARCHAR(200) NOT NULL,
                           email VARCHAR(120),
                           phone VARCHAR(50),
                           address TEXT,
                           position VARCHAR(120),
                           join_date DATE,

                           corporate_id INT NOT NULL REFERENCES corporates(id) ON DELETE CASCADE,
                           department_id INT REFERENCES departments(id) ON DELETE SET NULL,
                           manager_id INT REFERENCES employees(id) ON DELETE SET NULL,

                           import_log_id INT REFERENCES import_logs(id) ON DELETE SET NULL,

                           is_active BOOLEAN DEFAULT TRUE,
                           created_at TIMESTAMP DEFAULT NOW(),
                           updated_at TIMESTAMP DEFAULT NOW()
);

