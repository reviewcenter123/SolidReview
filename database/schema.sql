-- departments
CREATE TABLE IF NOT EXISTS departments(
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

INSERT INTO departments(name) VALUES
('Bangla'),
('English'),
('Economics'),
('Computer Science & Engineering'),
('History and Archaeology'),
('International Relations'),
('Development Studies'),
('Electrical and Electronic Engineering'),
('Accounting'),
('General Education')
ON CONFLICT (name) DO NOTHING;


-- teachers
CREATE TABLE IF NOT EXISTS teachers(
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    department_id INTEGER NOT NULL,
    designation TEXT NOT NULL DEFAULT 'Lecturer',
    chairman BOOLEAN NOT NULL DEFAULT FALSE,
    FOREIGN KEY (department_id) REFERENCES departments (id) ON DELETE CASCADE,
    UNIQUE (name, department_id),
    CHECK (designation IN ('Lecturer','Professor','Assistant Professor','Associate Professor'))
);

INSERT INTO teachers (name, department_id, designation) VALUES
('Md. Abdul Halim', 1, 'Assistant Professor'),
('Md. Angur Hossain', 1, 'Assistant Professor'),
('Dr. Saddam Hossain', 1, 'Assistant Professor'),
('Dr. Muhammad Sajidul Islam', 1, 'Assistant Professor'),
('Md. Najmul Hasan', 1, 'Lecturer'),
('Samiya Rahman', 1, 'Lecturer'),
('Mahfuja Mahbub', 1, 'Lecturer'),
('Md. Samzir Ahmed', 1, 'Lecturer'),
('Naholy Akashlina', 1, 'Lecturer'),
('Mohammad Shahidul Islam Chowdhury', 2, 'Associate Professor'),
('Hafsa Akter', 2, 'Assistant Professor'),
('Safi Ullah', 2, 'Assistant Professor'),
('Gopashis Biswas G. Son', 2, 'Assistant Professor'),
('Mahmud Al Hasan', 2, 'Lecturer'),
('Saheeh Shafi', 2, 'Lecturer'),
('Nishat Anjum Risa', 2, 'Lecturer'),
('Md. Mahbubul Islam', 2, 'Lecturer'),
('Neelanti Nawsheen', 2, 'Lecturer'),
('Sirajul Islam', 3, 'Associate Professor'),
('Shovon Roy', 3, 'Assistant Professor'),
('Shihab Uddin Suman', 3, 'Lecturer'),
('Saidatus Saba', 3, 'Lecturer'),
('Jannat Sharmin Moon', 3, 'Lecturer'),
('Md. Aminul Islam', 3, 'Lecturer'),
('Samia Jahan', 3, 'Lecturer'),
('Wazahat Ullah', 3, 'Lecturer'),
('Mst. Umma Kulsum', 3, 'Lecturer'),
('Abdullah Al Shiam', 4, 'Assistant Professor'),
('Shahnaj Parvin', 4, 'Assistant Professor'),
('Md Anwarul Islam Abir', 4, 'Assistant Professor'),
('Md. Mafiul Hasan Matin', 4, 'Lecturer'),
('Farida Siddiqi Prity', 4, 'Lecturer'),
('Kohinur Parvin', 4, 'Lecturer'),
('Md. Shovon', 4, 'Lecturer'),
('Professor Dr. Anichha Parvin', 5, 'Professor'),
('Dr. Abu Sayem Md. Mohsin', 5, 'Associate Professor'),
('Priangka Rashmi Hazra', 5, 'Lecturer'),
('Mahmud Al Hasan', 6, 'Lecturer'),
('Ferdousi Zaman', 6, 'Lecturer'),
('Kawsar Uddin Mahmud', 6, 'Lecturer'),
('Shahnaj Parvin', 8, 'Assistant Professor'),
('Dr. Md. Abdul Karim', 8, 'Assistant Professor'),
('Md. Abul Kalam Azad', 8, 'Lecturer'),
('MD. Reyazul Islam Rofe', 8, 'Lecturer'),
('Shovon Roy', 9, 'Assistant Professor'),
('Dr. Md. Helal Uddin', 9, 'Associate Professor'),
('Md. Iqbal Hossain', 9, 'Assistant Professor'),
('Md. Shahnewaj', 9, 'Lecturer'),
('Anamul Kabir Jewel', 9, 'Lecturer'),
('Dr. Muhammad Sajidul Islam', 10, 'Lecturer'),
('Yeasir Ahmed', 10, 'Lecturer'),
('Md. Kamrul Hasan', 10, 'Lecturer'),
('Jannatul Ferdous', 10, 'Lecturer')
ON CONFLICT (name, department_id) DO NOTHING;


-- reviews
CREATE TABLE IF NOT EXISTS reviews(
    id SERIAL PRIMARY KEY,
    teacher_id INTEGER NOT NULL,
    review TEXT NOT NULL,
    name VARCHAR(50) NOT NULL,
    time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(teacher_id) REFERENCES teachers(id) ON DELETE CASCADE
);


CREATE INDEX IF NOT EXISTS idx_teachers_department ON teachers(department_id);
CREATE INDEX IF NOT EXISTS idx_reviews_teacher ON reviews(teacher_id);
CREATE INDEX IF NOT EXISTS idx_reviews_name ON reviews(name);