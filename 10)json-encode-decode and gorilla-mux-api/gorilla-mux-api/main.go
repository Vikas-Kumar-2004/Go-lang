package main

import (
	"encoding/json"
	"fmt"
	"log"

	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// model for course-file

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"` //  use - to hide price
	Author      *Author `json:"author"`
}

type Author struct {
	FullName string `json:"fullname"`
	Website  string `json:"website"`
}

// fake DB
var courses []Course

// middleware or helper -- file

func (c *Course) IsEmpty() bool {
    return c.CourseName == ""
}

// controllers

// server home route
func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to Api by Learncode.in</h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}
func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get one course")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for _, course := range courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	json.NewEncoder(w).Encode("No course found")
}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	fmt.Println("Creating one courses")
	w.Header().Set("Content-Type", "application/json")



	// wht if:data is like this {}
	var course Course
	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if course.IsEmpty() {
		json.NewEncoder(w).Encode("No data inside JSON  ")
		return
	}
	

	// generate unqiue id, convrt id into string
	// append new course into courses
	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(1000000))

	courses = append(courses, course)
	

	json.NewEncoder(w).Encode(course)
	return

}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	// uniwue course id
	fmt.Println("Update one courses")
	w.Header().Set("Content-Type", "application/json")

	// first- grab id from request
	params := mux.Vars(r)

	// loop , and hit id and do remove operation,ad with myId

	for idx, course := range courses {
		if course.CourseId == params["id"] {
			// courses = append(courses[:idx], courses[idx+1:]...)// take advntge of this for below line
			courses = append(courses[:idx], courses[idx+1:]...)
			var course Course

			_ = json.NewDecoder(r.Body).Decode(&course)

			course.CourseId = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
			return

		}
	}

}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {

	fmt.Println("Delete one courses")
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	// loop,id,and remove(idx,idx+1)
	for idx, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:idx], courses[idx+1:]...)
			break

		}
	}

}

func main() {

	fmt.Println("-------------Build Api using array or slice=--------------")
	r := mux.NewRouter()

	//seeding
	courses = append(courses, Course{
		CourseId: "2", CourseName: "ReactJs",
		CoursePrice: 299, Author: &Author{FullName: "Vikas Kumar", Website: "lco.dev"},
	})
	courses = append(courses, Course{
		CourseId: "3", CourseName: "NodeJs",
		CoursePrice: 199, Author: &Author{FullName: "Rahul Sharma", Website: "node.dev"},
	})

	courses = append(courses, Course{
		CourseId: "4", CourseName: "Python",
		CoursePrice: 149, Author: &Author{FullName: "Amit Singh", Website: "python.dev"},
	})

	courses = append(courses, Course{
		CourseId: "5", CourseName: "GoLang",
		CoursePrice: 399, Author: &Author{FullName: "Neha Verma", Website: "go.dev"},
	})

	// routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/courses/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/course", createOneCourse).Methods("POST")
	r.HandleFunc("/course{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course{id}", deleteOneCourse).Methods("DELETE")

	// listen to a port

	log.Fatal(http.ListenAndServe(":4000", r))

}
