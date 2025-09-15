package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"restapi/internal/models"
	"restapi/internal/repository/sqlconnect"
	// "strconv"
	// "strings"
	// "sync"
	// "strings"
)

/*
{
    {
    "first_name": "Alice",
    "last_name": "Brown",
    "email": "alice@example.com",
    "class":"6A",
    "subject":"World History"
    },
    {
    "first_name": "Bob",
    "last_name": "White",
    "email": "bob@example.com",
    "class":"9B",
    "subject":"Quantum Mechanics"
    }
}

*/

// var (
// 	teachers = make(map[int]models.Teacher)
// 	mutex    = &sync.Mutex{}
// 	nextID   = 1
// )

//	func init() {
//		teachers[nextID] = models.Teacher{
//			ID:        nextID,
//			FirstName: "John",
//			LastName:  "Doe",
//			Class:     "9A",
//			Subject:   "Math",
//		}
//		nextID++
//		teachers[nextID] = models.Teacher{
//			ID:        nextID,
//			FirstName: "Jane",
//			LastName:  "Smith",
//			Class:     "10A",
//			Subject:   "Algebra",
//		}
//		nextID++
//		teachers[nextID] = models.Teacher{
//			ID:        nextID,
//			FirstName: "Jane",
//			LastName:  "Doe",
//			Class:     "11A",
//			Subject:   "Biology",
//		}
//		nextID++
//	}
func TeachersHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		//call get method handler function
		GetTeachersHandler(w, r)
	case http.MethodPost:
		AddTeacherHandler(w, r)

	case http.MethodPut:
		w.Write([]byte("This is teachers Put method"))

	case http.MethodPatch:
		w.Write([]byte("This is teachers patch method"))

	case http.MethodDelete:
		w.Write([]byte("This is Teachers Delete Method"))

	}
}
func GetTeachersHandler(w http.ResponseWriter, r *http.Request) {
	// db, err := sqlconnect.ConnectDb()
	// if err != nil {
	// 	http.Error(w, "Error connecting to database", http.StatusInternalServerError)
	// 	return
	// }
	// defer db.Close()

	// path := strings.TrimPrefix(r.URL.Path, "/teachers/")
	// idstr := strings.TrimSuffix(path, "/")

	// if idstr == "" {
	// 	firstname := r.URL.Query().Get("first_name")
	// 	lastname := r.URL.Query().Get("last_name")

	// 	query := "SELECT id, first_name, last_name, email, class, subject FROM teachers WHERE 1=1"
	// 	args := []interface{}{}

	// 	if firstname != "" {
	// 		query += " AND first_name = ?"
	// 		args = append(args, firstname)
	// 	}
	// 	if lastname != "" {
	// 		query += " AND last_name = ?"
	// 		args = append(args, lastname)
	// 	}

	// 	rows, err := db.Query(query, args...)
	// 	if err != nil {
	// 		http.Error(w, "Error fetching teachers", http.StatusInternalServerError)
	// 		return
	// 	}
	// 	defer rows.Close()

	// 	var teacherList []models.Teacher
	// 	for rows.Next() {
	// 		var t models.Teacher
	// 		if err := rows.Scan(&t.ID, &t.FirstName, &t.LastName, &t.Email, &t.Class, &t.Subject); err != nil {
	// 			http.Error(w, "Error scanning teacher", http.StatusInternalServerError)
	// 			return
	// 		}
	// 		teacherList = append(teacherList, t)
	// 	}

	// 	response := struct {
	// 		Status string           `json:"status"`
	// 		Count  int              `json:"count"`
	// 		Data   []models.Teacher `json:"data"`
	// 	}{
	// 		Status: "success",
	// 		Count:  len(teacherList),
	// 		Data:   teacherList,
	// 	}

	// 	w.Header().Set("Content-Type", "application/json")
	// 	json.NewEncoder(w).Encode(response)
	// 	return
	// }

	// // Fetch single teacher by ID
	// id, err := strconv.Atoi(idstr)
	// if err != nil {
	// 	http.Error(w, "Invalid ID", http.StatusBadRequest)
	// 	return
	// }

	// var t models.Teacher
	// err = db.QueryRow("SELECT id, first_name, last_name, email, class, subject FROM teachers WHERE id = ?", id).
	// 	Scan(&t.ID, &t.FirstName, &t.LastName, &t.Email, &t.Class, &t.Subject)

	// if err != nil {
	// 	http.Error(w, "Teacher not found", http.StatusNotFound)
	// 	return
	// }

	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(t)
	db, err := sqlconnect.ConnectDb()
	if err != nil {
		http.Error(w, "Error in connecting db ", http.StatusInternalServerError)
	}
	rows, err := db.Query("SELECT id, first_name, last_name, email, class, subject FROM teachers")
	if err != nil {
		log.Printf("DB Query Error: %v", err)
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	teachers := []models.Teacher{}

	for rows.Next() {
		var t models.Teacher
		if err := rows.Scan(&t.ID, &t.FirstName, &t.LastName, &t.Email, &t.Class, &t.Subject); err != nil {
			log.Printf("Row Scan Error: %v", err)
			http.Error(w, "Failed to scan row", http.StatusInternalServerError)
			return
		}
		teachers = append(teachers, t)
	}

	response := struct {
		Status string           `json:"Status"`
		Count  int              `json:"Count"`
		Data   []models.Teacher `json:"Data"`
	}{
		Status: "success",
		Count:  len(teachers),
		Data:   teachers,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// func GetTeachersHandler(w http.ResponseWriter, r *http.Request) {

// 	path := strings.TrimPrefix(r.URL.Path, "/teachers/")
// 	idstr := strings.TrimSuffix(path, "/")
// 	fmt.Println(idstr)

// 	if idstr == "" {
// 		firstname := r.URL.Query().Get("first_name")
// 		lastname := r.URL.Query().Get("last_name")
// 		teacherList := make([]models.Teacher, 0, len(teachers))
// 		for _, teacher := range teachers {
// 			if (firstname == "" || teacher.FirstName == firstname) && (lastname == "" || teacher.LastName == lastname) {
// 				teacherList = append(teacherList, teacher)
// 			}
// 		}

// 		response := struct {
// 			Status string           `json:"Status"`
// 			Count  int              `json:"Count"`
// 			Data   []models.Teacher `json:"data"`
// 		}{
// 			Status: "success",
// 			Count:  len(teacherList),
// 			Data:   teacherList,
// 		}

// 		w.Header().Set("Content-Type", "application/json")
// 		json.NewEncoder(w).Encode(response)

// 	}

// 	id, err := strconv.Atoi(idstr)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	teacher, exists := teachers[id]

// 	if !exists {
// 		http.Error(w, "Teacher not found", http.StatusNotFound)
// 		return
// 	}
// 	json.NewEncoder(w).Encode(teacher)
// }
// db, err := sqlconnect.ConnectDb()

// if err != nil {
// 	fmt.Println("DB connection error:", err)
// 	http.Error(w, "Error connecting to database", http.StatusInternalServerError)
// 	return
// }
// defer db.Close()
// rows, err := db.Query("SELECT id, first_name, last_name, email, class, subject FROM teachers")
// if err != nil {
// 	fmt.Println("DB connection error:", err)
// 	http.Error(w, "Error fetching teachers", http.StatusInternalServerError)
// 	return
// }
// defer rows.Close()

// var teachers []models.Teacher
// for rows.Next() {
// 	var t models.Teacher
// 	if err := rows.Scan(&t.ID, &t.FirstName, &t.LastName, &t.Email, &t.Class, &t.Subject); err != nil {
// 		http.Error(w, "Error scanning teacher", http.StatusInternalServerError)
// 		return
// 	}
// 	teachers = append(teachers, t)
// }

// path := strings.TrimPrefix(r.URL.Path, "/teachers/")
// idstr := strings.TrimSuffix(path, "/")
// fmt.Println(idstr)

// firstname := r.URL.Query().Get("first_name")
// lastname := r.URL.Query().Get("last_name")

func AddTeacherHandler(w http.ResponseWriter, r *http.Request) {

	db, err := sqlconnect.ConnectDb()
	if err != nil {
		http.Error(w, "Error connecting to databases", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var newTeachers []models.Teacher
	err = json.NewDecoder(r.Body).Decode(&newTeachers)
	if err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}
	fmt.Printf("Decoded JSON: %+v\n", newTeachers)

	stmt, err := db.Prepare("INSERT INTO teachers (first_name,last_name,email,class,subject) VALUES(?,?,?,?,?)")
	if err != nil {
		fmt.Println("SQL Prepare Error:", err)
		http.Error(w, "Error preparing SQL query", http.StatusInternalServerError)
		return
	}
	defer stmt.Close()

	addedTeachers := make([]models.Teacher, len(newTeachers))

	for i, newTeacher := range newTeachers {
		res, err := stmt.Exec(newTeacher.FirstName, newTeacher.LastName, newTeacher.Email, newTeacher.Class, newTeacher.Subject)
		if err != nil {
			fmt.Println("SQL Exec Error:", err)
			http.Error(w, "Error inserting data into databases", http.StatusInternalServerError)
			return
		}
		lastid, err := res.LastInsertId()
		if err != nil {
			fmt.Println("LastInsertId Error:", err)
			http.Error(w, "Error getting last insert id", http.StatusInternalServerError)
			return
		}
		newTeacher.ID = int(lastid)
		addedTeachers[i] = newTeacher
		fmt.Printf("Inserted Teacher: %+v\n", newTeacher)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	response := struct {
		Status string           `json:"status"`
		Count  int              `json:"count"`
		Data   []models.Teacher `json:"data"`
	}{
		Status: "success",
		Count:  len(addedTeachers),
		Data:   addedTeachers,
	}
	json.NewEncoder(w).Encode(response)
	fmt.Println("Response sent to client:", response)
}
func CreateTeacherHandler(w http.ResponseWriter, r *http.Request) {
	var t models.Teacher

	// decode request body JSON into struct
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	// insert into DB
	query := `INSERT INTO teachers (first_name, last_name, email, class, subject) 
              VALUES (?, ?, ?, ?, ?)`
	result, err := sqlconnect.DB.Exec(query, t.FirstName, t.LastName, t.Email, t.Class, t.Subject)
	if err != nil {
		http.Error(w, "DB insert failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// get inserted ID
	id, _ := result.LastInsertId()
	t.ID = int(id)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}
