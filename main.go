package main

import (
	"SolidReview/database"
	"fmt"
	"net/http"
	"os"
	"text/template"
	"time"

	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("secret-key"))

func home(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {
		rows, err := database.DB.Query(`
		SELECT 
			reviews.id,
			reviews.teacher_id,
			reviews.review,
			reviews.name,
			reviews.time,
			UPPER(teachers.name),
			teachers.designation,
			teachers.chairman,
			departments.name
		FROM reviews
		JOIN teachers ON reviews.teacher_id = teachers.id
		JOIN departments ON teachers.department_id = departments.id
		`)
		if err != nil {
			fmt.Fprint(w, "Database error:"+err.Error())
			return
		}
		defer rows.Close()

		type Reviews struct {
			Review_id       int
			Teacher_id      int
			Review          string
			Name            string
			Time            time.Time
			Teacher_name    string
			Designation     string
			Chairman        bool
			Department_name string
		}

		var list []Reviews

		for rows.Next() {
			var p Reviews
			err := rows.Scan(
				&p.Review_id,
				&p.Teacher_id,
				&p.Review,
				&p.Name,
				&p.Time,
				&p.Teacher_name,
				&p.Designation,
				&p.Chairman,
				&p.Department_name,
			)
			if err != nil {
				continue
			}
			list = append(list, p)
		}

		t, err := template.ParseFiles("templates/index.html")
		if err != nil {
			fmt.Fprint(w, err.Error())
			return
		}

		err = t.ExecuteTemplate(w, "index.html", list)
		if err != nil {
			fmt.Fprint(w, err.Error())
		}
	}

	if r.Method == "POST" {
		teacher_id := r.FormValue("id")
		review := r.FormValue("review")
		name := r.FormValue("name")

		_, err := database.DB.Exec(
			"INSERT INTO reviews (teacher_id,review,name) VALUES($1,$2,$3)",
			teacher_id, review, name,
		)
		if err != nil {
			fmt.Fprint(w, "Error inserting review:"+err.Error())
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func post(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {
		teacher_id := r.FormValue("id")
		review := r.FormValue("review")
		name := r.FormValue("name")

		_, err := database.DB.Exec(
			"INSERT INTO reviews (teacher_id,review,name) VALUES($1,$2,$3)",
			teacher_id, review, name,
		)
		if err != nil {
			fmt.Fprint(w, "Error inserting review:"+err.Error())
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if r.Method == "GET" {
		rows, err := database.DB.Query(`
		SELECT 
			teachers.id,
			teachers.name,
			departments.id,
			departments.name
		FROM teachers
		JOIN departments ON teachers.department_id = departments.id
		`)
		if err != nil {
			fmt.Fprint(w, "Database error:"+err.Error())
			return
		}
		defer rows.Close()

		type ReviewData struct {
			TeacherID      int
			TeacherName    string
			DepartmentID   int
			DepartmentName string
		}

		var list []ReviewData

		for rows.Next() {
			var p ReviewData
			err := rows.Scan(
				&p.TeacherID,
				&p.TeacherName,
				&p.DepartmentID,
				&p.DepartmentName,
			)
			if err != nil {
				fmt.Println("Scan error:", err)
				continue
			}
			list = append(list, p)
		}

		t, err := template.ParseFiles("templates/post.html")
		if err != nil {
			fmt.Fprint(w, err.Error())
			return
		}

		err = t.Execute(w, list)
		if err != nil {
			fmt.Fprint(w, err.Error())
		}
	}
}

func main() {
	fmt.Println("Starting server...")

	database.Connect()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("templates"))))
	http.Handle("/profiles/", http.StripPrefix("/profiles/", http.FileServer(http.Dir("./profiles"))))

	http.HandleFunc("/", home)
	http.HandleFunc("/post", post)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.ListenAndServe(":"+port, nil)
}
